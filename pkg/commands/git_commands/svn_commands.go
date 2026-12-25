package git_commands

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

var svnRevisionSuffix = regexp.MustCompile(`@\d+$`)

// svnAuthFailurePattern matches the messages svn/git-svn print when the user
// needs to authenticate (or the cached credentials are no longer valid).
var svnAuthFailurePattern = regexp.MustCompile(`(?i)(authorization failed|authentication failed|not authorized|could not authenticate|E170001|E215004)`)

// statusCacheTTL bounds how often the (slow) svn list network calls run for a
// given ref type.
const statusCacheTTL = 60 * time.Second

// svnStatusCheck tracks an in-flight CheckBranchStatus run so that concurrent
// callers for the same ref type share one set of svn list calls.
type svnStatusCheck struct {
	done chan struct {}
	statuses map[string]models.SvnBranchStatus
	allOK bool
	err error
}

// SvnRefMapping represents a path mapping in the git-svn configuration.
// e.g. branches = branches/proj1/*:refs/remotes/git-svn/branches/*
// SvnPath is "branches/proj1/*", RefsPath is "refs/remotes/git-svn/branches/*", Type is "branches"
type SvnRefMapping struct {
	SvnPath  string // SVN path with wildcard, e.g. "branches/proj1/*"
	RefsPath string // Git refs path prefix, e.g. "refs/remotes/git-svn/branches"
	Type     string // Type: "trunk" | "branches" | "tags"
}

type SvnCommands struct {
	*GitCommon
	cmd oscommands.ICmdObjBuilder
	// Cache SVN config lookups to avoid repeatedly parsing git config. The
	// lookups happen on branch/tag/remote worker goroutines, so all cache
	// access must be protected by cacheMutex.
	cacheMutex                sync.Mutex
	svnRemoteNamesCache       []string
	svnRemoteNamesCacheExpiry time.Time
	// Git remotes (not svn-remotes). Used to give a real git remote precedence
	// when its name colides with an svn refs namespace (git-svn's default
	// prefix is "origin").
	gitRemoteNamesCache       []string
	gitRemoteNamesCacheExpiry time.Time
	svnRefMappingsCache       []SvnRefMapping
	svnRefMappingsCacheExpiry time.Time
	svnRefNamespacesCache     []string
	svnRefNamespacesCacheExp  time.Time
	svnUrlCache               string
	svnUrlCacheExpiry         time.Time
	svnConfigNameCache        string
	svnConfigNameCacheExpiry  time.Time
	// authHintMutex/lastAuthHint throttle the "authentication failed" toast so
	// a failing background check doesn't spam it on every refresh.
	authHintMutex sync.Mutex
	lastAuthHint  time.Time
	// CheckBranchStatus result cache (keyed by refType), expires after 60s,
	// to avoid issuing svn list network requests on every UI refresh.
	statusCache         map[string]map[string]models.SvnBranchStatus
	statusCacheExpiry   map[string]time.Time
	// statusCacheAllOK records whether every svn list call for this refType
	// succeeded. When a call failed, refs under the failed mapping are reported
	// as Unknown rather than Stale/Missing.
	statusCacheAllOK map[string]bool
	statusCacheMutex sync.Mutex
	// statusInFlight merges concurrent checks for the same refType so that a
	// slow svn list isn't issued more than once. Guarded by statusCacheMutex.
	statusInFlight map[string]*svnStatusCheck
	// statusCacheGen is bumped by InvalidateStatusCache so that a check that
	// started before a fetch finished doesn't cache its now-stale result.
	statusCacheGen uint64
	// upstreamCache avoids running `git log` once per branch on every refresh.
	// Cleared by InvalidateStatusCache, which runs after git svn fetch.
	upstreamCache      map[string]svnUpstreamCacheEntry
	upstreamCacheMutex sync.Mutex
	// aheadBehindCache avoids running `git rev-list --left-right --count` for
	// every branch on every refresh. Keyed by branch name, its commit hash and
	// the upstream ref; cleared after git svn fetch (when upstreams advance).
	aheadBehindCache      map[string]svnAheadBehind
	aheadBehindCacheMutex sync.Mutex
}

type svnUpstreamCacheEntry struct {
	remote string
	branch string
	err    error
}

type svnAheadBehind struct {
	ahead  string
	behind string
}

func NewSvnCommands(gitCommon *GitCommon, cmd oscommands.ICmdObjBuilder) *SvnCommands {
	return &SvnCommands{
		GitCommon: gitCommon,
		cmd: cmd,
		statusCache:       make(map[string]map[string]models.SvnBranchStatus),
		statusCacheExpiry: make(map[string]time.Time),
		statusCacheAllOK:  make(map[string]bool),
		statusInFlight:    make(map[string]*svnStatusCheck),
		upstreamCache:     make(map[string]svnUpstreamCacheEntry),
		aheadBehindCache:  make(map[string]svnAheadBehind),
	}
}

