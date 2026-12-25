package git_commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/mgutz/str"
	"github.com/samber/lo"
)

type BranchCommands struct {
	*GitCommon
	branchLog      logPicker
	allBranchesLog logPicker
}

// logPicker keeps track of the log that the user has picked from a list of logs
// in the config, by cycling through them
type logPicker struct {
	index int
}

// picked returns the log that the user has picked from logs, and its index
func (self *logPicker) picked(logs []config.BranchLogConfig) (config.BranchLogConfig, int) {
	if self.index >= len(logs) {
		self.index = 0
	}

	return logs[self.index], self.index
}

// cycle picks the next log of logs, or the previous one if delta is -1
func (self *logPicker) cycle(logs []config.BranchLogConfig, delta int) {
	n := len(logs)
	self.index = (self.index + delta + n) % n
}

func NewBranchCommands(gitCommon *GitCommon) *BranchCommands {
	return &BranchCommands{
		GitCommon: gitCommon,
	}
}

// New creates a new branch
func (self *BranchCommands) New(name string, base string) error {
	cmdArgs := NewGitCmd("checkout").
		Arg("-b", name, base).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

func (self *BranchCommands) NewWithoutTracking(name string, base string) error {
	cmdArgs := NewGitCmd("checkout").
		Arg("-b", name, base).
		Arg("--no-track").
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// NewWithoutCheckout creates a new branch without checking it out
func (self *BranchCommands) NewWithoutCheckout(name string, base string) error {
	cmdArgs := NewGitCmd("branch").
		Arg(name, base).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// CreateWithUpstream creates a new branch with a given upstream, but without
// checking it out
func (self *BranchCommands) CreateWithUpstream(name string, upstream string) error {
	cmdArgs := NewGitCmd("branch").
		Arg("--track").
		Arg(name, upstream).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// CurrentBranchInfo get the current branch information.
func (self *BranchCommands) CurrentBranchInfo() (BranchInfo, error) {
	branchName, err := self.cmd.New(
		NewGitCmd("symbolic-ref").
			Arg("--short", "HEAD").
			ToArgv(),
	).DontLog().RunWithOutput()
	if err == nil && branchName != "HEAD\n" {
		trimmedBranchName := strings.TrimSpace(branchName)
		return BranchInfo{
			RefName:      trimmedBranchName,
			DisplayName:  trimmedBranchName,
			DetachedHead: false,
		}, nil
	}
	output, err := self.cmd.New(
		NewGitCmd("branch").
			Arg("--points-at=HEAD", "--format=%(HEAD)%00%(objectname)%00%(refname)%00%(contents:subject)").
			ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil {
		return BranchInfo{}, err
	}
	for _, line := range utils.SplitLines(output) {
		split := strings.Split(strings.TrimRight(line, "\r\n"), "\x00")
		if len(split) == 4 && split[0] == "*" {
			hash := split[1]
			displayName := split[2]
			subject := split[3]
			return BranchInfo{
				RefName:      hash,
				DisplayName:  displayName,
				DetachedHead: true,
				Subject:      subject,
			}, nil
		}
	}
	return BranchInfo{
		RefName:      "HEAD",
		DisplayName:  "HEAD",
		DetachedHead: true,
	}, nil
}

// CurrentBranchName get name of current branch. Returns empty string if HEAD is detached.
func (self *BranchCommands) CurrentBranchName() (string, error) {
	cmdArgs := NewGitCmd("branch").
		Arg("--show-current").
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(output), nil
}

// Gets the full ref name of the previously checked out branch. Can return an empty string (but no
// error) e.g. when the previously checked out thing was a detached head.
func (self *BranchCommands) PreviousRef() (string, error) {
	cmdArgs := NewGitCmd("rev-parse").
		Arg("--symbolic-full-name").
		Arg("@{-1}").
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(output), nil
}

// LocalDelete delete branch locally
func (self *BranchCommands) LocalDelete(branches []string, force bool) error {
	cmdArgs := NewGitCmd("branch").
		ArgIfElse(force, "-D", "-d").
		Arg(branches...).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Checkout checks out a branch (or commit), with --force if you set the force arg to true
type CheckoutOptions struct {
	Force   bool
	EnvVars []string
}

func (self *BranchCommands) Checkout(branch string, options CheckoutOptions) error {
	cmdArgs := NewGitCmd("checkout").
		ArgIf(options.Force, "--force").
		Arg(branch).
		ToArgv()

	return self.cmd.New(cmdArgs).
		// prevents git from prompting us for input which would freeze the program
		// TODO: see if this is actually needed here
		AddEnvVars("GIT_TERMINAL_PROMPT=0").
		AddEnvVars(options.EnvVars...).
		Run()
}

// BranchLog returns the log of git.branchLogs that the user has picked, its
// index, and the number of logs
func (self *BranchCommands) BranchLog() (config.BranchLogConfig, int, int) {
	logs := self.UserConfig().Git.BranchLogs
	log, index := self.branchLog.picked(logs)
	return log, index, len(logs)
}

// CycleBranchLogs picks the next log of git.branchLogs, or the previous one if
// delta is -1
func (self *BranchCommands) CycleBranchLogs(delta int) {
	self.branchLog.cycle(self.UserConfig().Git.BranchLogs, delta)
}

func (self *BranchCommands) BranchLogCmdObj(log config.BranchLogConfig, branchName string) *oscommands.CmdObj {
	templateValues := map[string]string{
		"branchName": self.cmd.Quote(branchName),
	}

	resolvedTemplate := utils.ResolvePlaceholderString(log.CustomLogCommand, templateValues)

	return self.cmd.New(str.ToArgv(resolvedTemplate)).DontLog()
}

func (self *BranchCommands) SetCurrentBranchUpstream(remoteName string, remoteBranchName string) error {
	cmdArgs := NewGitCmd("branch").
		Arg(fmt.Sprintf("--set-upstream-to=%s/%s", remoteName, remoteBranchName)).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

func (self *BranchCommands) SetUpstream(remoteName string, remoteBranchName string, branchName string) error {
	cmdArgs := NewGitCmd("branch").
		Arg(fmt.Sprintf("--set-upstream-to=%s/%s", remoteName, remoteBranchName)).
		Arg(branchName).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

func (self *BranchCommands) UnsetUpstream(branchName string) error {
	cmdArgs := NewGitCmd("branch").Arg("--unset-upstream", branchName).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

func (self *BranchCommands) GetCurrentBranchUpstreamDifferenceCount() (string, string) {
	return self.GetCommitDifferences("HEAD", "HEAD@{u}")
}

func (self *BranchCommands) GetUpstreamDifferenceCount(branchName string) (string, string) {
	return self.GetCommitDifferences(branchName, branchName+"@{u}")
}

// GetCommitDifferences checks how many pushables/pullables there are for the
// current branch
func (self *BranchCommands) GetCommitDifferences(from, to string) (string, string) {
	pushableCount, err := self.countDifferences(to, from)
	if err != nil {
		return "?", "?"
	}
	pullableCount, err := self.countDifferences(from, to)
	if err != nil {
		return "?", "?"
	}
	return strings.TrimSpace(pushableCount), strings.TrimSpace(pullableCount)
}

func (self *BranchCommands) countDifferences(from, to string) (string, error) {
	cmdArgs := NewGitCmd("rev-list").
		Arg(fmt.Sprintf("%s..%s", from, to)).
		Arg("--count").
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog().RunWithOutput()
}

func (self *BranchCommands) Rename(oldName string, newName string) error {
	cmdArgs := NewGitCmd("branch").
		Arg("--move", oldName, newName).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

type MergeVariant int

const (
	MERGE_VARIANT_REGULAR MergeVariant = iota
	MERGE_VARIANT_FAST_FORWARD
	MERGE_VARIANT_NON_FAST_FORWARD
	MERGE_VARIANT_SQUASH
)

func (self *BranchCommands) Merge(branchName string, variant MergeVariant) error {
	extraArgs := func() []string {
		switch variant {
		case MERGE_VARIANT_REGULAR:
			return []string{}
		case MERGE_VARIANT_FAST_FORWARD:
			return []string{"--ff"}
		case MERGE_VARIANT_NON_FAST_FORWARD:
			return []string{"--no-ff"}
		case MERGE_VARIANT_SQUASH:
			return []string{"--squash", "--ff"}
		}

		panic("shouldn't get here")
	}()

	cmdArgs := NewGitCmd("merge").
		Arg("--no-edit").
		Arg(strings.Fields(self.UserConfig().Git.Merging.Args)...).
		Arg(extraArgs...).
		Arg(branchName).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// SquashMerge stages the changes of the given branch, and makes message the
// message for committing them. "git merge --squash" suggests a log of the
// branch's commits in SQUASH_MSG; "git commit" uses this file. The message
// replaces the log, which named the merged commit, so record that commit in a
// file of our own (see squashMergeHeadFile).
func (self *BranchCommands) SquashMerge(branchName string, message string) error {
	mergedHash, hashErr := self.cmd.New(
		NewGitCmd("rev-parse").Arg("--verify", branchName+"^{commit}").ToArgv(),
	).DontLog().RunWithOutput()
	mergeErr := self.Merge(branchName, MERGE_VARIANT_SQUASH)

	// If the merge failed without writing SQUASH_MSG, it didn't start. Writing
	// the file would make it look like a squash merge is in progress.
	gitDir := self.repoPaths.WorktreeGitDirPath()
	squashMsgPath := filepath.Join(gitDir, "SQUASH_MSG")
	if exists, _ := self.os.FileExists(squashMsgPath); exists {
		if err := self.os.CreateFileWithContent(squashMsgPath, message+"\n"); err != nil {
			return err
		}
		if hashErr == nil {
			if err := os.WriteFile(filepath.Join(gitDir, squashMergeHeadFile), []byte(mergedHash), 0o644); err != nil {
				return err
			}
		}
	}

	return mergeErr
}

// Fast-forwards the branch that is checked out in the given worktree to the
// given ref. Fails if that can't be done without a merge commit. Pass empty
// strings for the worktree to use the current one.
func (self *BranchCommands) FastForwardMerge(refName string, worktreeGitDir string, worktreePath string) error {
	cmdArgs := NewGitCmd("merge").
		Arg("--ff-only").
		Arg(refName).
		GitDirIf(worktreeGitDir != "", worktreeGitDir).
		WorktreePathIf(worktreePath != "", worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// MergeBases returns the best common ancestors of the two commits, of which
// there can be several
func (self *BranchCommands) MergeBases(commit1 string, commit2 string) ([]string, error) {
	cmdArgs := NewGitCmd("merge-base").
		Arg("--all", commit1, commit2).
		ToArgv()
	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	return lo.WithoutEmpty(strings.Split(output, "\n")), nil
}

// RefsPointingAt returns the full names of the local branches, remote
// branches and tags that point at the commit with the given hash, in that
// order
func (self *BranchCommands) RefsPointingAt(hash string) ([]string, error) {
	cmdArgs := NewGitCmd("for-each-ref").
		Arg("--points-at="+hash, "--format=%(refname)").
		Arg("refs/heads", "refs/remotes", "refs/tags").
		ToArgv()
	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	return lo.WithoutEmpty(strings.Split(output, "\n")), nil
}

// Returns whether the first ref is an ancestor of the second one, which also
// means that the second one can be fast-forward merged into the first one
func (self *BranchCommands) IsAncestor(ancestorRefName string, refName string) bool {
	cmdArgs := NewGitCmd("merge-base").
		Arg("--is-ancestor").
		Arg(ancestorRefName, refName).
		ToArgv()
	err := self.cmd.New(cmdArgs).DontLog().Run()
	return err == nil
}

// AllBranchesLog returns the log of git.allBranchesLogs that the user has
// picked, its index, and the number of logs
func (self *BranchCommands) AllBranchesLog() (config.BranchLogConfig, int, int) {
	logs := self.UserConfig().Git.AllBranchesLogs
	log, index := self.allBranchesLog.picked(logs)
	return log, index, len(logs)
}

// CycleAllBranchesLogs picks the next log of git.allBranchesLogs, or the
// previous one if delta is -1
func (self *BranchCommands) CycleAllBranchesLogs(delta int) {
	self.allBranchesLog.cycle(self.UserConfig().Git.AllBranchesLogs, delta)
}

func (self *BranchCommands) AllBranchesLogCmdObj(log config.BranchLogConfig) *oscommands.CmdObj {
	return self.cmd.New(str.ToArgv(log.CustomLogCommand)).DontLog()
}

func (self *BranchCommands) IsBranchMerged(branch *models.Branch, mainBranches *MainBranches) (bool, error) {
	branchesToCheckAgainst := []string{"HEAD"}
	if branch.RemoteBranchStoredLocally() {
		upstreamRef := branch.FullUpstreamRefName()
		if upstreamRef == "" {
			upstreamRef = fmt.Sprintf("%s@{upstream}", branch.Name)
		}
		branchesToCheckAgainst = append(branchesToCheckAgainst, upstreamRef)
	}
	branchesToCheckAgainst = append(branchesToCheckAgainst, mainBranches.Get()...)

	cmdArgs := NewGitCmd("rev-list").
		Arg("--max-count=1").
		Arg(branch.Name).
		Arg(lo.Map(branchesToCheckAgainst, func(branch string, _ int) string {
			return fmt.Sprintf("^%s", branch)
		})...).
		Arg("--").
		ToArgv()

	stdout, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return false, err
	}

	return stdout == "", nil
}

// Returns whether the given branch has commits of its own, meaning commits
// that its remote branch never contained. Those are the commits that would be
// lost if we reset the branch to its upstream.
//
// A branch that has diverged from its upstream doesn't necessarily have any
// commits of its own. If somebody else rewrote the remote branch and
// force-pushed it, our branch is still at the commits it had before, and all
// of those were on the remote branch at some point. The reflog of the
// remote-tracking branch records the values it had before it was rewritten, so
// a commit that was ever on the remote branch is contained in one of them.
func (self *BranchCommands) HasLocalOnlyCommits(branch *models.Branch) (bool, error) {
	upstreamValues := append(
		[]string{branch.FullUpstreamRefName()},
		self.previousUpstreamValues(branch.FullUpstreamRefName())...,
	)

	cmdArgs := NewGitCmd("rev-list").
		Arg("--max-count=1").
		// A value that the remote-tracking branch had long ago might not be
		// available any more, e.g. in a partial clone. Skip it rather than
		// failing; it only means we exclude fewer commits.
		Arg("--ignore-missing").
		Arg(branch.FullRefName()).
		Arg(lo.Map(upstreamValues, func(value string, _ int) string {
			return "^" + value
		})...).
		Arg("--").
		ToArgv()

	stdout, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return false, err
	}

	return stdout != "", nil
}

// Returns the values that the given remote-tracking branch had before its
// current one, as far back as its reflog goes. Returns nothing if the reflog
// is unavailable, for example because core.logAllRefUpdates is false; a branch
// that is strictly behind its upstream is recognized without it.
func (self *BranchCommands) previousUpstreamValues(upstreamRef string) []string {
	cmdArgs := NewGitCmd("reflog").
		Arg("show").
		Arg("--format=%H").
		Arg(upstreamRef).
		ToArgv()

	stdout, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return nil
	}

	// Each entry holds the value that the ref was updated to.
	values := utils.SplitLines(stdout)

	// The value it had before the oldest entry is that entry's old value, and
	// the only way to name it is <ref>@{<number of entries>}. It doesn't exist
	// if the oldest entry is the one that created the ref, and asking for it
	// then is an error rather than an empty result.
	cmdArgs = NewGitCmd("rev-parse").
		Arg("-q", "--verify").
		Arg(fmt.Sprintf("%s@{%d}", upstreamRef, len(values))).
		ToArgv()

	if stdout, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs(); err == nil {
		values = append(values, strings.TrimSpace(stdout))
	}

	return values
}

// Moves branches by writing refs directly. The reflog message is what
// `git reflog <branch>` shows for the update; it is the only hint about who
// moved the branch, as no git command shows up in the reflog for this.
func (self *BranchCommands) UpdateBranchRefs(updateCommands string, reflogMessage string) error {
	cmdArgs := NewGitCmd("update-ref").
		Arg("--stdin").
		Arg("-m", reflogMessage).
		ToArgv()

	return self.cmd.New(cmdArgs).SetStdin(updateCommands).Run()
}
