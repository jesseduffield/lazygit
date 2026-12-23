package git_commands

import (
	"fmt"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/samber/lo"
)

type SyncCommands struct {
	*GitCommon
}

func NewSyncCommands(gitCommon *GitCommon) *SyncCommands {
	return &SyncCommands{
		GitCommon: gitCommon,
	}
}

type PushOpts struct {
	Force          bool
	ForceWithLease bool
	SetUpstream    bool
	// The remote to push to. If empty, git picks it from its configuration,
	// and Refspecs must be empty too.
	Remote string
	// What to push, each in the form "refs/heads/<local branch>:<remote ref>".
	// If empty, git decides what to push based on push.default and
	// remote.<name>.push.
	Refspecs []string
}

func (self *SyncCommands) PushCmdObj(task gocui.Task, opts PushOpts) (*oscommands.CmdObj, error) {
	if self.isSvnTarget(opts.Remote) {
		cmdArgs := NewGitCmd("svn").Arg("dcommit").ToArgv()
		return self.cmd.New(cmdArgs).PromptOnCredentialRequest(task), nil
	}

	if len(opts.Refspecs) > 0 && opts.Remote == "" {
		return nil, errors.New(self.Tr.MustSpecifyOriginError)
	}

	cmdArgs := NewGitCmd("push").
		ArgIf(opts.Force, "--force").
		ArgIf(opts.ForceWithLease, "--force-with-lease").
		ArgIf(opts.SetUpstream, "--set-upstream").
		ArgIf(opts.Remote != "", opts.Remote).
		Arg(opts.Refspecs...).
		ToArgv()

	cmdObj := self.cmd.New(cmdArgs).PromptOnCredentialRequest(task)
	return cmdObj, nil
}

func (self *SyncCommands) Push(task gocui.Task, opts PushOpts) error {
	cmdObj, err := self.PushCmdObj(task, opts)
	if err != nil {
		return err
	}

	return cmdObj.Run()
}

func (self *SyncCommands) fetchCommandBuilder(fetchAll bool) *GitCommandBuilder {
	return NewGitCmd("fetch").
		ArgIf(fetchAll, "--all").
		// avoid writing to .git/FETCH_HEAD; this allows running a pull
		// concurrently without getting errors
		Arg("--no-write-fetch-head")
}

// isSvnTarget reports whether a push/pull/fetch aimed at remoteName should be
// served by git-svn. An empty remote means "the repo's default", which is the
// svn-remote; an explicitly named different remote (e.g. a plain git remote in
// the same repo) must use the normal git path.
func (self *SyncCommands) isSvnTarget(remoteName string) bool {
	return self.IsGitSvnRepo && (remoteName == "" || self.Svn.IsSvnRemote(remoteName))
}

func (self *SyncCommands) FetchCmdObj(task gocui.Task) *oscommands.CmdObj {
	if self.IsGitSvnRepo {
		return self.Svn.FetchCmdObj(task)
	}

	cmdArgs := self.fetchCommandBuilder(self.UserConfig().Git.FetchAll).ToArgv()

	cmdObj := self.cmd.New(cmdArgs)
	cmdObj.PromptOnCredentialRequest(task)
	return cmdObj
}

func (self *SyncCommands) Fetch(task gocui.Task) error {
	err := self.FetchCmdObj(task).Run()
	if self.IsGitSvnRepo && err == nil {
		self.Svn.InvalidateStatusCache()
	}
	return err
}

func (self *SyncCommands) FetchBackgroundCmdObj() *oscommands.CmdObj {
	if self.IsGitSvnRepo {
		return self.Svn.FetchBackgroundCmdObj()
	}
	cmdArgs := self.fetchCommandBuilder(self.UserConfig().Git.FetchAll).ToArgv()

	cmdObj := self.cmd.New(cmdArgs)
	cmdObj.DontLog().FailOnCredentialRequest()
	cmdObj.SuppressOutputUnlessError()
	return cmdObj
}

func (self *SyncCommands) FetchBackground() error {
	err := self.FetchBackgroundCmdObj().Run()
	if self.IsGitSvnRepo && err == nil {
		self.Svn.InvalidateStatusCache()
	}
	return err
}

type PullOptions struct {
	RemoteName      string
	BranchName      string
	FastForwardOnly bool
	WorktreeGitDir  string
	WorktreePath    string
}

func (self *SyncCommands) Pull(task gocui.Task, opts PullOptions) error {
	if self.isSvnTarget(opts.RemoteName) {
		cmdArgs := NewGitCmd("svn").Arg("rebase").ToArgv()
		return self.cmd.New(cmdArgs).PromptOnCredentialRequest(task).Run()
	}

	cmdArgs := NewGitCmd("pull").
		Arg("--no-edit").
		ArgIf(opts.FastForwardOnly, "--ff-only").
		ArgIf(opts.RemoteName != "", opts.RemoteName).
		ArgIf(opts.BranchName != "", "refs/heads/"+opts.BranchName).
		GitDirIf(opts.WorktreeGitDir != "", opts.WorktreeGitDir).
		WorktreePathIf(opts.WorktreePath != "", opts.WorktreePath).
		ToArgv()

	// setting GIT_SEQUENCE_EDITOR to ':' as a way of skipping it, in case the user
	// has 'pull.rebase = interactive' configured.
	cmdObj := self.cmd.New(cmdArgs).AddEnvVars("GIT_SEQUENCE_EDITOR=:").PromptOnCredentialRequest(task)

	// With pull.rebase set, a lock error can stop the pull partway through its
	// rebase.
	gitDir := lo.Ternary(opts.WorktreeGitDir != "", opts.WorktreeGitDir, self.repoPaths.WorktreeGitDirPath())
	return resumeRebaseAfterLockError(cmdObj, gitDir, self.config.GetCoreCommentChar(), func() *oscommands.CmdObj {
		continueArgs := NewGitCmd("rebase").
			Arg("--continue").
			GitDirIf(opts.WorktreeGitDir != "", opts.WorktreeGitDir).
			WorktreePathIf(opts.WorktreePath != "", opts.WorktreePath).
			ToArgv()
		return skipEditor(self.cmd.New(continueArgs))
	}).Run()
}

// Fetches the given branches of the given remote, updating their
// remote-tracking branches. Local branches are left alone, including the ones
// that track them.
func (self *SyncCommands) FetchRemoteBranches(
	task gocui.Task,
	remoteName string,
	remoteBranchNames []string,
) error {
	// The explicit destinations and the leading + make sure that the
	// remote-tracking branches are updated even when the remote branches were
	// rewritten, whatever the remote's fetch refspec says
	refspecs := lo.Map(remoteBranchNames, func(remoteBranchName string, _ int) string {
		return fmt.Sprintf("+refs/heads/%s:refs/remotes/%s/%s",
			remoteBranchName, remoteName, remoteBranchName)
	})

	cmdArgs := self.fetchCommandBuilder(false).
		Arg(remoteName).
		Arg(refspecs...).
		ToArgv()

	return self.cmd.New(cmdArgs).PromptOnCredentialRequest(task).Run()
}

func (self *SyncCommands) FetchRemote(task gocui.Task, remoteName string) error {
	if self.isSvnTarget(remoteName) {
		return self.Svn.Fetch(task)
	}
	cmdArgs := self.fetchCommandBuilder(false).
		Arg(remoteName).
		ToArgv()

	return self.cmd.New(cmdArgs).PromptOnCredentialRequest(task).Run()
}
