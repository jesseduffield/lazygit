package git_commands

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// context:
// here we get the commits from git log but format them to show whether they're
// unpushed/pushed/merged into the base branch or not, or if they're yet to
// be processed as part of a rebase (these won't appear in git log but we
// grab them from the rebase-related files in the .git directory to show them

// CommitLoader returns a list of Commit objects for the current repo
type CommitLoader struct {
	*common.Common
	cmd oscommands.ICmdObjBuilder

	getWorkingTreeState func() models.WorkingTreeState
	readFile            func(filename string) ([]byte, error)
	walkFiles           func(root string, fn filepath.WalkFunc) error
	dotGitDir           string
	*GitCommon

	// The author names and emails of the commits loaded so far, so that each
	// of them is in memory once, not once for every commit
	authorPool utils.StringPool
}

// making our dependencies explicit for the sake of easier testing
func NewCommitLoader(
	cmn *common.Common,
	cmd oscommands.ICmdObjBuilder,
	getWorkingTreeState func() models.WorkingTreeState,
	gitCommon *GitCommon,
) *CommitLoader {
	return &CommitLoader{
		Common:              cmn,
		cmd:                 cmd,
		getWorkingTreeState: getWorkingTreeState,
		readFile:            os.ReadFile,
		walkFiles:           filepath.Walk,
		GitCommon:           gitCommon,
	}
}

// CommitLogOptions say which log LoadCommitLog loads
type CommitLogOptions struct {
	Skip       int // the number of commits to leave out at the start
	FilterPath string
	// If not nil, log only the commits that change this range of lines of
	// the file at FilterPath, as `git log -L` does. The range is a range of
	// lines in the version of the file at RefName. git log -L can't start
	// from more than one commit, so OtherRefs must be empty.
	FilterLines          *models.LineRange
	FilterAuthor         string
	IncludeRebaseCommits bool
	RefName              string     // e.g. "HEAD" or "my_branch"
	RefForPushedStatus   models.Ref // the ref to use for determining pushed/unpushed status
	// The refs whose commits the log shows besides those of RefName
	OtherRefs OtherRefs
	// The full names of the refs that OtherRefs names one by one, as the
	// loader found them (see refTargets.refNames)
	refNames []string
	// If true, follow only the first parent of merge commits, as git log
	// --first-parent does
	FirstParent bool
	// If non-empty, show divergence from this ref (left-right log)
	RefToShowDivergenceFrom string
	MainBranches            *MainBranches
	HashPool                *utils.StringPool
}

func (self *CommitLoader) MergeRebasingCommits(hashPool *utils.StringPool, commits []*models.Commit) ([]*models.Commit, error) {
	// chances are we have as many commits as last time so we'll set the capacity to be the old length
	result := make([]*models.Commit, 0, len(commits))
	for i, commit := range commits {
		if !commit.IsTODO() { // removing the existing rebase commits so we can add the refreshed ones
			result = append(result, commits[i:]...)
			break
		}
	}

	workingTreeState := self.getWorkingTreeState()
	addConflictedRebasingCommit := true
	if workingTreeState.CherryPicking || workingTreeState.Reverting {
		sequencerCommits, err := self.getHydratedSequencerCommits(hashPool, workingTreeState)
		if err != nil {
			return nil, err
		}
		result = append(sequencerCommits, result...)
		addConflictedRebasingCommit = false
	}

	if workingTreeState.ApplyingPatches {
		result = append(self.getPendingPatches(hashPool), result...)
		addConflictedRebasingCommit = false
	}

	if workingTreeState.Rebasing {
		rebasingCommits, err := self.getHydratedRebasingCommits(hashPool, commits, addConflictedRebasingCommit)
		if err != nil {
			return nil, err
		}
		if len(rebasingCommits) > 0 {
			result = append(rebasingCommits, result...)
		}
	}
	return result, nil
}

