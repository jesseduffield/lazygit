package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// CommitJumpHelper jumps to commits of a list of commits: the commits panel or
// the sub-commits panel. It selects them in the list, and a line of their diff
// in the focused main view on top of the list.
type CommitJumpHelper struct {
	c *HelperCommon

	refreshHelper  *RefreshHelper
	diffLineHelper *DiffLineHelper
}

func NewCommitJumpHelper(
	c *HelperCommon,
	refreshHelper *RefreshHelper,
	diffLineHelper *DiffLineHelper,
) *CommitJumpHelper {
	return &CommitJumpHelper{
		c:              c,
		refreshHelper:  refreshHelper,
		diffLineHelper: diffLineHelper,
	}
}

// commitJump is a selection of commits that the user asked for. It may have
// to wait for the list to load the commits.
type commitJump struct {
	// isWanted reports whether the user still wants the commits to be
	// selected. They may have moved on while the commits were loading.
	isWanted func() bool
	// onSelected runs right after the commits are selected, before their list
	// renders
	onSelected func()
	// onMissing runs if the list has all its commits, and the commits aren't
	// among them
	onMissing func()
}

// JumpTo selects the commit with the given hash in list, which is the commits
// panel or the sub-commits panel, and line in the commit's diff. The diff is in
// the focused main view on top of the list; if the user is elsewhere, the focus
// moves there. If the list doesn't have the commit yet, it does this once the
// commit arrives, unless the user moves on before. If the commit doesn't
// arrive, it calls onMissing. It must be called on the UI thread.
func (self *CommitJumpHelper) JumpTo(list types.Context, hash string, line types.DiffLineInfo, onMissing func()) {
	pane := self.c.Contexts().Normal
	startedIn := self.c.Context().Current()

	self.selectCommitsWhenLoaded(list, hash, hash, &commitJump{
		isWanted: func() bool {
			return self.c.Context().Current() == startedIn
		},
		onSelected: func() {
			self.focusDiffOf(list, pane)
			self.diffLineHelper.RevealDiffLineOnNextRender(pane, line)
		},
		onMissing: onMissing,
	})
}

// selectCommitsWhenLoaded selects the commits from the one with rangeStartHash
// to the one with selectedHash in list, which is the commits panel or the
// sub-commits panel, and renders the list. For a single commit, the two hashes
// are the same. If the list doesn't have the commits yet, it does this once
// they arrive, unless the user moves on before. It must run on the UI thread.
func (self *CommitJumpHelper) selectCommitsWhenLoaded(
	list types.Context, selectedHash string, rangeStartHash string, jump *commitJump,
) {
	commitList := self.refreshHelper.commitListFor(list)
	context := commitList.panel.context()
	selection := &localCommitSelectionRange{
		selectedHash:   selectedHash,
		rangeStartHash: rangeStartHash,
		mode:           lo.Ternary(selectedHash == rangeStartHash, traits.RangeSelectModeNone, traits.RangeSelectModeNonSticky),
	}
	if selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commitList.panel.commits(), selection); found {
		commitList.pendingSelection.clear()
		context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selection.mode)
		jump.onSelected()
		self.c.PostRefreshUpdate(context)
		return
	}

	if log := commitList.panel.log(); !commitList.hasLoadedCommits() || log != nil && log.HasMoreToLoad() {
		commitList.pendingSelection.set(context, selection, jump)
		return
	}

	jump.onMissing()
}

// focusDiffOf moves the focus to pane, showing the diff of list, unless it is
// there already. It must be called on the UI thread.
func (self *CommitJumpHelper) focusDiffOf(list types.Context, pane *context.MainContext) {
	current := self.c.Context().Current()
	if current == pane && self.c.Context().NextInStack(current) == list {
		return
	}

	self.c.Context().Push(list, types.OnFocusOpts{})
	pane.ClearSearchString()
	self.c.Context().Push(pane, types.OnFocusOpts{})
}