// GetSvnRemoteNames returns all configured svn-remote names. git svn allows
// arbitrary names (git svn init --prefix or a hand-written config) and more
// than one remote.
func (self *SvnCommands) GetSvnRemoteNames() []string {
	self.cacheMutex.Lock()
	if self.svnRemoteNamesCache != nil && time.Now().Before(self.svnRemoteNamesCacheExpiry) {
		names := self.svnRemoteNamesCache
		self.cacheMutex.Unlock()
		return names
	}
	self.cacheMutex.Unlock()

	names := []string{}
	output, err := self.cmd.New(
		NewGitCmd("config").Arg("--get-regexp", `^svn-remote\..*\.url$`).ToArgv(),
	).DontLog().RunWithOutput()
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			key := fields[0]
			candidate := strings.TrimSuffix(strings.TrimPrefix(key, "svn-remote."), ".url")
			if candidate != "" && strings.HasPrefix(key, "svn-remote.") && strings.HasSuffix(key, ".url") {
				names = append(names, candidate)
			}
		}
	}

	self.cacheMutex.Lock()
	self.svnRemoteNamesCache = names
	self.svnRemoteNamesCacheExpiry = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()
	return names
}

// getGitRemoteNames returns the configured plain git remotes (not svn-remotes),
// cached for 60s. It is used to resolve name collisions with svn refs
// namespaces.
func (self *SvnCommands) getGitRemoteNames() []string {
	self.cacheMutex.Lock()
	if self.gitRemoteNamesCache != nil && time.Now().Before(self.gitRemoteNamesCacheExpiry) {
		names := self.gitRemoteNamesCache
		self.cacheMutex.Unlock()
		return names
	}
	self.cacheMutex.Unlock()

	names := []string{}
	output, err := self.cmd.New(NewGitCmd("remote").ToArgv()).DontLog().RunWithOutput()
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
			if name := strings.TrimSpace(line); name != "" {
				names = append(names, name)
			}
		}
	}

	self.cacheMutex.Lock()
	self.gitRemoteNamesCache = names
	self.gitRemoteNamesCacheExpiry = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()
	return names
}

// IsSvnRemote reports whether name is either a configured svn-remote section
// name (e.g. "svn") or a refs namespace (e.g. "git-svn", the part of
// refs/remotes/<namespace>/ that git-svn uses). Callers work with one or the
// other depending on context, so both are accepted.
func (self *SvnCommands) IsSvnRemote(name string) bool {
	if name == "" {
		return false
	}
  // A real git remote with the same name takes precedence: git-svn's default
	// refs namespace is "origin", which can collide with an actual origin
	// remote, and routing that remote's push/pull to git svn would be wrong.
	for _, n := range self.getGitRemoteNames() {
		if n == name {
			return false
		}
	}
	if self.GetSvnConfigName() == name {
		return true
	}
	for _, n := range self.GetSvnRemoteNames() {
		if n == name {
			return true
		}
	}
	for _, n := range self.GetSvnRefNamespaces() {
		if n == name {
			return true
		}
	}
	return false
}

// GetSvnRemoteName returns the primary (first configured) svn-remote section
// name, i.e. the <name> in [svn-remote "<name>"]. This is what git config keys
// like svn-remote.<name>.url use.it is NOT the refs namespace (which is
// derived from the fetch/branches/tags mappings instead). Cached briefly so
// that editing .git/config at runtime takes effect without restarting.
func (self *SvnCommands) GetSvnConfigName() string {
	self.cacheMutex.Lock()
	if self.svnConfigNameCache != "" && time.Now().Before(self.svnConfigNameCacheExpiry) {
		name := self.svnConfigNameCache
		self.cacheMutex.Unlock()
		return name
	}
	self.cacheMutex.Unlock()

	name := "svn"
	if names := self.GetSvnRemoteNames(); len(names) > 0 {
		name = names[0]
	}

	self.cacheMutex.Lock()
	self.svnConfigNameCache = name
	self.svnConfigNameCacheExpiry = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()
	return name
}

// svnRefsNamespace extracts the refs namespace from a refs path, e.g.
// "refs/remotes/git-svn/branches" -> "git-svn".
func svnRefsNamespace(refsPath string) string {
	const prefix = "refs/remotes/"
	trimmed := strings.TrimPrefix(refsPath, prefix)
	if trimmed == refsPath {
		return ""
	}
	if idx := strings.Index(trimmed, "/"); idx >= 0 {
		return trimmed[:idx]
	}
	return trimmed
}

// GetSvnRefNamespaces returns the distinct refs namespaces used by the
// configured svn-remotes, e.g. ["git-svn"] for the common
// refs/remotes/git-svn/* mappings. These are the names that appear as remote
// names in the branches pannel. Falls back to the primary config name when no
// mapping can be parsed.
func (self *SvnCommands) GetSvnRefNamespaces() []string {
	self.cacheMutex.Lock()
	if self.svnRefNamespacesCache != nil && time.Now().Before(self.svnRefNamespacesCacheExp) {
		namespaces := self.svnRefNamespacesCache
		self.cacheMutex.Unlock()
		return namespaces
	}
	self.cacheMutex.Unlock()

	namespaces := []string{}
	seen := map[string]bool{}
	configNames := self.GetSvnRemoteNames()
	if len(configNames) == 0 {
		configNames = []string{self.GetSvnConfigName()}
	}
	for _, configName := range configNames {
		mappings, _ := self.loadSvnRefMappings(configName)
		for _, m := range mappings {
			ns := svnRefsNamespace(m.RefsPath)
			if ns == "" || seen[ns] {
				continue
			}
			seen[ns] = true
			namespaces = append(namespaces, ns)
		}
	}
	if len(namespaces) == 0 {
		namespaces = append(namespaces, self.GetSvnConfigName())
	}

	self.cacheMutex.Lock()
	self.svnRefNamespacesCache = namespaces
	self.svnRefNamespacesCacheExp = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()
	return namespaces
}

