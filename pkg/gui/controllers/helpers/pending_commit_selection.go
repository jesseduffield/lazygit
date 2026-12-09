package helpers

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// commitListContext is the context of a list of commits whose selection can
// wait for the commits that it selects to arrive
type commitListContext interface {
	types.Context
	GetSelectedLineIdx() int
	ClampSelection()
	SetSelectionRangeAndMode(selectedIdx int, rangeStartIdx int, mode traits.RangeSelectMode)
}

// pendingCommitSelection holds a selection that a list of commits is to get
// once the commits that it selects arrive, unless the user moves the selection
// before. It must only be used on the UI thread.
type pendingCommitSelection struct {
	// nil if there is no such selection
	selection *localCommitSelectionRange
	// The line that was selected when the selection was asked for
	selectedIdx int
}

// set gives the list of context the selection once the commits that it
// selects arrive
func (self *pendingCommitSelection) set(context commitListContext, selection *localCommitSelectionRange) {
	// Rendering the commits that are there so far would move the selection
	// within them; do it now, so that it doesn't look like the user moved it
	context.ClampSelection()
	*self = pendingCommitSelection{
		selection:   selection,
		selectedIdx: context.GetSelectedLineIdx(),
	}
}

// take returns the selection that set asked for, unless the user moved the
// selection of context since, and forgets it
func (self *pendingCommitSelection) take(context commitListContext) *localCommitSelectionRange {
	pending := *self
	self.clear()
	if pending.selection == nil || context.GetSelectedLineIdx() != pending.selectedIdx {
		return nil
	}
	return pending.selection
}

func (self *pendingCommitSelection) clear() {
	*self = pendingCommitSelection{}
}

// selectArrived selects the commits that set asked for in the list of
// context, whose commits are commits, if they are there now that newCommits
// arrived. It returns whether it selected them.
func (self *pendingCommitSelection) selectArrived(
	context commitListContext, commits []*models.Commit, newCommits []*models.Commit,
) bool {
	if self.selection == nil {
		return false
	}

	if context.GetSelectedLineIdx() != self.selectedIdx {
		// The user moved the selection
		self.clear()
		return false
	}

	if !slices.ContainsFunc(newCommits, func(commit *models.Commit) bool {
		return commit.Hash() == self.selection.selectedHash || commit.Hash() == self.selection.rangeStartHash
	}) {
		return false
	}

	selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commits, self.selection)
	if !found {
		// The other end of the range is yet to come
		return false
	}

	mode := self.selection.mode
	self.clear()
	context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, mode)
	return true
}
