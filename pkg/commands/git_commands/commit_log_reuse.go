package git_commands

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// CommitLog holds the commits that git log returned for GetCommitsReusing,
// without the rebase todos, and what a later call needs to reuse them
type CommitLog struct {
	commits []*models.Commit

	// What the commits were loaded for
	key commitLogKey
	// Whether git log stopped at the limit, so that there may be more commits
	truncated bool

	// The sets that the statuses of the commits were computed from
	unmergedHashes *set.Set[string]
	unpushedHashes *set.Set[string]

	// What the refs pointed to when the commits got their decorations, or nil
	// if we don't know, because a ref changed while they were loaded
	refTargets *refTargets
}

type commitLogKey struct {
	refName string
	order   string
}

// isReusableFor reports whether GetCommitsReusing can reuse the commits of the
// log for the log of key, loaded with opts and the given main branches
func (self *CommitLog) isReusableFor(key commitLogKey, opts GetCommitsOptions, mainBranches []string) bool {
	return self.key == key && self.refTargets != nil &&
		// A log that stopped at a limit has too few commits for a load of all
		// of them
		!(opts.Limit == 0 && self.truncated) &&
		// The statuses of the commits were computed from the same kinds of
		// sets
		(self.unmergedHashes == nil) == (len(mainBranches) == 0) &&
		(self.unpushedHashes == nil) == (opts.RefForPushedStatus == nil)
}

// What HEAD and the refs point to. The decorations of a commit (%D) depend on
// nothing else.
type refTargets struct {
	head string
	// The branch that HEAD is on, or "HEAD" if it is detached
	headRef string
	// The commit that each ref points to; for a tag, the commit that it tags
	refs map[string]string
}

func (self *refTargets) equal(other *refTargets) bool {
	return self.head == other.head && self.headRef == other.headRef && maps.Equal(self.refs, other.refs)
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
		NewGitCmd("for-each-ref").Arg("--format=%(refname)%00%(objectname)%00%(*objectname)").ToArgv(),
	).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	refs := map[string]string{}
	for _, line := range utils.SplitLines(refsOutput) {
		fields := strings.Split(line, "\x00")
		if len(fields) != 3 {
			continue
		}
		refs[fields[0]] = fields[1]
		if fields[2] != "" {
			refs[fields[0]] = fields[2]
		}
	}

	return &refTargets{head: headLines[0], headRef: headLines[1], refs: refs}, nil
}

// The number of commits that GetCommitsReusing loads to see whether it can
// reuse the commits it loaded before. It is the number of commits that the
// commits panel loads at first.
const reuseProbeSize = 300

// How far down the commits that it loaded before GetCommitsReusing looks for a
// commit at which it can continue with them
const reuseSearchDepth = 2000

// GetCommitsReusing is GetCommits for the log of HEAD in the commits panel,
// which loads it again whenever something changes. If previous is the result
// of the last call, it reuses the commits of that call where it can:
//
//   - If HEAD still points to the same commit, it reuses all of them.
//   - Otherwise, it loads the first commits, and looks for one that is a cut
//     point in both lists: every parent link from the commits above it leads
//     to it. The commits below such a commit are exactly its ancestors, so
//     the new commits above it followed by the previous commits from it on
//     are the log of HEAD.
//
// It updates the statuses and decorations of the commits it reuses. If it
// can't reuse anything, it loads the commits the same way as GetCommits.
func (self *CommitLoader) GetCommitsReusing(opts GetCommitsOptions, previous *CommitLog) ([]*models.Commit, *CommitLog, error) {
	// For other logs, the commits below a cut point aren't necessarily
	// its ancestors, or not all of them
	if opts.RefName != "HEAD" || opts.All || opts.FilterPath != "" || opts.FilterAuthor != "" ||
		opts.RefToShowDivergenceFrom != "" {
		commits, err := self.GetCommits(opts)
		return commits, nil, err
	}

	refTargetsBefore, err := self.getRefTargets()
	if err != nil {
		// For example, HEAD doesn't point to a commit yet
		commits, err := self.GetCommits(opts)
		return commits, nil, err
	}

	var todoCommits []*models.Commit
	if opts.IncludeRebaseCommits {
		todoCommits, err = self.MergeRebasingCommits(opts.HashPool, nil)
		if err != nil {
			return nil, nil, err
		}
	}

	mainBranches := opts.MainBranches.Get()
	key := commitLogKey{refName: opts.RefName, order: self.UserConfig().Git.Log.Order}
	if previous != nil && !previous.isReusableFor(key, opts, mainBranches) {
		previous = nil
	}

	log := &CommitLog{key: key}
	var reusedFrom int
	var logErr error
	wg := sync.WaitGroup{}
	wg.Go(utils.SafeFunc(func() {
		log.commits, log.truncated, reusedFrom, logErr = self.loadOrReuseLog(opts, previous, refTargetsBefore.head)
	}))
	wg.Go(utils.SafeFunc(func() {
		if len(mainBranches) > 0 {
			log.unmergedHashes = self.getReachableHashes(opts.RefName, mainBranches)
		}
	}))
	if opts.RefForPushedStatus != nil {
		log.unpushedHashes = self.getReachableHashes(opts.RefForPushedStatus.FullRefName(),
			append([]string{opts.RefForPushedStatus.RefName() + "@{u}"}, mainBranches...))
	}
	wg.Wait()
	if logErr != nil {
		return nil, nil, logErr
	}

	setCommitStatuses(log.unpushedHashes, log.unmergedHashes, log.commits[:reusedFrom])
	if reusedFrom < len(log.commits) {
		updated, err := self.updateReusedCommits(opts.HashPool, log.commits[reusedFrom:], previous, log, refTargetsBefore)
		if err != nil {
			commits, err := self.GetCommits(opts)
			return commits, nil, err
		}
		if reusedFrom == 0 {
			log.commits = updated
		} else {
			// The new commits are followed by a copy of the reused ones
			copy(log.commits[reusedFrom:], updated)
		}
	}

	// If a ref changed while we were loading, we don't know which
	// decorations the commits have
	if refTargetsAfter, err := self.getRefTargets(); err == nil && refTargetsAfter.equal(refTargetsBefore) {
		log.refTargets = refTargetsBefore
	}

	if len(todoCommits) == 0 {
		// The same list as before if nothing changed, so that the panel can
		// keep what it computed from it
		return log.commits, log, nil
	}
	return slices.Concat(todoCommits, log.commits), log, nil
}