// GetSvnRemoteName returns the primary refs namespace (the part of
// refs/remotes/<namespace>/ that git-svn writes to). Despite the historical
// name, callers use this to build refs/remotes/<...>/ prefixes, so it must be
// the namespace rather than the svn-remote config section name.
func (self *SvnCommands) GetSvnRemoteName() string {
	namespaces := self.GetSvnRefNamespaces()
	if len(namespaces) > 0 && namespaces[0] != "" {
		return namespaces[0]
	}
	return self.GetSvnConfigName()
}

// GetSvnUrl retrieves the SVN repository URL from git config.
// Returns e.g. https://svn.example.com/repo
// Result is cached for 60 seconds.
func (self *SvnCommands) GetSvnUrl() (string, error) {
	self.cacheMutex.Lock()
	if self.svnUrlCache != "" && time.Now().Before(self.svnUrlCacheExpiry) {
		url := self.svnUrlCache
		self.cacheMutex.Unlock()
		return url, nil
	}
	self.cacheMutex.Unlock()

	remoteName := self.GetSvnConfigName()
	output, err := self.cmd.New(
		NewGitCmd("config").Arg("--get", "svn-remote."+remoteName+".url").ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}
	url := strings.TrimSuffix(strings.TrimSpace(output), "/")

	self.cacheMutex.Lock()
	self.svnUrlCache = url
	self.svnUrlCacheExpiry = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()
	return url, nil
}

// GetSvnRefMappings parses the svn-remote.svn config and returns refs path
// prefixes for trunk/branches/tags. This is the core method for identifying
// SVN tags and handles non-standard tag directory names (e.g. "release/proj1").
// Example config:
//
//    [svn-remote "svn"]
//          url = https://svn.example.com/repo
//          fetch = trunk/proj1:refs/remotes/git-svn/trunk
//          branches = branches/proj1/*:refs/remotes/git-svn/branches/*
//          tags = release/proj1/*:refs/remotes/git-svn/tags/*
//
// Returns:
//
//      {SvnPath: "trunk/proj1", RefsPath: "refs/remotes/git-svn/trunk", Type: "trunk"}
//      {SvnPath: "branches/proj1/*", RefsPath: "refs/remotes/git-svn/branches", Type: "branches"}
//      {SvnPath: "release/proj1/*", RefsPath: "refs/remotes/git-svn/tags", Type: "tags"}
func (self *SvnCommands) GetSvnRefMappings() ([]SvnRefMapping, error) {
	self.cacheMutex.Lock()
	if self.svnRefMappingsCache != nil && time.Now().Before(self.svnRefMappingsCacheExpiry) {
		mappings := make([]SvnRefMapping, len(self.svnRefMappingsCache))
		copy(mappings, self.svnRefMappingsCache)
		self.cacheMutex.Unlock()
		return mappings, nil
	}
	self.cacheMutex.Unlock()

	mappings, err := self.loadSvnRefMappings(self.GetSvnConfigName())
	if err != nil {
		return nil, err
	}

	self.cacheMutex.Lock()
	self.svnRefMappingsCache = mappings
	self.svnRefMappingsCacheExpiry = time.Now().Add(60 * time.Second)
	self.cacheMutex.Unlock()

	copied := make([]SvnRefMapping, len(mappings))
	copy(copied, mappings)
	return copied, nil
}

// loadSvnRefMappings parses the config of the given svn-remote section name
// into ref mapping entries. It does not use the primary-remote cache so it can
// also be used for secondary svn-remotes.
func (self *SvnCommands) loadSvnRefMappings(configName string) ([]SvnRefMapping, error) {
	configPrefix := "svn-remote." + configName + "."
	mappings := []SvnRefMapping{}

	// 1. fetch (trunk, possibly multiple) - format:
	// trunk/proj1:refs/remotes/git-svn/trunk
	fetchOutput, _ := self.cmd.New(
		NewGitCmd("config").Arg("--get-all", configPrefix+"fetch").ToArgv(),
	).DontLog().RunWithOutput()
	for _, line := range strings.Split(strings.TrimSpace(fetchOutput), "\n") {
		if line := strings.TrimSpace(line); line != "" {
			mappings = append(mappings, self.parseSvnRefMapping(line, "trunk")...)
		}
	}

	// 2. branches (possibly multiple groups) - git config --get-all
	branchesOutput, _ := self.cmd.New(
		NewGitCmd("config").Arg("--get-all", configPrefix+"branches").ToArgv(),
	).DontLog().RunWithOutput()
	for _, line := range strings.Split(strings.TrimSpace(branchesOutput), "\n") {
		if line := strings.TrimSpace(line); line != "" {
			mappings = append(mappings, self.parseSvnRefMapping(line, "branches")...)
		}
	}

	// 3. tags (possibly multiple groups)
	tagsOutput, _ := self.cmd.New(
		NewGitCmd("config").Arg("--get-all", configPrefix+"tags").ToArgv(),
	).DontLog().RunWithOutput()
	for _, line := range strings.Split(strings.TrimSpace(tagsOutput), "\n") {
		if line := strings.TrimSpace(line); line != "" {
			mappings = append(mappings, self.parseSvnRefMapping(line, "tags")...)
		}
	}

	return mappings, nil
}