// extractCommitFromLine takes a line from a git log and extracts the hash, message, date, and tag if present
// then puts them into a commit object
// example input:
// 8ad01fe32fcc20f07bc6693f87aa4977c327f1e1|10 hours ago|Jesse Duffield| (HEAD -> master, tag: v0.15.2)|refresh commits when adding a tag
func (self *CommitLoader) extractCommitFromLine(hashPool *utils.StringPool, line string, showDivergence bool) *models.Commit {
	split := strings.SplitN(line, "\x00", 8)

	// Ensure we have the minimum required fields (at least 7 for basic functionality)
	if len(split) < 7 {
		self.Log.Warnf("Malformed git log line: expected at least 7 fields, got %d. Line: %s", len(split), line)
		return nil
	}

	hash := split[0]
	unixTimestamp := split[1]
	authorName := split[2]
	authorEmail := split[3]
	parentHashes := split[4]
	divergence := models.DivergenceNone
	if showDivergence {
		divergence = lo.Ternary(split[5] == "<", models.DivergenceLeft, models.DivergenceRight)
	}
	decorations := parseDecorations(strings.TrimSpace(split[6]))
	var tags []string
	for _, decoration := range decorations {
		if decoration.Kind == models.DecorationTag {
			tags = append(tags, decoration.Name)
		}
	}

	// message (and the \x00 before it) might not be present if the decorations are extremely long
	message := ""
	if len(split) > 7 {
		message = split[7]
	}

	unitTimestampInt, _ := strconv.Atoi(unixTimestamp)

	parents := []string{}
	if len(parentHashes) > 0 {
		parents = strings.Split(parentHashes, " ")
	}

	// The fields of the commit mustn't be parts of the line; that would keep
	// the whole line in memory for as long as the commit is
	return models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:          hash,
		Name:          strings.Clone(message),
		Tags:          tags,
		Decorations:   decorations,
		UnixTimestamp: int64(unitTimestampInt),
		AuthorName:    *self.authorPool.Add(authorName),
		AuthorEmail:   *self.authorPool.Add(authorEmail),
		Parents:       parents,
		Divergence:    divergence,
	})
}

func (self *CommitLoader) getHydratedRebasingCommits(hashPool *utils.StringPool, existingCommits []*models.Commit, addConflictingCommit bool) ([]*models.Commit, error) {
	return self.getHydratedTodoCommits(hashPool, self.getRebasingCommits(hashPool, addConflictingCommit), existingCommits, false)
}

func (self *CommitLoader) getHydratedSequencerCommits(hashPool *utils.StringPool, workingTreeState models.WorkingTreeState) ([]*models.Commit, error) {
	commits := self.getSequencerCommits(hashPool)
	if len(commits) > 0 {
		// If we have any commits in .git/sequencer/todo, then the last one of
		// those is the one that git stopped at.
		switch getCurrentSequencerTodoState(self.cmd, self.repoPaths.WorktreeGitDirPath()) {
		case sequencerTodoStarted:
			commits[len(commits)-1].Status = models.StatusConflicted
		case sequencerTodoNotStarted:
			// It is still pending like the other ones
		case sequencerTodoCommitted:
			commits = commits[:len(commits)-1]
		}
	} else {
		// For single-commit cherry-picks and reverts, git apparently doesn't
		// use the sequencer; in that case, CHERRY_PICK_HEAD or REVERT_HEAD is
		// our conflicting commit, so synthesize it here.
		conflicedCommit := self.getConflictedSequencerCommit(hashPool, workingTreeState)
		if conflicedCommit != nil {
			commits = append(commits, conflicedCommit)
		}
	}

	return self.getHydratedTodoCommits(hashPool, commits, nil, true)
}

