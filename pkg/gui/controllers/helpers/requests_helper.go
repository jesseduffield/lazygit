package helpers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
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
	diffHelper       *DiffHelper
	modeHelper       *ModeHelper
	windowHelper     *WindowHelper
}

func NewRequestsHelper(
	c *HelperCommon,
	lineOriginHelper *LineOriginHelper,
	reposHelper *ReposHelper,
	diffHelper *DiffHelper,
	modeHelper *ModeHelper,
	windowHelper *WindowHelper,
) *RequestsHelper {
	return &RequestsHelper{
		c:                c,
		lineOriginHelper: lineOriginHelper,
		reposHelper:      reposHelper,
		diffHelper:       diffHelper,
		modeHelper:       modeHelper,
		windowHelper:     windowHelper,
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

// FindRepoOf asks git which repo the file or directory at path is in. It runs
// git, so it isn't to be called on the UI thread, where the request is handled
// later.
func FindRepoOf(cmd *oscommands.CmdObjBuilder, path string) RepoOfPath {
	worktree, superprojects, err := git_commands.WorktreeOfDir(cmd, utils.NearestExistingDir(path))
	return RepoOfPath{worktree: worktree, superprojects: superprojects, err: err}
}

// PrepareForRequestAbout checks that lazygit can handle a request about the
// file or directory at path now, and switches to repo, which has the path,
// unless lazygit has it open already. It returns an error that says why it can't, for example
// because a popup is open. Switching to another repo replaces all helpers, this
// one included, so the request has to be handled with the new ones.
func (self *RequestsHelper) PrepareForRequestAbout(repo RepoOfPath, path string) error {
	if len(self.c.Context().CurrentPopup()) > 0 {
		return errors.New(self.c.Tr.CantHandleRequestWhilePopupIsOpen)
	}

	// An operation blocks input until it is done, for example a change of the
	// filter until the commits panel shows the commits with the new filter, so
	// that the next key doesn't race it. Requests change the filter too.
	if self.c.GocuiGui().WithholdingInput() {
		return errors.New(self.c.Tr.CantHandleRequestWhileBusy)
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
// came from, as --blame does when lazygit starts. It turns off what keeps
// lazygit from showing it in the same way: diffing and filtering. It also
// switches to the screen mode that lazygit starts in. If a filter is set, the
// jump starts once the commits panel shows the commits without it.
func (self *RequestsHelper) ShowOriginOfFileLine(path string, line int) error {
	// The diff pane of the commits panel would show a diff against another
	// commit, without the line in it
	if self.c.Modes().Diffing.Active() {
		if err := self.diffHelper.ExitDiffMode(); err != nil {
			return err
		}
	}

	showOrigin := func() error {
		screenMode := types.ParseScreenMode(self.c.UserConfig().Gui.ScreenMode)
		if self.c.State().GetRepoState().GetScreenMode() != screenMode {
			self.windowHelper.SetScreenMode(screenMode)
		}
		return self.lineOriginHelper.ShowOriginOfFileLine(path, line)
	}

	// The commit of the line may not be in the filtered list, and the jump
	// mustn't look for it there. Clearing the filter also sets the screen mode
	// from half to normal, so showOrigin sets the screen mode afterwards.
	if self.c.Modes().Filtering.Active() {
		return self.modeHelper.ClearFilteringThen(showOrigin)
	}
	return showOrigin()
}

// FilterByPath filters the commits by path, as --filter does when lazygit
// starts: it focuses the commits panel and switches to the half screen mode. It
// replaces a filter by an author, and turns off diffing. If lines isn't nil, it
// filters by these lines of the file, as --line-range does.
func (self *RequestsHelper) FilterByPath(path string, lines *models.LineRange) error {
	// The diff pane of the commits panel would show diffs against another
	// commit
	if self.c.Modes().Diffing.Active() {
		if err := self.diffHelper.ExitDiffMode(); err != nil {
			return err
		}
	}

	// This sets the filter right away. If the request switched to another
	// repo, the refresh that loads that repo starts later, in the next layout,
	// and loads the filtered commits too.
	return self.modeHelper.SetFilteringPathThen(path, lines, func() error {
		// Setting the filter switches from the normal screen mode to the half
		// one, but not from the full one
		if self.c.State().GetRepoState().GetScreenMode() != types.SCREEN_HALF {
			self.windowHelper.SetScreenMode(types.SCREEN_HALF)
		}
		return nil
	})
}
