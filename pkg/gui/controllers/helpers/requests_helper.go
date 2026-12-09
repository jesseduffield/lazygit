package helpers

import (
	"errors"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// RequestsHelper does what the requests that other lazygit processes send ask
// for (see the --listen and --server options). Handling a request takes two
// steps: PrepareForRequestAbout, and then the method of the request. Its
// methods must be called on the UI thread.
type RequestsHelper struct {
	c *HelperCommon

	lineOriginHelper *LineOriginHelper
	reposHelper      *ReposHelper
}

func NewRequestsHelper(c *HelperCommon, lineOriginHelper *LineOriginHelper, reposHelper *ReposHelper) *RequestsHelper {
	return &RequestsHelper{
		c:                c,
		lineOriginHelper: lineOriginHelper,
		reposHelper:      reposHelper,
	}
}

// RepoOfPath is the repo that the path of a request is in, as git finds it
// from the path (see FindRepoOf)
type RepoOfPath struct {
	worktree string
	// The worktrees of the repos that the repo is a submodule of, directly or
	// through other submodules
	superprojects []string
	// Set if git finds no worktree from the path
	err error
}

// FindRepoOf asks git which repo the file at path is in. It runs git, so it
// isn't to be called on the UI thread, where the request is handled later.
func FindRepoOf(cmd *oscommands.CmdObjBuilder, path string) RepoOfPath {
	worktree, superprojects, err := git_commands.WorktreeOfDir(cmd, filepath.Dir(path))
	return RepoOfPath{worktree: worktree, superprojects: superprojects, err: err}
}

// PrepareForRequestAbout checks that lazygit can handle a request about the
// file at path now, and switches to repo, which has the file, unless lazygit
// has it open already. It returns an error that says why it can't, for example
// because a popup is open. Switching to another repo replaces all helpers, this
// one included, so the request has to be handled with the new ones.
func (self *RequestsHelper) PrepareForRequestAbout(repo RepoOfPath, path string) error {
	if len(self.c.Context().CurrentPopup()) > 0 {
		return errors.New(self.c.Tr.CantHandleRequestWhilePopupIsOpen)
	}

	currentWorktree := self.c.Git().RepoPaths.WorktreePath()
	_, pathIsInCurrentWorktree := utils.RelPathInside(currentWorktree, path)
	_, currentWorktreeIsInRepo := utils.RelPathInside(repo.worktree, currentWorktree)
	switch {
	case pathIsInCurrentWorktree && (repo.err != nil || currentWorktreeIsInRepo):
		// The path is in the repo that we are in. If the repo keeps its git dir
		// elsewhere, such as a repo for dotfiles that was opened with --git-dir
		// and --work-tree, git doesn't find it from the path. It finds no repo
		// then, or one that has the worktree of our repo in its own.
		return nil
	case repo.err != nil:
		return errors.New(utils.ResolvePlaceholderString(
			self.c.Tr.FileNotInAnyRepository, map[string]string{"path": path}))
	default:
		return self.reposHelper.SwitchToRepoOfFile(repo.worktree, repo.superprojects)
	}
}

// ShowOriginOfFileLine starts showing where the given line of the file at path
// came from, as --blame does when lazygit starts
func (self *RequestsHelper) ShowOriginOfFileLine(path string, line int) error {
	return self.lineOriginHelper.ShowOriginOfFileLine(path, line)
}