func (self *CommitLoader) getHydratedTodoCommits(
	hashPool *utils.StringPool,
	todoCommits []*models.Commit,
	existingCommits []*models.Commit,
	todoFileHasShortHashes bool,
) ([]*models.Commit, error) {
	if len(todoCommits) == 0 {
		return nil, nil
	}

	// A refresh of only the rebasing todos should reuse the already loaded todos to avoid
	// unnecessary git show calls.
	fullCommits := map[string]*models.Commit{}
	for _, commit := range existingCommits {
		if commit.IsTODO() && commit.Hash() != "" {
			// Make a copy of the commit; that's necessary to avoid mutating the original commit
			// when we later reuse it in the loop at the end of this function.
			fullCommits[commit.Hash()] = lo.ToPtr(*commit)
		}
	}

	commitHashesToFetch := lo.FilterMap(todoCommits, func(commit *models.Commit, _ int) (string, bool) {
		return commit.Hash(), commit.Hash() != "" && fullCommits[commit.Hash()] == nil
	})

	if len(commitHashesToFetch) > 0 {
		// note that we're not filtering these as we do non-rebasing commits just because
		// I suspect that will cause some damage
		cmdObj := self.cmd.New(
			NewGitCmd("show").
				Config("log.showSignature=false").
				Arg("--no-patch", "--oneline", "--abbrev=20", prettyFormat, decorateFull).
				Arg(commitHashesToFetch...).
				ToArgv(),
		).DontLog()

		err := cmdObj.RunAndProcessLines(func(line string) (bool, error) {
			if line == "" || line[0] != commitMarker {
				return false, nil
			}
			commit := self.extractCommitFromLine(hashPool, line[1:], false)
			fullCommits[commit.Hash()] = commit
			return false, nil
		})
		if err != nil {
			return nil, err
		}
	}

	findFullCommit := lo.Ternary(todoFileHasShortHashes,
		func(hash string) *models.Commit {
			for s, c := range fullCommits {
				if strings.HasPrefix(s, hash) {
					return c
				}
			}
			return nil
		},
		func(hash string) *models.Commit {
			return fullCommits[hash]
		})

	hydratedCommits := make([]*models.Commit, 0, len(todoCommits))
	for _, rebasingCommit := range todoCommits {
		if rebasingCommit.Hash() == "" {
			hydratedCommits = append(hydratedCommits, rebasingCommit)
		} else if commit := findFullCommit(rebasingCommit.Hash()); commit != nil {
			commit.Action = rebasingCommit.Action
			commit.SetActionFlag(rebasingCommit.ActionFlag())
			commit.Status = rebasingCommit.Status
			hydratedCommits = append(hydratedCommits, commit)
		}
	}
	return hydratedCommits, nil
}

// getRebasingCommits obtains the commits that we're in the process of rebasing

// git-rebase-todo example:
// pick ac446ae94ee560bdb8d1d057278657b251aaef17 ac446ae
// pick afb893148791a2fbd8091aeb81deba4930c73031 afb8931
func (self *CommitLoader) getRebasingCommits(hashPool *utils.StringPool, addConflictingCommit bool) []*models.Commit {
	bytesContent, err := self.readFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge/git-rebase-todo"))
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred reading git-rebase-todo: %s", err.Error()))
		// we assume an error means the file doesn't exist so we just return
		return nil
	}

	commits := []*models.Commit{}

	todos, err := todo.Parse(bytes.NewBuffer(bytesContent), self.config.GetCoreCommentChar())
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred while parsing git-rebase-todo file: %s", err.Error()))
		return nil
	}

	// See if the current commit couldn't be applied because it conflicted; if
	// so, add a fake entry for it
	if addConflictingCommit {
		if conflictedCommit := self.getConflictedCommit(hashPool, todos); conflictedCommit != nil {
			commits = append(commits, conflictedCommit)
		}
	}

	for _, t := range todos {
		if t.Command == todo.UpdateRef {
			t.Msg = t.Ref
		} else if t.Command == todo.Exec {
			t.Msg = t.ExecCommand
		} else if t.Commit == "" {
			// Command does not have a commit associated, skip
			continue
		}
		commits = utils.Prepend(commits, models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:       t.Commit,
			Name:       t.Msg,
			Status:     models.StatusRebasing,
			Action:     t.Command,
			ActionFlag: t.Flag,
		}))
	}

	return commits
}