// parseSvnRefMapping parses a single mapping entry.
// Input format: "branches/proj1/*:refs/remotes/git-svn/branches/*"
// Output: SvnPath="branches/proj1*", RefsPath="refs/remotes/git-svn/branches", Type="branches"
func (self *SvnCommands) parseSvnRefMapping(line, defaultType string) []SvnRefMapping {
	// Split on the last colon: refs paths never contain one, while an SVN
	// path could.
	idx := strings.LastIndex(line, ":")
	if idx < 0 {
		return nil
	}
	svnPath := strings.TrimSpace(line[:idx])
	refsPath := strings.TrimSpace(line[idx+1:])
	if svnPath == "" || refsPath == "" {
		return nil
	}

	// Strip trailing /* wildcard
	svnPathBase := strings.TrimSuffix(svnPath, "/*")
	refsPathBase := strings.TrimSuffix(refsPath, "/*")

	return []SvnRefMapping{{
		SvnPath: svnPathBase,
		RefsPath: refsPathBase,
		Type: defaultType,
	}}
}

// GetTagsRefsPaths returns the list of refs path prefixes for all tags-type mappings.
// Used by TagLoader to scan SVN tags.
func (self *SvnCommands) GetTagsRefsPaths() ([]string, error) {
	byNamespace := self.GetSvnTagsRefsPathsByNamespace()
	seen := map[string]bool{}
	var paths []string
	for _, nsPaths := range byNamespace {
		for _, p := range nsPaths {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	return paths, nil
}

// GetSvnTagsRefsPathsByNamespace returns the tags refs paths grouped by refs
// namespace, so callers can filter tags belonging to a specific svn-remote.
func (self *SvnCommands) GetSvnTagsRefsPathsByNamespace() map[string][]string {
	result := map[string][]string{}
	configNames := self.GetSvnRemoteNames()
	if len(configNames) == 0 {
		configNames = []string{self.GetSvnConfigName()}
	}
	for _, configName := range configNames {
		mappings, _ := self.loadSvnRefMappings(configName)
		for _, m := range mappings {
			if m.Type != "tags" {
				continue
			}
			ns := svnRefsNamespace(m.RefsPath)
			if ns == "" {
				continue
			}
			result[ns] = append(result[ns], m.RefsPath)
		}
	}
	return result
}

// GetSvnUpstream derives the SVN remote branch corresponding to local branch
// via the git-svn-id in the commit message. Used in BranchLoader.Load() to
// backfill upstream information. Results are cached for the lifetime of the
// current SVN state (cleared after fetch) so a branch refresh doesn't spawn one
// `git log` per branch every time.
func (self *SvnCommands) GetSvnUpstream(branchName string) (string, string, error) {
	self.upstreamCacheMutex.Lock()
	if entry, ok := self.upstreamCache[branchName]; ok {
		self.upstreamCacheMutex.Unlock()
		return entry.remote, entry.branch, entry.err
	}
	self.upstreamCacheMutex.Unlock()

	remote, branch, err := self.getSvnUpstreamUncached(branchName)

	// Only cache successful lookups: caching a transient failure (e.g. a
	// locked index) would keep reporting the wrong upstream until the next
	// fetch.
	if err == nil {
		self.upstreamCacheMutex.Lock()
		self.upstreamCache[branchName] = svnUpstreamCacheEntry{remote: remote, branch: branch, err: err}
		self.upstreamCacheMutex.Unlock()
	}
	return remote, branch, err
}

func (self *SvnCommands) getSvnUpstreamUncached(branchName string) (string, string, error) {
	output, err := self.cmd.New(
		NewGitCmd("log").
		Arg("--grep=git-svn-id").
		Arg("--format=%B").
		Arg("-1").
		Arg(branchName).
		ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil || strings.TrimSpace(output) == "" {
		return "", "", nil
	}

	svnCommitUrl, ok := self.parseSvnIdLine(output)
	if !ok {
		return "", "", nil
	}

	svnRootUrl, err := self.GetSvnUrl()
	if err != nil {
		return "", "", err
	}

	mappings, err := self.GetSvnRefMappings()
	if err != nil {
		return "", "", err
	}

	svnRootUrl = strings.TrimSuffix(svnRootUrl, "/")
	var relPath string
	// Only treat the configured URL as a prefix when it is a real path
	// boundary, so a config like ".../repo" doesn't match ".../repos/...".
	if svnCommitUrl == svnRootUrl {
		relPath = ""
	} else if strings.HasPrefix(svnCommitUrl, svnRootUrl+"/") {
		relPath = strings.TrimPrefix(svnCommitUrl, svnRootUrl+"/")
	} else {
	  // The commit's URL doesn't start with the currently configured url
		// (e.g. the url was changed, or rewriteRoot is in play). Fall back to
		// matching a configured mapping path as a suffix of the URL so that
		// upstream detection still works.
		relPath = matchSvnMappingSuffix(svnCommitUrl, mappings)
		if relPath == "" {
			self.GitCommon.Log.Debugf("could not map git-svn-id url %s to a configured svn-remote path", svnCommitUrl)
			return "", "", nil
		}
	}

	remoteName := self.GetSvnRemoteName()
	refsPrefix := "refs/remotes/" + remoteName + "/"

	for _, m := range mappings {
		if relPath == m.SvnPath {
			upstreamBranch := strings.TrimPrefix(m.RefsPath, refsPrefix)
			return remoteName, upstreamBranch, nil
		}
		if strings.HasPrefix(relPath, m.SvnPath+"/") {
			remaining := strings.TrimPrefix(relPath, m.SvnPath)
			fullRef := m.RefsPath + remaining
			upstreamBranch := strings.TrimPrefix(fullRef, refsPrefix)
			return remoteName, upstreamBranch, nil
		}
	}

	return "", "", nil
}

// GetSvnAheadBehind returns the ahead/behind counts of a local branch relative
// to its SVN upstream ref. Results are cached per (branch, commit hash,
// upstream ref) and cleared after fetch, so a refresh doesn't spawn one
// `git rev-list` per branch every time.
func (self *SvnCommands) GetSvnAheadBehind(branchRef, branchSha, upstreamRef string) (string, string, error) {
	key := branchRef + "\x00" + branchSha + "\x00" + upstreamRef

	self.aheadBehindCacheMutex.Lock()
	if cached, ok := self.aheadBehindCache[key]; ok {
		self.aheadBehindCacheMutex.Unlock()
		return cached.ahead, cached.behind, nil
	}
	self.aheadBehindCacheMutex.Unlock()

	revOutput, err := self.cmd.New(
    NewGitCmd("rev-list").
		Arg("--left-right").
		Arg("--count").
		Arg(fmt.Sprintf("%s...%s", branchRef, upstreamRef)).
		ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil {
		return "", "", err
	}

	parts := strings.Split(strings.TrimSpace(revOutput), "\t")
	if len(parts) != 2 {
		return "", "", nil
	}
	result := svnAheadBehind{ahead: strings.TrimSpace(parts[0]), behind: strings.TrimSpace(parts[1])}

	self.aheadBehindCacheMutex.Lock()
	self.aheadBehindCache[key] = result
	self.aheadBehindCacheMutex.Unlock()
	return result.ahead, result.behind, nil
}

// matchSvnMappingSuffix finds the configured mapping whose SVN path appears as
// a path segment suffix of commitUrl and returns the path from that segment on.
// Returns "" if no mapping matches.
func matchSvnMappingSuffix(commitUrl string, mappings []SvnRefMapping) string {
	best := ""
	for _, m := range mappings {
		svnPath := strings.Trim(m.SvnPath, "/")
		if svnPath == "" {
			continue
		}
		needle := "/" + svnPath
		// Prefer the last occurrence: an SVN URL can contain the mapping path
		// more than once, and the trailing occurrence is the one the ref lives
		// under.
		idx := strings.LastIndex(commitUrl, needle)
		if idx < 0 {
			continue
		}
		end := idx + len(needle)
		if end < len(commitUrl) && commitUrl[end] != '/' {
			continue
		}
		candidate := commitUrl[idx+1:]
		if len(candidate) > len(best) {
			best = candidate
		}
	}
	return best
}

func (self *SvnCommands) parseSvnIdLine(commitMessage string) (string, bool) {
	for _, line := range strings.Split(commitMessage, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "git-svn-id: ") {
			rest := strings.TrimPrefix(line, "git-svn-id: ")
			parts := strings.SplitN(rest, " ", 2)
			urlWithRev := parts[0]
			return svnRevisionSuffix.ReplaceAllString(urlWithRev, ""), true
		}
	}
	return "", false
}

// CreateBranch creates a branch in the SVN repository using git svn branch.
// branchName depends on the --branches config at clone time.
// e.g. if clone specified --branches=branches/proj1, input "xxx" creates branches/proj1/xxx
func (self *SvnCommands) CreateBranch(task gocui.Task, branchName string) error {
	cmdArgs := NewGitCmd("svn").Arg("branch").Arg("-m").Arg(fmt.Sprintf("Create branch %s", branchName)).Arg(branchName).ToArgv()
	return self.cmd.New(cmdArgs).PromptOnCredentialRequest(task).Run()
}

// escapeSvnPath percent-encodes each segment of an SVN path so names with
// spaces, '#', '?' etc. are passed to svn as literal paths.
func escapeSvnPath(p string) string {
	segments := strings.Split(p, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}
	return strings.Join(segments, "/")
}

// DeleteServerBranch deletes a branch from the SVN server.
// branchName is RemoteBranch.Name (ref relative path, e.g. "ver_85_V1.0"),
// which is resolved to the full SVN server path via ref mappings
// (e.g. "branches/rtl_branches/ver_85_V1.0")
func (self *SvnCommands) DeleteServerBranch(task gocui.Task, branchName string) error {
	svnUrl, err := self.GetSvnUrl()
	if err != nil {
		return err
	}
	fullSvnPath, err := self.resolveSvnBranchPath(branchName)
	if err != nil {
		return err
	}
	// This is user-initiated, so don't pass --non-interactive: svn must be
	// able to ask for credentials, which PromptOnCredentialRequest turns into
	// an in-app prompt.
	targetUrl := svnUrl + "/" + escapeSvnPath(fullSvnPath)
	// A trailing "@" tells svn not to interpret an "@" inside the path as a
	// peg revision.
	if strings.Contains(targetUrl, "@") {
		targetUrl += "@"
	}
	cmdArgs := []string{"svn", "delete", targetUrl, "-m", fmt.Sprintf("Delete branch %s", branchName)}
	err = self.cmd.New(cmdArgs).PromptOnCredentialRequest(task).Run()
	if err == nil {
		self.InvalidateStatusCache()
	}
	return err
}

// resolveSvnBranchPath maps a RemoteBranch.Name (ref relative path after
// stripping "refs/remotes/<svn-remote>/") to the full SVN server path
// relative to the SVN root.
// e.g. branchName="ver_85_V1.0" with config
//
//   branches = branches/rtl_branches/*:refs/remotes/origin/*
//
// return "branches/rtl_branches/ver_85_V1.0".
//
// When multiple mappings could match (e.g. branches RefsPath
// "refs/remotes/origin" is a prefix of trunk RefsPath
// "refs/remotes/origin/trunk"), the longest (most specific) RefsPath
// wins, so trunk/tags refs are not mistaken for branches.
func (self *SvnCommands) resolveSvnBranchPath(branchName string) (string, error) {
	mappings, err := self.GetSvnRefMappings()
	if err != nil {
		return "", err
	}

	remoteName := self.GetSvnRemoteName()
	refsPrefix := "refs/remotes/" + remoteName + "/"
	fullRef := refsPrefix + branchName

	// Find the most specific mapping (longest RefsPath) whose RefsPath
	// either equals fullRef or is a parent prefix of fullRef
	var bestMatch *SvnRefMapping
	for i := range mappings {
		m := &mappings [i]
		if fullRef == m.RefsPath || strings.HasPrefix(fullRef, m.RefsPath + "/") {
			if bestMatch == nil || len(m.RefsPath) > len(bestMatch.RefsPath) {
				bestMatch = m
			}
		}
	}

	if bestMatch == nil {
		// Fail closed: DeleteServerBranch uses this path, and guessing could
		// delete the wrong server path.
		return "", fmt.Errorf("no svn-remote mapping matches branch %q", branchName)
	}

	if fullRef == bestMatch.RefsPath {
		return bestMatch.SvnPath, nil
	}
	remaining := strings.TrimPrefix(fullRef, bestMatch.RefsPath+"/")
	if bestMatch.SvnPath == "" {
		return remaining, nil
	}
	return bestMatch.SvnPath + "/" + remaining, nil
}

// DeleteLocalRef deletes only the local remote-tracking ref (refs/remotes/<svn-remote>/xxx)
// Does not affect the SVN server; safe operation. Uses git update-ref -d rather
// than git branch -D -r because the latter only works for branch-style ref names,
// not for tags paths.
func (self *SvnCommands) DeleteLocalRef(refName string) error {
	cmdArgs := NewGitCmd("update-ref").Arg("-d").Arg(refName).ToArgv()
	return self.cmd.New(cmdArgs).Run()
}

// Fetch runs git svn fetch to retrieve SVN updates. It is the single entry
// point for svn fetches so that every call site shares the same arguments and
// credential handling.
// svnFetchArgs fetches every configured svn-remote: git svn fetch only touches
// the dfault one unless --all is passed.
func (self *SvnCommands) svnFetchArgs() []string {
	builder := NewGitCmd("svn").Arg("fetch")
	if len(self.GetSvnRemoteNames()) > 1 {
		builder = builder.Arg("--all")
	}
	return builder.ToArgv()
}

func (self *SvnCommands) FetchCmdObj(task gocui.Task) *oscommands.CmdObj {
	return self.cmd.New(self.svnFetchArgs()).PromptOnCredentialRequest(task)
}

func (self *SvnCommands) FetchBackgroundCmdObj() *oscommands.CmdObj {
	cmdObj := self.cmd.New(self.svnFetchArgs())
	cmdObj.DontLog().FailOnCredentialRequest()
	cmdObj.SuppressOutputUnlessError()
	return cmdObj
}

func (self *SvnCommands) Fetch(task gocui.Task) error {
	err := self.FetchCmdObj(task).Run()
	if err == nil {
		self.InvalidateStatusCache()
	}
	return err
}

// ShouldNotifyAuthFailure returs true at most once every five minutes when err
// looks like an SVN authentication failure, so callers can show a single
// non-blocking hint instead of spamming one per refresh.
func (self *SvnCommands) ShouldNotifyAuthFailure(err error) bool {
	if err == nil || !svnAuthFailurePattern.MatchString(err.Error()) {
		return false
	}
	self.authHintMutex.Lock()
	defer self.authHintMutex.Unlock()
	if time.Since(self.lastAuthHint) < 5*time.Minute {
		return false
	}
	self.lastAuthHint = time.Now()
	return true
}


// InvalidateStatusCache clears the CheckBranchStatus cache.
// Should be called after git svn fetch to ensure the next check uses fresh data.
func (self *SvnCommands) InvalidateStatusCache() {
	self.statusCacheMutex.Lock()
	self.statusCache = make(map[string]map[string]models.SvnBranchStatus)
	self.statusCacheExpiry = make(map[string]time.Time)
	self.statusCacheAllOK = make(map[string]bool)
	self.statusCacheGen++
	self.statusCacheMutex.Unlock()

	self.upstreamCacheMutex.Lock()
	self.upstreamCache = make(map[string]svnUpstreamCacheEntry)
	self.upstreamCacheMutex.Unlock()

	self.aheadBehindCacheMutex.Lock()
	self.aheadBehindCache = make(map[string]svnAheadBehind)
	self.aheadBehindCacheMutex.Unlock()
}

// GetMissingRefs returns the list of ref paths that exist on the SVN server
// but have not been fetched locally.
// refType: "branches" or "tags"
func (self *SvnCommands) GetMissingRefs(refType string) ([]string, error) {
	statuses, err := self.CheckBranchStatus(refType)
	if err != nil {
		return nil, err
	}
	var missing []string
	for path, status := range statuses {
		if status == models.SvnBranchStatusMissing {
			missing = append(missing, path)
		}
	}
	return missing, nil
}

// CheckBranchStatus detects differences between local refs and the SVN server.
// refType: "branches" or "tags"
// Returns map[refRelPath]models.SvnBranchStatus, where refRelPath is the relative
// path (full ref with "refs/remotes/git-svn/" prefix stripped, e.g.
// "branches/proj1/xxx","tags/R1.0.0”), matching RemoteBranch.Name /
// Prefix(tag.FullRefName(), "refs/remotes/git-svn/") format.
// Result is cached for 60s; returns error if all svn list calls fail (error
// is not cached, next call retries automatically).
func (self *SvnCommands) CheckBranchStatus(refType string) (map[string]models.SvnBranchStatus, error) {
	statuses, _, err := self.checkBranchStatus(refType)
	return statuses, err
}

//CheckBranchStatus merges concurrent checks for the same refType: the first
//caller does the network work, the rest wait for its result instead of
//issuing another (potentially slow) svn list. The mutex only guards the cache
//and in-flight; it is deliberately not held across the network calls.
func (self *SvnCommands) checkBranchStatus(refType string) (map[string]models.SvnBranchStatus, bool, error) {
	// 0. Return from cache hit (within 60s) to avoid redundant svn list requests
	self.statusCacheMutex.Lock()
	if cached, ok := self.statusCache[refType]; ok && time.Now().Before(self.statusCacheExpiry[refType]) {
		allListOK := self.statusCacheAllOK[refType]
		self.statusCacheMutex.Unlock()
		return cached, allListOK, nil
	}
	if inFlight, ok := self.statusInFlight[refType]; ok {
		self.statusCacheMutex.Unlock()
		<-inFlight.done
		return inFlight.statuses, inFlight.allOK, inFlight.err
	}
	gen := self.statusCacheGen
	check := &svnStatusCheck{done: make(chan struct {})}
	self.statusInFlight[refType] = check
	self.statusCacheMutex.Unlock()

  self.runStatusCheck(check, refType, gen)

	return check.statuses, check.allOK, check.err
}

// runStatusCheck runs one status fetch and publishes the result to waiters. It
// always closes check.done and removes the in-flight entry, every on panic, so
// a crashed check can't leave concurrent callers blocked forever.
func (self *SvnCommands) runStatusCheck(check *svnStatusCheck, refType string, gen uint64) {
	defer func () {
		if r := recover(); r != nil {
			check.err = fmt.Errorf("svn status check panicked: %v", r)
		}

		self.statusCacheMutex.Lock()
		// Only cache successful results, and only if nothing invalidated the
		// cache while we were fetching.
		if check.err == nil && check.statuses != nil && gen == self.statusCacheGen {
			self.statusCache[refType] = check.statuses
			self.statusCacheExpiry[refType] = time.Now().Add(statusCacheTTL)
			self.statusCacheAllOK[refType] = check.allOK
		}
		// Close before deleting so that a waiter that finds the in-flight
		// entry has a closed channel to receive from.
		close(check.done)
		delete(self.statusInFlight, refType)
		self.statusCacheMutex.Unlock()
	}()

	check.statuses, check.allOK, check.err = self.fetchBranchStatus(refType)
}

func (self *SvnCommands) fetchBranchStatus(refType string) (map[string]models.SvnBranchStatus, bool, error) {
  svnUrl, err := self.GetSvnUrl()
	if err != nil {
		return nil, false, err
	}

	mappings, _ := self.GetSvnRefMappings()
	refsPrefix := "refs/remotes/" + self.GetSvnRemoteName() + "/"

	// 1. Get local refs (iterate over all mappings of this type's RefsPath,
	// to handle configs where refs are mapped to non-standard paths,
	// e.g. tags = tags/*:refs/remotes/svn/releases/*)
	localRefs := make(map[string]bool)
	var failedMappings []SvnRefMapping
    for _, m := range mappings {
		if m.Type != refType {
			continue
		}
		output, refErr := self.cmd.New(
			NewGitCmd("for-each-ref").Arg("--format=%(refname)").Arg(m.RefsPath).ToArgv(),
		).DontLog().RunWithOutput()
		if refErr != nil {
			failedMappings = append(failedMappings, m)
			continue
		}
		for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
			if line := strings.TrimSpace(line); line != "" {
				// Key is normalized to ref relative path
				localRefs[strings.TrimPrefix(line, refsPrefix)] = true
			}
		}
	}
	// Exlude refs belonging to other mapping types to avoid false Stale detection.
	// e.g. if branches RefsPath is refs/remotes/svn, it matches trunk and tags/*,
	// but those belong to trunk and tags types respectively and should not appear
	// in branches localRefs. Only exclude when another mapping's RefsPath falls
	// within the range of the current refType's mapping RefsPath - because only
	// then could for-each-ref return refs of another type. Conversely, if the
	// current refType's RefsPath is more specific (e.g. tags at
	// ref/remotes/svn/tags), for-each-ref won't return other types' refs, so
	// no exlusion is needed.
	for _, other := range mappings {
		if other.Type == refType {
			continue
		}
		isSubPath := false
		for _, m := range mappings {
			if m.Type == refType && (other.RefsPath == m.RefsPath || strings.HasPrefix(other.RefsPath, m.RefsPath+"/")) {
				isSubPath = true
				break
			}
		}
		if !isSubPath {
			continue
		}
		for ref := range localRefs {
			fullRef := refsPrefix + ref
			if fullRef == other.RefsPath || strings.HasPrefix(fullRef, other.RefsPath+"/") {
				delete(localRefs, ref)
			}
		}
	}

	// 2. Get branch list from SVN server (iterate over all SvnRefMappings)
	svnBranches := make(map[string]bool)
	allListOK := true
	listAttempts := 0
	listSuccesses := 0
	var lastListErr error
	for _, m := range mappings {
		if m.Type != refType {
			continue
		}
	listAttempts++
		// Use --non-interactive to prevent permanent blocking on network issues
		svnListOutput, listErr := self.cmd.New(
			[]string{"svn", "list", "--non-interactive", svnUrl+"/"+escapeSvnPath(m.SvnPath)},
		).DontLog().RunWithOutput()
		if listErr != nil {
			allListOK = false
		lastListErr = listErr
			failedMappings = append(failedMappings, m)
			self.GitCommon.Log.Warnf("svn list failed for %s: %v", svnUrl+"/"+m.SvnPath, listErr)
			continue
		}
		listSuccesses++
		for _, line := range strings.Split(strings.TrimSpace(svnListOutput), "\n") {
			if line := strings.TrimSpace(line); line !=  "" {
				name := strings.TrimSuffix(line, "/")
				// Map SVN path to ref relative path, matching localRefs key format.
				// m.RefsPath has no trailing slash after wildcard stripping
				// (e.g. refs/remotes/svn), so prepend "/" bofore TrimPrefix
				// refsPrefix (e.g. refs/remotes/svn/), otherwise TrimPrefix
				// won't match and the key becomes the full ref path instead
				// of the relative path.
				svnBranches[strings.TrimPrefix(m.RefsPath+"/", refsPrefix)+name] = true
			}
		}
	}

	// 3. Compare differences
	result := make(map[string]models.SvnBranchStatus)
	allPaths := make(map[string]bool)
	for k := range localRefs {
		allPaths[k] = true
	}
	for k := range svnBranches {
		allPaths[k] = true
	}

	for path := range allPaths {
		hasLocal := localRefs[path]
		hasSvn := svnBranches[path]
		var status models.SvnBranchStatus
		switch {
			case hasLocal && hasSvn :
				status = models.SvnBranchStatusOk
			case hasLocal && !hasSvn :
				if pathCoveredByFailedMapping(path, refsPrefix, failedMappings) {
					status = models.SvnBranchStatusUnknown
				} else {
					status = models.SvnBranchStatusStale
				}
			case !hasLocal && hasSvn :
				status = models.SvnBranchStatusMissing
			default:
				status = models.SvnBranchStatusUnknown
		}
		result[path] = status
	}
	// Surface a hard failure when every svn list call failed so callers (e.g.
	// the auth-failure toast) can react. A partial failure still returns the
	// partial result with allListOK=false so nothing is wrongly marked stale.
	if listAttempts > 0 && listSuccesses == 0 {
		return result, false, fmt.Errorf("svn list failed for all %q mappings: %w", refType, lastListErr)
	}
	return result, allListOK, nil
}

// pathCoveredByFailedMapping reports whether relPath falls under one of the
// mappings whose svn list failed, so its absense from svnBranches must not be
// interpreted as the ref having been deleted on the server.
func pathCoveredByFailedMapping(relPath string, refsPrefix string, failedMappings []SvnRefMapping) bool {
  fullRef := refsPrefix + relPath
	for _, m := range failedMappings {
		if fullRef == m.RefsPath || strings.HasPrefix(fullRef, m.RefsPath+"/") {
			return true
		}
	}
	return false
}


