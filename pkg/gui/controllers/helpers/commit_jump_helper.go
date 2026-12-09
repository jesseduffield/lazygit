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

// JumpTo selects the commit with the given hash in list, which is the commits
// panel or the sub-commits panel, and line in the commit's diff, which the
// focused main view on top of the list shows. If the list doesn't have the
// commit, it calls onMissing. It must be called on the UI thread.
func (self *CommitJumpHelper) JumpTo(list types.Context, hash string, line types.DiffLineInfo, onMissing func()) {
	commitList := self.refreshHelper.commitListFor(list)
	context := commitList.panel.context()
	selection := &localCommitSelectionRange{selectedHash: hash, rangeStartHash: hash}
	selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commitList.panel.commits(), selection)
	if !found {
		onMissing()
		return
	}

	commitList.pendingSelection.clear()
	context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selection.mode)
	self.diffLineHelper.RevealDiffLineOnNextRender(self.c.Contexts().Normal, line)
	self.c.PostRefreshUpdate(context)
}