func (self *CommitLoader) getConflictedCommit(hashPool *utils.StringPool, todos []todo.Todo) *models.Commit {
	bytesContent, err := self.readFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge/done"))
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred reading rebase-merge/done: %s", err.Error()))
		return nil
	}

	doneTodos, err := todo.Parse(bytes.NewBuffer(bytesContent), self.config.GetCoreCommentChar())
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred while parsing rebase-merge/done file: %s", err.Error()))
		return nil
	}

	amendFileExists, _ := self.os.FileExists(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge/amend"))
	messageFileExists, _ := self.os.FileExists(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge/message"))

	return self.getConflictedCommitImpl(hashPool, todos, doneTodos, amendFileExists, messageFileExists)
}

func (self *CommitLoader) getConflictedCommitImpl(hashPool *utils.StringPool, todos []todo.Todo, doneTodos []todo.Todo, amendFileExists bool, messageFileExists bool) *models.Commit {
	// Should never be possible, but just to be safe:
	if len(doneTodos) == 0 {
		self.Log.Error("no done entries in rebase-merge/done file")
		return nil
	}
	lastTodo := doneTodos[len(doneTodos)-1]
	if lastTodo.Command == todo.Break || lastTodo.Command == todo.Exec || lastTodo.Command == todo.Reword {
		return nil
	}

	if utils.LastDoneTodoWasRescheduled(doneTodos, todos) {
		// Command was rescheduled, no need to display it
		return nil
	}

	if lastTodo.Command == todo.Edit {
		if amendFileExists {
			// Special case for "edit": if the "amend" file exists, the "edit"
			// command was successful, otherwise it wasn't
			return nil
		}

		if !messageFileExists {
			// As an additional check, see if the "message" file exists; if it
			// doesn't, it must be because a multi-commit cherry-pick or revert
			// was performed in the meantime, which deleted both the amend file
			// and the message file.
			return nil
		}
	}

	// I don't think this is ever possible, but again, just to be safe:
	if lastTodo.Commit == "" {
		self.Log.Error("last command in rebase-merge/done file doesn't have a commit")
		return nil
	}

	// Any other todo that has a commit associated with it must have failed with
	// a conflict, otherwise we wouldn't have stopped the rebase:
	return models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:   lastTodo.Commit,
		Action: lastTodo.Command,
		Status: models.StatusConflicted,
	})
}

func (self *CommitLoader) getSequencerCommits(hashPool *utils.StringPool) []*models.Commit {
	bytesContent, err := self.readFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "sequencer/todo"))
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred reading sequencer/todo: %s", err.Error()))
		// we assume an error means the file doesn't exist so we just return
		return nil
	}

	commits := []*models.Commit{}

	todos, err := todo.Parse(bytes.NewBuffer(bytesContent), self.config.GetCoreCommentChar())
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred while parsing sequencer/todo file: %s", err.Error()))
		return nil
	}

	for _, t := range todos {
		if t.Commit == "" {
			// Command does not have a commit associated, skip
			continue
		}
		commits = utils.Prepend(commits, models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:   t.Commit,
			Name:   t.Msg,
			Status: models.StatusCherryPickingOrReverting,
			Action: t.Command,
		}))
	}

	return commits
}

func (self *CommitLoader) getConflictedSequencerCommit(hashPool *utils.StringPool, workingTreeState models.WorkingTreeState) *models.Commit {
	var shaFile string
	var action todo.TodoCommand
	if workingTreeState.CherryPicking {
		shaFile = "CHERRY_PICK_HEAD"
		action = todo.Pick
	} else if workingTreeState.Reverting {
		shaFile = "REVERT_HEAD"
		action = todo.Revert
	} else {
		return nil
	}
	bytesContent, err := self.readFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), shaFile))
	if err != nil {
		self.Log.Error(fmt.Sprintf("error occurred reading %s: %s", shaFile, err.Error()))
		// we assume an error means the file doesn't exist so we just return
		return nil
	}
	lines := strings.Split(string(bytesContent), "\n")
	if len(lines) == 0 {
		return nil
	}
	return models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:   lines[0],
		Status: models.StatusConflicted,
		Action: action,
	})
}

