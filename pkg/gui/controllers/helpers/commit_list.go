package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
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
	// scope returns what a refresh of the commits of the panel refreshes
	scope() types.RefreshableView
}

// commitListPanelContext is the context of a panel that shows a commitList
type commitListPanelContext interface {
	commitListContext
	types.IAppendableSearchableContext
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

func (self commitsPanel) scope() types.RefreshableView {
	return types.COMMITS
}
