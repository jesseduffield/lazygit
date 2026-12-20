package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// commitList is a panel that shows a list of commits and loads them in the
// background. It keeps what loading the commits of the panel needs.
type commitList struct {
	c     *HelperCommon
	panel commitListPanel

	// Keeps concurrent loads of the list from clobbering each other out of
	// order. They take their numbers when they capture their inputs, so that a
	// load that read the filter before it changed counts as an earlier one.
	loads loadSequence
	// The load of more commits that goes on in the background, if there is one
	background backgroundCommitLoad
	// The selection that the list is to get once the commits that it selects
	// arrive; only accessed on the UI thread
	pendingSelection pendingCommitSelection
	// The repo generation in which the list got its commits last; only
	// accessed on the UI thread
	loadedInRepoGeneration int
}

func newCommitList(c *HelperCommon, panel commitListPanel) *commitList {
	return &commitList{c: c, panel: panel}
}

// commitListPanel is what differs between the panels that show a commitList.
// Its methods must be called on the UI thread.
type commitListPanel interface {
	context() commitListPanelContext
	// commits returns the commits that the panel shows: those of log, after
	// the rebase todos if the panel shows them
	commits() []*models.Commit
	// log returns the log that the commits of the panel come from, or nil if
	// they can't be reused
	log() *git_commands.CommitLog
	setCommits(commits []*models.Commit, log *git_commands.CommitLog)
	// isOpen returns whether the user is in the panel, so that it is worth
	// loading more commits for it
	isOpen() bool
	// scope returns what a refresh of the commits of the panel refreshes
	scope() types.RefreshableView
}

// commitListPanelContext is the context of a panel that shows a commitList
type commitListPanelContext interface {
	commitListContext
	types.IAppendableSearchableContext
	GetSelectionRangeAndMode() (int, int, traits.RangeSelectMode)
	// JumpHistory returns the history of the jumps to the origins of lines
	// that the panel made
	JumpHistory() *context.JumpHistory
}

// shownLog returns the log whose commits the panel shows, or nil if the panel
// isn't open. It must be called on the UI thread.
func (self *commitList) shownLog() *git_commands.CommitLog {
	if !self.panel.isOpen() {
		return nil
	}
	return self.panel.log()
}

// hasLoadedCommits returns whether the list got its commits in the repo that we
// are in. Right after startup, or after switching repos, the commits panel may
// not have got any commits yet. It must be called on the UI thread.
func (self *commitList) hasLoadedCommits() bool {
	return self.loadedInRepoGeneration == self.c.State().GetRepoGeneration()
}

// hasMoreToLoad returns whether more commits of the list are still to come:
// either it hasn't got any commits in the repo that we are in yet, or they are
// still loading in the background. It must be called on the UI thread.
func (self *commitList) hasMoreToLoad() bool {
	log := self.panel.log()
	return !self.hasLoadedCommits() || log != nil && log.HasMoreToLoad()
}

// reload loads the commits of the list afresh, without reusing those of its
// log. It must be called on the UI thread.
func (self *commitList) reload() {
	self.panel.setCommits(self.panel.commits(), nil)
	self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{self.panel.scope()}})
}

// commitsPanel is the commits panel, which shows the log of HEAD
type commitsPanel struct {
	c *HelperCommon
}

func (self commitsPanel) context() commitListPanelContext {
	return self.c.Contexts().LocalCommits
}

func (self commitsPanel) commits() []*models.Commit {
	return self.c.Model().Commits
}

func (self commitsPanel) log() *git_commands.CommitLog {
	return self.c.Model().CommitLog
}

func (self commitsPanel) setCommits(commits []*models.Commit, log *git_commands.CommitLog) {
	self.c.Model().Commits = commits
	self.c.Model().CommitLog = log
}

func (self commitsPanel) isOpen() bool {
	return true
}

func (self commitsPanel) scope() types.RefreshableView {
	return types.COMMITS
}

// subCommitsPanel is the sub-commits panel, which shows the log of a branch, a
// tag or a commit
type subCommitsPanel struct {
	c *HelperCommon
}

func (self subCommitsPanel) context() commitListPanelContext {
	return self.c.Contexts().SubCommits
}

func (self subCommitsPanel) commits() []*models.Commit {
	return self.c.Model().SubCommits
}

func (self subCommitsPanel) log() *git_commands.CommitLog {
	return self.c.Model().SubCommitLog
}

func (self subCommitsPanel) setCommits(commits []*models.Commit, log *git_commands.CommitLog) {
	self.c.Model().SubCommits = commits
	self.c.Model().SubCommitLog = log
}

// isOpen returns whether the window of the panel shows it, or the files of one
// of its commits
func (self subCommitsPanel) isOpen() bool {
	subCommits := self.c.Contexts().SubCommits
	viewName, _ := self.c.State().GetRepoState().GetWindowViewNameMap().Get(subCommits.GetWindowName())
	switch viewName {
	case subCommits.GetViewName():
		return true
	case self.c.Contexts().CommitFiles.GetViewName():
		parent := self.c.Contexts().CommitFiles.GetParentContext()
		return parent != nil && parent.GetKey() == subCommits.GetKey()
	default:
		return false
	}
}

func (self subCommitsPanel) scope() types.RefreshableView {
	return types.SUB_COMMITS
}