func setCommitStatuses(unpushedCommitHashes *set.Set[string], unmergedCommitHashes *set.Set[string], commits []*models.Commit) {
	for i, commit := range commits {
		if commit.IsTODO() {
			continue
		}

		commits[i].Status = commitStatus(commit.Hash(), unpushedCommitHashes, unmergedCommitHashes)
	}
}

func commitStatus(hash string, unpushedCommitHashes *set.Set[string], unmergedCommitHashes *set.Set[string]) models.CommitStatus {
	if unmergedCommitHashes == nil || unmergedCommitHashes.Includes(hash) {
		if unpushedCommitHashes != nil && unpushedCommitHashes.Includes(hash) {
			return models.StatusUnpushed
		}
		return models.StatusPushed
	}
	return models.StatusMerged
}

// getUnmergedHashes returns the hashes of the commits of the log of opts that
// aren't on any of mainBranches, or nil if there are no main branches. The
// statuses of the commits are computed from it (see commitStatus). Closing
// stop terminates git; stop may be nil.
func (self *CommitLoader) getUnmergedHashes(opts CommitLogOptions, mainBranches []string, stop <-chan struct{}) *set.Set[string] {
	if len(mainBranches) == 0 {
		return nil
	}

	return self.getReachableHashes(stop, append([]string{opts.RefName}, opts.OtherRefs.args()...), opts.refNames, mainBranches)
}

// getUnpushedHashes returns the hashes of the commits of the log of opts that
// aren't on the upstream of opts.RefForPushedStatus or on any of mainBranches,
// or nil if hasUnpushedHashes is false for opts. The statuses of the commits
// are computed from it (see commitStatus). Closing stop terminates git; stop
// may be nil.
//
// A log of several refs has no single upstream. There, a commit is unpushed if
// it is on a local branch that has an upstream, and on none of these
// upstreams. As in the log of a single branch, the commits of a branch without
// an upstream are never unpushed.
func (self *CommitLoader) getUnpushedHashes(opts CommitLogOptions, mainBranches []string, stop <-chan struct{}) *set.Set[string] {
	if !hasUnpushedHashes(opts) {
		return nil
	}

	if !opts.OtherRefs.IsEmpty() {
		branches, upstreams := self.getLocalBranchesWithUpstreams()
		if len(branches) == 0 {
			return set.New[string]()
		}
		return self.getReachableHashes(stop, branches, nil, append(upstreams, mainBranches...))
	}

	return self.getReachableHashes(stop, []string{opts.RefForPushedStatus.FullRefName()}, nil,
		append([]string{opts.RefForPushedStatus.RefName() + "@{u}"}, mainBranches...))
}

// hasUnpushedHashes returns whether the commits of the log of opts can be
// unpushed, rather than only merged or pushed
func hasUnpushedHashes(opts CommitLogOptions) bool {
	return !opts.OtherRefs.IsEmpty() || opts.RefForPushedStatus != nil
}

// getLocalBranchesWithUpstreams returns the full names of the local branches
// whose upstream exists, and the full names of these upstreams
func (self *CommitLoader) getLocalBranchesWithUpstreams() ([]string, []string) {
	output, err := self.cmd.New(
		NewGitCmd("for-each-ref").
			Arg("--format=%(refname)%00%(upstream)", "refs/heads", "refs/remotes").
			ToArgv(),
	).
		DontLog().
		RunWithOutput()
	if err != nil {
		return nil, nil
	}

	lines := utils.SplitLines(output)
	existingRefs := set.NewFromSlice(lo.Map(lines, func(line string, _ int) string {
		refName, _, _ := strings.Cut(line, "\x00")
		return refName
	}))

	var branches, upstreams []string
	for _, line := range lines {
		refName, upstream, _ := strings.Cut(line, "\x00")
		if upstream != "" && existingRefs.Includes(upstream) {
			branches = append(branches, refName)
			upstreams = append(upstreams, upstream)
		}
	}
	return branches, upstreams
}

