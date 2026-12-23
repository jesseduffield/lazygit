package git_commands

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// CommitLog holds the commits that git log returned for LoadCommitLog,
// without the rebase todos, and what a later call needs to reuse them
type CommitLog struct {
	commits []*models.Commit

	// What the commits were loaded for, and the git.log.order config that
	// they were loaded with
	opts  CommitLogOptions
	order string
	// Whether there may be more commits, because git hasn't output all of
	// them yet
	truncated bool
	// Whether git log had more commits to output after the first batch
	firstBatchTruncated bool
	// How long git log took to output the first batch of commits
	firstBatchDuration time.Duration

	// The sets that the statuses of the commits were computed from. In a
	// divergence log, those of the remote commits are computed from
	// remoteUnmergedHashes instead of unmergedHashes.
	unmergedHashes       *set.Set[string]
	unpushedHashes       *set.Set[string]
	remoteUnmergedHashes *set.Set[string]

	// In a log of several refs, the commits that the ref of the log can't
	// reach; nil in other logs
	otherBranchesHashes *set.Set[string]
	// In a log of several refs, the commit that the ref of the log pointed
	// to; empty in other logs, or if git couldn't tell
	refHash string

	// What the refs pointed to when the commits got their decorations, or nil
	// if we don't know, because a ref changed while they were loaded
	refTargets *refTargets

	// The refs of opts.OtherRefs.Refs that didn't exist when the log was
	// loaded
	missingRefs []string
}

// CommitCount returns the number of commits in the log
func (self *CommitLog) CommitCount() int {
	return len(self.commits)
}

// Commits returns the commits of the log
func (self *CommitLog) Commits() []*models.Commit {
	return self.commits
}

// HasMoreToLoad returns whether there may be more commits than these
func (self *CommitLog) HasMoreToLoad() bool {
	return self.truncated
}

// FirstBatchTruncated returns whether git log had more commits to output after
// the first batch. Unlike HasMoreToLoad, it doesn't depend on the earlier log
// whose commits this one reuses, which may have been loaded completely. It
// returns false if git log didn't run, because the log reuses all commits of an
// earlier log, or updates an earlier log of several refs in place.
func (self *CommitLog) FirstBatchTruncated() bool {
	return self.firstBatchTruncated
}

// FirstBatchDuration returns how long git log took to output the first batch
// of commits. It is zero if the log reuses all commits of an earlier log, or
// updates an earlier log of several refs in place, and git log didn't run.
func (self *CommitLog) FirstBatchDuration() time.Duration {
	return self.firstBatchDuration
}

// setStatuses sets the statuses of commits, which are commits of the log
func (self *CommitLog) setStatuses(commits []*models.Commit) {
	if self.opts.RefToShowDivergenceFrom == "" {
		setCommitStatuses(self.unpushedHashes, self.unmergedHashes, commits)
		return
	}

	// The remote commits come first
	localStart := slices.IndexFunc(commits, func(commit *models.Commit) bool {
		return commit.Divergence == models.DivergenceLeft
	})
	if localStart == -1 {
		localStart = len(commits)
	}
	setCommitStatuses(self.unpushedHashes, self.remoteUnmergedHashes, commits[:localStart])
	setCommitStatuses(self.unpushedHashes, self.unmergedHashes, commits[localStart:])
}

// MissingRefs returns the refs of the Refs of the OtherRefs of the log that
// didn't exist when it was loaded. The log doesn't show their commits.
func (self *CommitLog) MissingRefs() []string {
	return self.missingRefs
}

// RefHash returns the commit that the ref of a log of several refs pointed to
// when the log was loaded, or "" for other logs. The commits of other branches
// are those that this commit can't reach. The commit may not be among the
// commits of the log yet, if more are still to come.
func (self *CommitLog) RefHash() string {
	return self.refHash
}

// markCommitsOfOtherBranches sets NotOnCurrentBranch for those of commits,
// which are commits of the log, that the ref of the log can't reach
func (self *CommitLog) markCommitsOfOtherBranches(commits []*models.Commit) {
	if self.otherBranchesHashes == nil {
		return
	}

	for _, commit := range commits {
		commit.NotOnCurrentBranch = self.otherBranchesHashes.Includes(commit.Hash())
	}
}