// loadOrReuseLog returns the log of HEAD, whose tip is the commit head. The
// commits from reusedFrom on are commits of previous.
func (self *CommitLoader) loadOrReuseLog(
	opts GetCommitsOptions,
	previous *CommitLog,
	head string,
) (commits []*models.Commit, truncated bool, reusedFrom int, err error) {
	if previous != nil {
		if len(previous.commits) > 0 && previous.commits[0].Hash() == head {
			return previous.commits, previous.truncated, 0, nil
		}

		probeOpts := opts
		probeOpts.Limit = reuseProbeSize
		if opts.Limit > 0 {
			probeOpts.Limit = min(opts.Limit, reuseProbeSize)
		}
		probe, err := self.loadLog(probeOpts)
		if err != nil {
			return nil, false, 0, err
		}
		if spliced, newCount, ok := spliceLogs(probe, previous.commits); ok {
			return spliced, previous.truncated, newCount, nil
		}
		if opts.Limit > 0 && opts.Limit == probeOpts.Limit {
			return probe, len(probe) == opts.Limit, len(probe), nil
		}
	}

	commits, err = self.loadLog(opts)
	if err != nil {
		return nil, false, 0, err
	}
	return commits, opts.Limit > 0 && len(commits) == opts.Limit, len(commits), nil
}

func (self *CommitLoader) loadLog(opts GetCommitsOptions) ([]*models.Commit, error) {
	return loadCommits(self.getLogCmd(opts), opts.FilterPath, func(line string) (*models.Commit, bool) {
		return self.extractCommitFromLine(opts.HashPool, line, false), false
	})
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

// updateReusedCommits returns the reused commits with the statuses and
// decorations they have now, given the statuses and decorations that log and
// refTargets say they should have now. It never modifies a commit, because
// they are still on display; it replaces those that change with copies.
func (self *CommitLoader) updateReusedCommits(
	hashPool *utils.StringPool,
	reused []*models.Commit,
	previous *CommitLog,
	log *CommitLog,
	refTargets *refTargets,
) ([]*models.Commit, error) {
	statusChanges := symmetricDifference(previous.unmergedHashes, log.unmergedHashes)
	statusChanges.Add(symmetricDifference(previous.unpushedHashes, log.unpushedHashes).ToSlice()...)

	decorations, err := self.getDecorations(hashPool, previous.refTargets.changedCommits(refTargets))
	if err != nil {
		return nil, err
	}

	if statusChanges.Len() == 0 && len(decorations) == 0 {
		return reused, nil
	}

	result := slices.Clone(reused)
	for i, commit := range reused {
		status := commit.Status
		if statusChanges.Includes(commit.Hash()) {
			status = commitStatus(commit.Hash(), log.unpushedHashes, log.unmergedHashes)
		}
		decorated, decorationChanged := decorations[commit.Hash()]
		if status == commit.Status && (!decorationChanged ||
			(decorated.ExtraInfo == commit.ExtraInfo && slices.Equal(decorated.Tags, commit.Tags))) {
			continue
		}

		updated := *commit
		updated.Status = status
		if decorationChanged {
			updated.ExtraInfo = decorated.ExtraInfo
			updated.Tags = decorated.Tags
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
			Arg("--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature").
			ToArgv(),
	).SetStdin(strings.Join(hashes.ToSlice(), "\n")).DontLog()

	err := cmdObj.RunAndProcessLines(func(line string) (bool, error) {
		if line == "" || line[0] != '+' {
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