// getReachableHashes returns the hashes of the commits that are reachable from
// any of refNames and stdinRefNames but not from any of notRefNames. git gets
// stdinRefNames on its standard input (see withRefNamesOnStdin). Closing stop
// terminates git, and the result is then of no use; stop may be nil.
func (self *CommitLoader) getReachableHashes(stop <-chan struct{}, refNames []string, stdinRefNames []string, notRefNames []string) *set.Set[string] {
	hashes := set.New[string]()
	err := withRefNamesOnStdin(self.cmd.New(
		NewGitCmd("rev-list").
			Arg(refNames...).
			ArgIf(len(stdinRefNames) > 0, refNamesOnStdinArgs...).
			Arg(lo.Map(notRefNames, func(name string, _ int) string {
				return "^" + name
			})...).
			ToArgv(),
	), stdinRefNames).
		TerminateWhenClosed(stop).
		DontLog().
		RunAndProcessLines(func(line string) (bool, error) {
			hashes.Add(line)
			return false, nil
		})
	if err != nil {
		return set.New[string]()
	}

	return hashes
}

// getLogCmd gets the git log. extraArgs are more options for it.
func (self *CommitLoader) getLogCmd(opts CommitLogOptions, extraArgs ...string) *oscommands.CmdObj {
	gitLogOrder := self.UserConfig().Git.Log.Order

	refSpec := opts.RefName
	if opts.RefToShowDivergenceFrom != "" {
		refSpec += "..." + opts.RefToShowDivergenceFrom
	}

	filterByPath := opts.FilterPath != "" && opts.FilterLines == nil
	filterByLines := opts.FilterLines != nil
	cmd := NewGitCmd("log")
	lineRangeArg := ""
	if filterByLines {
		// We read the paths in the patch that git log -L outputs
		cmd = cmd.ParseableDiffPrefixes()
		lineRangeArg = fmt.Sprintf("-L%d,%d:%s", opts.FilterLines.Start, opts.FilterLines.End, opts.FilterPath)
	}

	cmdArgs := cmd.
		Arg(refSpec).
		Arg("--"+gitLogOrder).
		Arg(opts.OtherRefs.args()...).
		ArgIf(len(opts.refNames) > 0, refNamesOnStdinArgs...).
		ArgIf(opts.FirstParent, "--first-parent").
		Arg("--oneline").
		ArgIfElse(filterByLines, lineLogPrettyFormat, prettyFormat).
		Arg(decorateFull).
		Arg("--abbrev=40").
		ArgIf(opts.FilterAuthor != "", "--author="+opts.FilterAuthor).
		ArgIf(opts.Skip > 0, fmt.Sprintf("--skip=%d", opts.Skip)).
		ArgIf(filterByPath, "--follow", "--name-status").
		ArgIf(filterByLines, "--no-color", lineRangeArg).
		Arg("--no-show-signature").
		ArgIf(opts.RefToShowDivergenceFrom != "", "--left-right").
		Arg(extraArgs...).
		Arg("--").
		// git log -L doesn't take a pathspec
		ArgIf(filterByPath, opts.FilterPath).
		ToArgv()

	return withRefNamesOnStdin(self.cmd.New(cmdArgs), opts.refNames).DontLog()
}

// The arguments that make git log and git rev-list read more refs to start at
// from their standard input (see withRefNamesOnStdin). git reads them where it
// gets --stdin, so they come after the refs before it on the command line.
// It ignores those that don't exist; one may have been deleted since we listed
// it.
var refNamesOnStdinArgs = []string{"--stdin", "--ignore-missing"}