// resolveRef returns the commit that refName points to, or "" if git can't
// tell, for example because HEAD doesn't point to a commit yet
func (self *CommitLoader) resolveRef(refName string) string {
	output, err := self.cmd.New(
		NewGitCmd("rev-parse").Arg("--verify", "--quiet", refName+"^{commit}").ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

// isReusableFor reports whether LoadCommitLog can reuse the commits of the log
// for a log loaded with opts, the given git.log.order config and the given main
// branches. The log may be one of another ref, or of other refs, but not a log
// of several refs for the log of a single ref, or the other way round.
func (self *CommitLog) isReusableFor(opts CommitLogOptions, order string, mainBranches []string) bool {
	return self.order == order && self.refTargets != nil && self.opts.OtherRefs.IsEmpty() == opts.OtherRefs.IsEmpty() &&
		// The statuses of the commits were computed from the same kinds of
		// sets
		(self.unmergedHashes == nil) == (len(mainBranches) == 0) &&
		(self.unpushedHashes != nil) == hasUnpushedHashes(opts)
}

// What HEAD and the refs point to. The decorations of a commit (%D) depend on
// nothing else.
type refTargets struct {
	head string
	// The branch that HEAD is on, or "HEAD" if it is detached
	headRef string
	// The commit that each ref points to; for a tag, the commit that it tags
	refs map[string]string
	// The full name of the upstream of each local branch that has one, also
	// if the upstream doesn't exist
	upstreams map[string]string
}

// target returns the commit that refName points to. refName is HEAD, the full
// name of a ref, or a commit hash.
func (self *refTargets) target(refName string) string {
	if refName == "HEAD" {
		return self.head
	}
	if hash, ok := self.refs[refName]; ok {
		return hash
	}
	return refName
}

func (self *refTargets) equal(other *refTargets) bool {
	return self.head == other.head && self.headRef == other.headRef && maps.Equal(self.refs, other.refs) &&
		maps.Equal(self.upstreams, other.upstreams)
}

// refNames returns the full names of the refs that otherRefs names one by one
// rather than by their kinds, in the order in which the log gets them. It
// leaves out those that don't exist.
func (self *refTargets) refNames(otherRefs OtherRefs) []string {
	var result []string
	addUpstreamOf := func(branch string) {
		if upstream, ok := self.upstreams[branch]; ok {
			if _, exists := self.refs[upstream]; exists {
				result = append(result, upstream)
			}
		}
	}
	if otherRefs.UpstreamOf != "" {
		addUpstreamOf(otherRefs.UpstreamOf)
	}
	if otherRefs.UpstreamsOfLocalBranches {
		for _, branch := range slices.Sorted(maps.Keys(self.upstreams)) {
			addUpstreamOf(branch)
		}
	}
	for _, name := range otherRefs.Refs {
		if _, exists := self.refs[name]; exists {
			result = append(result, name)
		}
	}
	return lo.Uniq(result)
}

// changedCommits returns the commits whose decorations may differ between
// self and other: those that a ref pointed to that changed, before or after
// the change
func (self *refTargets) changedCommits(other *refTargets) *set.Set[string] {
	result := set.New[string]()
	if self.head != other.head || self.headRef != other.headRef {
		result.Add(self.head, other.head)
	}
	for ref, hash := range self.refs {
		if otherHash := other.refs[ref]; otherHash != hash {
			result.Add(hash)
			if otherHash != "" {
				result.Add(otherHash)
			}
		}
	}
	for ref, hash := range other.refs {
		if _, ok := self.refs[ref]; !ok {
			result.Add(hash)
		}
	}
	return result
}

func (self *CommitLoader) getRefTargets() (*refTargets, error) {
	headOutput, _, err := self.cmd.New(
		NewGitCmd("rev-parse").Arg("HEAD", "--symbolic-full-name", "HEAD").ToArgv(),
	).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	headLines := utils.SplitLines(headOutput)
	if len(headLines) != 2 {
		return nil, errors.New("unexpected output of git rev-parse: " + headOutput)
	}

	refsOutput, _, err := self.cmd.New(
		NewGitCmd("for-each-ref").Arg("--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)").ToArgv(),
	).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	refs := map[string]string{}
	upstreams := map[string]string{}
	for _, line := range utils.SplitLines(refsOutput) {
		fields := strings.Split(line, "\x00")
		if len(fields) != 4 {
			continue
		}
		refs[fields[0]] = fields[1]
		if fields[2] != "" {
			refs[fields[0]] = fields[2]
		}
		if fields[3] != "" {
			upstreams[fields[0]] = fields[3]
		}
	}

	return &refTargets{head: headLines[0], headRef: headLines[1], refs: refs, upstreams: upstreams}, nil
}

// How far down the commits that it loaded before LoadCommitLog looks for a
// commit at which it can continue with them
const reuseSearchDepth = 2000

// LoadCommitLog loads a log for a panel that loads it again whenever
// something changes. It loads the first firstBatchSize commits, and returns a
// continuation that loads the others in the same git log, or nil if there are
// no others. The caller must either continue or stop the continuation.
//
// For the log of a single ref, unfiltered and without --all, it reuses the
// commits of previous logs where it can. previous are results of earlier
// calls: the last one for the panel, and those of other panels, whose logs may
// share most of their commits with this one.
//
//   - If one of them starts at the commit that the ref points to now, it
//     reuses all of its commits. The log of a ref depends on nothing else.
//   - Otherwise, it looks for a commit that is a cut point both in the first
//     batch and in one of the previous logs: every parent link from the
//     commits above it leads to it. The commits below such a commit are
//     exactly its ancestors, whichever ref the log is for, so the new commits
//     above it followed by the previous commits from it on are the log of the
//     ref.
//
// For an unfiltered log of several refs, it reuses all commits of a previous
// log with the same OtherRefs if HEAD and all refs still point to the same
// commits; the log depends on nothing else. Otherwise, if a previous log of
// several refs has all of its commits, it updates that log in place (see
// updateLogOfSeveralRefs). It can't splice logs of several refs: other refs
// may point to the commits below a cut point, so these aren't necessarily the
// ancestors of the cut point.
//
// It updates the statuses, decorations and NotOnCurrentBranch flags of the
// commits it reuses. The commits that it returns are those of the log, after
// the rebase todos if opts asks for them.
func (self *CommitLoader) LoadCommitLog(
	opts CommitLogOptions,
	firstBatchSize int,
	previous ...*CommitLog,
) ([]*models.Commit, *CommitLog, *CommitLogContinuation, error) {
	// For other logs, the commits below a cut point aren't necessarily
	// its ancestors, or not all of them
	reusable := opts.FilterPath == "" && opts.FilterAuthor == "" && opts.RefToShowDivergenceFrom == ""
	var refTargetsBefore *refTargets
	if reusable || opts.OtherRefs.namesRefs() {
		var err error
		refTargetsBefore, err = self.getRefTargets()
		// For example, HEAD doesn't point to a commit yet
		reusable = reusable && err == nil
	}
	if refTargetsBefore != nil {
		opts.refNames = refTargetsBefore.refNames(opts.OtherRefs)
	}
	if !reusable {
		previous = nil
	}

	var todoCommits []*models.Commit
	if opts.IncludeRebaseCommits && opts.FilterPath == "" {
		var err error
		todoCommits, err = self.MergeRebasingCommits(opts.HashPool, nil)
		if err != nil {
			return nil, nil, nil, err
		}
	}

	mainBranches := opts.MainBranches.Get()
	order := self.UserConfig().Git.Log.Order
	previous = lo.Filter(previous, func(previous *CommitLog, _ int) bool {
		return previous != nil && previous.isReusableFor(opts, order, mainBranches)
	})

	log := &CommitLog{opts: opts, order: order}
	if refTargetsBefore != nil {
		log.missingRefs = lo.Reject(opts.OtherRefs.Refs, func(name string, _ int) bool {
			_, exists := refTargetsBefore.refs[name]
			return exists
		})
	}
	var loaded loadedLog
	var logErr error
	wg := sync.WaitGroup{}
	wg.Go(utils.SafeFunc(func() {
		loaded, logErr = self.loadOrReuseLog(opts, firstBatchSize, previous, refTargetsBefore)
	}))
	wg.Go(utils.SafeFunc(func() {
		log.unmergedHashes = self.getUnmergedHashes(opts, mainBranches, nil)
		if len(mainBranches) > 0 && opts.RefToShowDivergenceFrom != "" {
			log.remoteUnmergedHashes = self.getReachableHashes(nil, []string{opts.RefToShowDivergenceFrom}, nil, mainBranches)
		}
	}))
	if !opts.OtherRefs.IsEmpty() && len(previous) > 0 && previous[0].opts.OtherRefs.equal(opts.OtherRefs) &&
		previous[0].refTargets.equal(refTargetsBefore) {
		// The previous log is one of the same refs, and none of them moved
		// since it was loaded
		log.refHash = previous[0].refHash
		log.otherBranchesHashes = previous[0].otherBranchesHashes
	} else if !opts.OtherRefs.IsEmpty() {
		wg.Go(utils.SafeFunc(func() {
			log.refHash = self.resolveRef(opts.RefName)
			log.otherBranchesHashes = self.getReachableHashes(nil, opts.OtherRefs.args(), opts.refNames, []string{lo.CoalesceOrEmpty(log.refHash, opts.RefName)})
		}))
	}
	log.unpushedHashes = self.getUnpushedHashes(opts, mainBranches, nil)
	wg.Wait()
	if logErr != nil {
		return nil, nil, nil, logErr
	}
	log.commits = loaded.commits
	log.truncated = loaded.truncated
	log.firstBatchTruncated = loaded.firstBatchTruncated
	log.firstBatchDuration = loaded.firstBatchDuration

	log.setStatuses(loaded.newCommits)
	log.markCommitsOfOtherBranches(loaded.newCommits)
	if loaded.reusedLog != nil {
		updated, err := self.updateReusedCommits(opts.HashPool, log.commits, loaded.reusedLog, log, refTargetsBefore)
		if err != nil {
			// We don't know which statuses and decorations the reused commits
			// have, so load all of them afresh. The log that reuses them has
			// no git log of its own that would need to be stopped.
			return self.LoadCommitLog(opts, firstBatchSize)
		}
		log.commits = updated
	}

	// If a ref changed while we were loading, we don't know which
	// decorations the commits have
	if reusable {
		if refTargetsAfter, err := self.getRefTargets(); err == nil && refTargetsAfter.equal(refTargetsBefore) {
			log.refTargets = refTargetsBefore
		}
	}

	var more *CommitLogContinuation
	if log.truncated {
		more = &CommitLogContinuation{loader: self, log: log, stream: loaded.stream}
	}

	if len(todoCommits) == 0 {
		// The same list as before if nothing changed, so that the panel can
		// keep what it computed from it
		return log.commits, log, more, nil
	}
	return slices.Concat(todoCommits, log.commits), log, more, nil
}

// loadedLog is the log that loadOrReuseLog returns
type loadedLog struct {
	commits []*models.Commit
	// Whether there may be more commits than these
	truncated bool
	// The commits among commits that git log output for this log. The others
	// are commits of reusedLog, one of the earlier logs, if it isn't nil.
	newCommits []*models.Commit
	reusedLog  *CommitLog
	// If there may be more commits, and they come from a git log that
	// loadOrReuseLog started, the stream that outputs them
	stream *commitStream
	// Whether git log had more commits to output after the first batch, and
	// how long it took to output the first batch. They are false and zero if
	// loadOrReuseLog didn't start git log.
	firstBatchTruncated bool
	firstBatchDuration  time.Duration
}

// loadOrReuseLog returns the log. previous are logs of single refs whose
// commits it may reuse, and refTargets says what the refs point to.
func (self *CommitLoader) loadOrReuseLog(
	opts CommitLogOptions,
	firstBatchSize int,
	previous []*CommitLog,
	refTargets *refTargets,
) (loadedLog, error) {
	if !opts.OtherRefs.IsEmpty() {
		for _, previous := range previous {
			if loaded, ok := self.reuseLogOfSeveralRefs(opts, previous, refTargets); ok {
				return loaded, nil
			}
		}
		// A log of several refs can't reuse part of another one (see
		// LoadCommitLog)
		previous = nil
	}

	for _, previous := range previous {
		if len(previous.commits) > 0 && previous.commits[0].Hash() == refTargets.target(opts.RefName) {
			return loadedLog{
				commits:   previous.commits,
				truncated: previous.truncated,
				reusedLog: previous,
			}, nil
		}
	}

	start := time.Now()
	stream := self.startCommitStream(opts)
	commits, more, err := stream.read(firstBatchSize)
	if err != nil {
		stream.stop()
		return loadedLog{}, err
	}
	firstBatchDuration := time.Since(start)

	for _, previous := range previous {
		if spliced, newCount, ok := spliceLogs(commits, previous.commits); ok {
			stream.stop()
			return loadedLog{
				commits:             spliced,
				truncated:           previous.truncated,
				newCommits:          spliced[:newCount],
				reusedLog:           previous,
				firstBatchTruncated: more,
				firstBatchDuration:  firstBatchDuration,
			}, nil
		}
	}

	if !more {
		return loadedLog{
			commits:            commits,
			newCommits:         commits,
			firstBatchDuration: firstBatchDuration,
		}, nil
	}
	return loadedLog{
		commits:             commits,
		truncated:           true,
		newCommits:          commits,
		stream:              stream,
		firstBatchTruncated: true,
		firstBatchDuration:  firstBatchDuration,
	}, nil
}

// The most commits that updateLogOfSeveralRefs loads for a log of several refs
// that it updates in place. If there are more, for example after a fetch, the
// log is loaded afresh, and shows its first batch of commits sooner.
const maxCommitsToAddInPlace = 10_000

// reuseLogOfSeveralRefs returns the log of several refs for opts, made of the
// commits of previous, an earlier log of several refs, and those that it
// doesn't have. It returns false if it can't make it this way.
func (self *CommitLoader) reuseLogOfSeveralRefs(opts CommitLogOptions, previous *CommitLog, refTargets *refTargets) (loadedLog, bool) {
	if previous.opts.OtherRefs.equal(opts.OtherRefs) && previous.refTargets.equal(refTargets) {
		// The log depends on nothing else
		return loadedLog{
			commits:   previous.commits,
			truncated: previous.truncated,
			reusedLog: previous,
		}, true
	}
	if previous.truncated {
		// The update needs all commits of previous
		return loadedLog{}, false
	}

	commits, newCommits, ok, err := self.updateLogOfSeveralRefs(opts, previous, refTargets)
	if err != nil {
		self.Log.Warnf("Failed to update the log of several refs: %v", err)
		return loadedLog{}, false
	}
	if !ok {
		return loadedLog{}, false
	}
	return loadedLog{
		commits:    commits,
		newCommits: newCommits,
		reusedLog:  previous,
	}, true
}

// updateLogOfSeveralRefs returns the commits of the log of several refs for
// opts, given previous, an earlier log of several refs that has all of its
// commits, and refTargets, which says what the refs point to now. The log has
// the commits of previous that the refs can still reach, and newCommits, which
// it loads: those that the refs can reach now and previous doesn't have. It
// puts them in the order in which git log outputs them (see sortLikeGitLog).
// This is much quicker than loading the log afresh, unless there are many new
// commits; it returns false then, or if it can't tell the order.
func (self *CommitLoader) updateLogOfSeveralRefs(
	opts CommitLogOptions,
	previous *CommitLog,
	refTargets *refTargets,
) ([]*models.Commit, []*models.Commit, bool, error) {
	oldStartPoints := previous.refTargets.startPoints(previous.opts.RefName, previous.opts.OtherRefs)
	newStartPoints := refTargets.startPoints(opts.RefName, opts.OtherRefs)
	oldStartPointSet := set.NewFromSlice(oldStartPoints)
	newStartPointSet := set.NewFromSlice(newStartPoints)

	// Only the new start points can reach commits that previous doesn't
	// have, and only the old ones those that the log doesn't have
	addedStartPoints := lo.Uniq(lo.Reject(newStartPoints, func(hash string, _ int) bool {
		return oldStartPointSet.Includes(hash)
	}))
	newCommits, ok, err := self.loadCommitsNotIn(opts, addedStartPoints, oldStartPoints)
	if err != nil || !ok {
		return nil, nil, false, err
	}
	removedStartPoints := lo.Uniq(lo.Reject(oldStartPoints, func(hash string, _ int) bool {
		return newStartPointSet.Includes(hash)
	}))
	droppedCommits, err := self.getCommitsNotIn(opts.HashPool, removedStartPoints, newStartPoints)
	if err != nil {
		return nil, nil, false, err
	}

	commits := make([]*models.Commit, 0, len(newCommits)+len(previous.commits))
	commits = append(commits, newCommits...)
	for _, commit := range previous.commits {
		if !droppedCommits.Includes(commit.HashPtr()) {
			commits = append(commits, commit)
		}
	}

	sorted, ok, err := self.sortLikeGitLog(commits, previous.order, newStartPoints)
	if err != nil || !ok {
		return nil, nil, false, err
	}
	if slices.Equal(sorted, previous.commits) {
		// The same list as before, so that the panel can keep what it
		// computed from it
		sorted = previous.commits
	}
	return sorted, newCommits, true, nil
}

// loadCommitsNotIn loads the commits that startPoints reach and notStartPoints
// don't, for the log of opts. It returns false if there are more than
// maxCommitsToAddInPlace of them.
func (self *CommitLoader) loadCommitsNotIn(opts CommitLogOptions, startPoints []string, notStartPoints []string) ([]*models.Commit, bool, error) {
	if len(startPoints) == 0 {
		return nil, true, nil
	}

	cmdObj := self.cmd.New(
		NewGitCmd("log").
			Arg("--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature").
			ToArgv(),
	).SetStdin(revisionsForStdin(startPoints, notStartPoints)).DontLog()
	var commits []*models.Commit
	tooMany := false
	err := self.streamLog(cmdObj, opts, nil, func(commit *models.Commit) bool {
		if len(commits) == maxCommitsToAddInPlace {
			tooMany = true
			return true
		}
		commits = append(commits, commit)
		return false
	})
	if tooMany {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return commits, true, nil
}

// getCommitsNotIn returns the commits that startPoints reach and
// notStartPoints don't, as entries of hashPool
func (self *CommitLoader) getCommitsNotIn(hashPool *utils.StringPool, startPoints []string, notStartPoints []string) (*set.Set[*string], error) {
	result := set.New[*string]()
	if len(startPoints) == 0 {
		return result, nil
	}

	err := self.cmd.New(NewGitCmd("rev-list").Arg("--stdin").ToArgv()).
		SetStdin(revisionsForStdin(startPoints, notStartPoints)).
		DontLog().
		RunAndProcessLines(func(line string) (bool, error) {
			result.Add(hashPool.Add(line))
			return false, nil
		})
	return result, err
}

// revisionsForStdin returns what to pass to git rev-list --stdin or git log
// --stdin for the commits that startPoints reach and notStartPoints don't. There
// are too many for the command line on Windows.
func revisionsForStdin(startPoints []string, notStartPoints []string) string {
	lines := slices.Concat(startPoints, lo.Map(notStartPoints, func(hash string, _ int) string { return "^" + hash }))
	return strings.Join(lines, "\n")
}

// spliceLogs looks for a commit that is a cut point in both newCommits and the
// first reuseSearchDepth commits of oldCommits, and returns the commits of
// newCommits above it, followed by the commits of oldCommits from it on. It
// also returns how many of the commits come from newCommits.
func spliceLogs(newCommits []*models.Commit, oldCommits []*models.Commit) ([]*models.Commit, int, bool) {
	oldPrefix := oldCommits[:min(len(oldCommits), reuseSearchDepth)]
	oldCutPoints := map[*string]int{}
	for i, isCutPoint := range cutPoints(oldPrefix) {
		if isCutPoint {
			oldCutPoints[oldPrefix[i].HashPtr()] = i
		}
	}

	for i, isCutPoint := range cutPoints(newCommits) {
		if !isCutPoint {
			continue
		}
		if j, ok := oldCutPoints[newCommits[i].HashPtr()]; ok {
			return slices.Concat(newCommits[:i], oldCommits[j:]), i, true
		}
	}

	return nil, 0, false
}

// cutPoints returns which of commits, a log of a single ref, are cut points:
// commits that every parent link from the commits above them leads to. The
// commits below a cut point are exactly its ancestors, whatever order git
// put them in.
func cutPoints(commits []*models.Commit) []bool {
	result := make([]bool, len(commits))
	// The parents of the commits so far that didn't come yet
	pending := set.New[*string]()
	for i, commit := range commits {
		pending.Remove(commit.HashPtr())
		result[i] = pending.Len() == 0
		pending.Add(commit.ParentPtrs()...)
	}
	return result
}

// updateReusedCommits returns commits, the commits of log, with the statuses,
// decorations and NotOnCurrentBranch flags that log and refTargets say they
// should have now. Those that log reuses from previous may still have the ones
// they had there; the others got theirs when git log output them. It never
// modifies a commit, because the reused ones are still on display; it replaces
// those that change with copies.
func (self *CommitLoader) updateReusedCommits(
	hashPool *utils.StringPool,
	commits []*models.Commit,
	previous *CommitLog,
	log *CommitLog,
	refTargets *refTargets,
) ([]*models.Commit, error) {
	statusChanges := symmetricDifference(previous.unmergedHashes, log.unmergedHashes)
	statusChanges.Add(symmetricDifference(previous.unpushedHashes, log.unpushedHashes).ToSlice()...)
	// The ref of a log of several refs may have moved
	otherBranchesChanges := symmetricDifference(previous.otherBranchesHashes, log.otherBranchesHashes)

	decorations, err := self.getDecorations(hashPool, previous.refTargets.changedCommits(refTargets))
	if err != nil {
		return nil, err
	}

	if statusChanges.Len() == 0 && otherBranchesChanges.Len() == 0 && len(decorations) == 0 {
		return commits, nil
	}

	result := slices.Clone(commits)
	for i, commit := range commits {
		status := commit.Status
		if statusChanges.Includes(commit.Hash()) {
			status = commitStatus(commit.Hash(), log.unpushedHashes, log.unmergedHashes)
		}
		notOnCurrentBranch := commit.NotOnCurrentBranch
		if otherBranchesChanges.Includes(commit.Hash()) {
			notOnCurrentBranch = log.otherBranchesHashes.Includes(commit.Hash())
		}
		decorated, decorationChanged := decorations[commit.Hash()]
		if status == commit.Status && notOnCurrentBranch == commit.NotOnCurrentBranch && (!decorationChanged ||
			(slices.Equal(decorated.Decorations(), commit.Decorations()) && slices.Equal(decorated.Tags(), commit.Tags()))) {
			continue
		}

		updated := *commit
		updated.Status = status
		updated.NotOnCurrentBranch = notOnCurrentBranch
		if decorationChanged {
			updated.SetDecorations(decorated.Decorations())
			updated.SetTags(decorated.Tags())
		}
		result[i] = &updated
	}
	return result, nil
}

// getDecorations loads the given commits, for their decorations
func (self *CommitLoader) getDecorations(hashPool *utils.StringPool, hashes *set.Set[string]) (map[string]*models.Commit, error) {
	result := map[string]*models.Commit{}
	if hashes.Len() == 0 {
		return result, nil
	}

	cmdObj := self.cmd.New(
		NewGitCmd("log").
			Arg("--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature").
			ToArgv(),
	).SetStdin(strings.Join(hashes.ToSlice(), "\n")).DontLog()

	err := cmdObj.RunAndProcessLines(func(line string) (bool, error) {
		if line == "" || line[0] != commitMarker {
			return false, nil
		}
		if commit := self.extractCommitFromLine(hashPool, line[1:], false); commit != nil {
			result[commit.Hash()] = commit
		}
		return false, nil
	})
	return result, err
}

func symmetricDifference(a *set.Set[string], b *set.Set[string]) *set.Set[string] {
	result := set.New[string]()
	if a == nil || b == nil {
		return result
	}
	for _, hash := range a.ToSlice() {
		if !b.Includes(hash) {
			result.Add(hash)
		}
	}
	for _, hash := range b.ToSlice() {
		if !a.Includes(hash) {
			result.Add(hash)
		}
	}
	return result
}

// CommitLogContinuation loads the commits that come after those of a
// CommitLog, from the git log that LoadCommitLog started. Whoever gets one must
// call either Continue or Stop; until then, git waits for its output to be
// read.
type CommitLogContinuation struct {
	loader *CommitLoader
	log    *CommitLog
	// nil if the commits of the log were reused from a log that was still
	// loading; Continue starts a git log of its own then
	stream *commitStream
}

// How often Continue passes on the commits that it loaded in the meantime
const continueLogInterval = 100 * time.Millisecond

// ErrCommitLogChanged is what Continue returns if git no longer outputs the
// commits of the log in the same order, so that it can't add more commits to
// them. The caller has to load the log afresh.
var ErrCommitLogChanged = errors.New("the commit log changed")

// Continue loads the commits that come after those of the log. It calls
// onBatch with the log extended by each batch of them, a few times per second,
// until there are no more commits, or stop is closed.
func (self *CommitLogContinuation) Continue(stop <-chan struct{}, onBatch func(*CommitLog)) error {
	if self.stream == nil {
		stream, status, err := self.loader.restartLog(self.log, stop)
		if err != nil || status == batchStopped {
			return err
		}
		self.stream = stream
	}
	defer self.stream.stop()

	current := *self.log
	// The list that we append to must be ours alone. Others may still use the
	// commits of the log, but never the elements after them, so after this the
	// list grows into memory that nobody else sees.
	current.commits = slices.Clip(current.commits)
	for {
		batch, status, err := self.stream.readBatch(continueLogInterval, stop)
		if err != nil || status == batchStopped {
			return err
		}

		current.setStatuses(batch)
		current.markCommitsOfOtherBranches(batch)
		next := current
		next.commits = append(current.commits, batch...)
		next.truncated = status == batchMore
		onBatch(&next)
		if status == batchLast {
			return nil
		}
		current = next
	}
}

// Stop stops the git log without loading the commits that come after those of
// the log
func (self *CommitLogContinuation) Stop() {
	if self.stream != nil {
		self.stream.stop()
	}
}

// restartLog starts a git log whose next commit is the one after the commits
// of log. It lets git start at the first commit of log, because the ref of
// the log may point elsewhere by now, and skip the commits that log has. A log
// of several refs starts at all of them again, because it depends on them; it
// is only reused if they didn't move.
// Git outputs the commits of a log in the same order every time, but
// restartLog doesn't rely on that without a check: it lets git output the
// last commit of log again, and compares it with the one that log has.
func (self *CommitLoader) restartLog(log *CommitLog, stop <-chan struct{}) (*commitStream, batchStatus, error) {
	last := len(log.commits) - 1
	opts := log.opts
	if opts.OtherRefs.IsEmpty() {
		opts.RefName = log.commits[0].Hash()
	}
	opts.Skip = last
	stream := self.startCommitStream(opts)
	next, status, err := stream.next(stop)
	if err != nil || status == batchStopped {
		stream.stop()
		return nil, status, err
	}
	if next == nil || next.Hash() != log.commits[last].Hash() {
		stream.stop()
		return nil, batchLast, ErrCommitLogChanged
	}

	return stream, batchMore, nil
}
