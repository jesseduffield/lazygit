package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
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
// panel or the sub-commits panel, and line in the commit's diff, which the
// focused main view on top of the list shows. If the list doesn't have the
// commit yet, it does this once the commit arrives, unless the user moves on
// before. If the commit doesn't arrive, it calls onMissing. It must be called
// on the UI thread.
func (self *CommitJumpHelper) JumpTo(list types.Context, hash string, line types.DiffLineInfo, onMissing func()) {
	pane := self.c.Contexts().Normal
	startedIn := self.c.Context().Current()

	self.selectCommitWhenLoaded(list, hash, &commitJump{
		isWanted: func() bool {
			return self.c.Context().Current() == startedIn
		},
		onSelected: func() {
			self.diffLineHelper.RevealDiffLineOnNextRender(pane, line)
		},
		onMissing: onMissing,
	})
}

// selectCommitWhenLoaded selects the commit with the given hash in list, which
// is the commits panel or the sub-commits panel, and renders the list. If the
// list doesn't have the commit yet, it does this once the commit arrives,
// unless the user moves on before. It must run on the UI thread.
func (self *CommitJumpHelper) selectCommitWhenLoaded(list types.Context, hash string, jump *commitJump) {
	commitList := self.refreshHelper.commitListFor(list)
	context := commitList.panel.context()
	selection := &localCommitSelectionRange{selectedHash: hash, rangeStartHash: hash}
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