// withRefNamesOnStdin passes refNames to cmdObj, which runs git log or git
// rev-list with refNamesOnStdinArgs, on its standard input. There may be too
// many of them for the command line on Windows.
func withRefNamesOnStdin(cmdObj *oscommands.CmdObj, refNames []string) *oscommands.CmdObj {
	if len(refNames) == 0 {
		return cmdObj
	}
	return cmdObj.SetStdin(strings.Join(refNames, "\n"))
}

// OtherRefs says which refs a log shows the commits of besides those of its
// RefName. A log whose OtherRefs aren't empty is a log of several refs.
type OtherRefs struct {
	LocalBranches  bool
	RemoteBranches bool
	Tags           bool
	// The full name of a branch whose upstream the log shows, or ""
	UpstreamOf string
	// Whether the log shows the upstreams of all local branches
	UpstreamsOfLocalBranches bool
	// The full names of more refs. The log leaves out those that don't exist.
	Refs []string
}

// AllBranchesAndTags are the other refs of a log of all local and remote
// branches and of all tags. Unlike --all, they leave out the refs that aren't
// branches or tags, such as the stash, notes, and the prefetched remote
// branches of git maintenance.
var AllBranchesAndTags = OtherRefs{LocalBranches: true, RemoteBranches: true, Tags: true}

// IsEmpty returns whether the log shows the commits of its RefName only
func (self OtherRefs) IsEmpty() bool {
	return !self.LocalBranches && !self.RemoteBranches && !self.Tags && !self.namesRefs()
}

// namesRefs returns whether the log shows the commits of refs that it names one
// by one, rather than by their kinds. The loader has to find out their names
// (see refTargets.refNames).
func (self OtherRefs) namesRefs() bool {
	return self.UpstreamOf != "" || self.UpstreamsOfLocalBranches || len(self.Refs) > 0
}

// equal returns whether self and other ask for the same refs
func (self OtherRefs) equal(other OtherRefs) bool {
	return self.LocalBranches == other.LocalBranches &&
		self.RemoteBranches == other.RemoteBranches &&
		self.Tags == other.Tags &&
		self.UpstreamOf == other.UpstreamOf &&
		self.UpstreamsOfLocalBranches == other.UpstreamsOfLocalBranches &&
		slices.Equal(self.Refs, other.Refs)
}

// A kind of refs whose commits a log can show
type refKind struct {
	// The argument that makes git log and git rev-list start at these refs
	arg string
	// The prefix of their full names
	prefix string
}

// kinds returns the kinds of refs whose commits the log shows, in the order in
// which git log gets them
func (self OtherRefs) kinds() []refKind {
	var result []refKind
	if self.LocalBranches {
		result = append(result, refKind{arg: "--branches", prefix: "refs/heads/"})
	}
	if self.RemoteBranches {
		result = append(result, refKind{arg: "--remotes", prefix: "refs/remotes/"})
	}
	if self.Tags {
		result = append(result, refKind{arg: "--tags", prefix: "refs/tags/"})
	}
	return result
}

// args returns the arguments that make git log and git rev-list start at the
// refs
func (self OtherRefs) args() []string {
	return lo.Map(self.kinds(), func(kind refKind, _ int) string { return kind.arg })
}

const (
	prettyFormatFields = `%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s`
	prettyFormat       = `--pretty=format:` + string(commitMarker) + prettyFormatFields
	// git log -L outputs the patch of each commit, and the lines of a patch
	// can start with '+'. So the commit lines start with a NUL character,
	// which no line of a patch starts with. The %x00 is lineLogCommitMarker;
	// it can't be written as a NUL character, because an argument of a
	// command can't contain one.
	lineLogPrettyFormat = `--pretty=format:%x00` + prettyFormatFields

	// Makes the decorations (%D) name the refs in full, whatever git's
	// log.decorate config says, so that parseDecorations can tell local
	// branches from remote ones. Every command that outputs prettyFormat must
	// pass it.
	decorateFull = "--decorate=full"
)
