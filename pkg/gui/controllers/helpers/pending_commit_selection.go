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
	// Set if the user asked for the selection, as opposed to a refresh
	// restoring the selection that the list had before
	jump *commitJump
}

// set gives the list of context the selection once the commits that it
// selects arrive. jump is nil if the user didn't ask for the selection.
func (self *pendingCommitSelection) set(
	context commitListContext, selection *localCommitSelectionRange, jump *commitJump,
) {
	if self.jump != jump {
		self.drop()
	}
	// Rendering the commits that are there so far would move the selection
	// within them; do it now, so that it doesn't look like the user moved it
	context.ClampSelection()
	*self = pendingCommitSelection{
		selection:   selection,
		selectedIdx: context.GetSelectedLineIdx(),
		jump:        jump,
	}
}

// take returns the selection that set asked for and its jump, unless the user
// moved on since, and forgets them
func (self *pendingCommitSelection) take(context commitListContext) (*localCommitSelectionRange, *commitJump) {
	if self.selection == nil {
		return nil, nil
	}
	if self.userMovedOn(context) {
		self.drop()
		return nil, nil
	}
	pending := *self
	self.clear()
	return pending.selection, pending.jump
}

func (self *pendingCommitSelection) clear() {
	*self = pendingCommitSelection{}
}

// drop forgets the selection, and tells its jump, if it has one, that it won't
// happen
func (self *pendingCommitSelection) drop() {
	jump := self.jump
	self.clear()
	if jump != nil && jump.onDropped != nil {
		jump.onDropped()
	}
}

// userMovedOn returns whether the user did something that the selection
// would undo: moving the selection of context, or leaving the place where they
// asked for a jump
func (self *pendingCommitSelection) userMovedOn(context commitListContext) bool {
	return context.GetSelectedLineIdx() != self.selectedIdx ||
		(self.jump != nil && !self.jump.isWanted())
}

// selectArrived selects the commits that set asked for in the list of
// context, whose commits are commits, if they are there now that newCommits
// arrived. hasMoreToLoad says whether more commits are still to come. It
// returns whether it selected the commits.
func (self *pendingCommitSelection) selectArrived(
	context commitListContext, commits []*models.Commit, newCommits []*models.Commit, hasMoreToLoad bool,
) bool {
	if self.selection == nil {
		return false
	}

	if self.userMovedOn(context) {
		self.drop()
		return false
	}

	if !slices.ContainsFunc(newCommits, func(commit *models.Commit) bool {
		return commit.Hash() == self.selection.selectedHash || commit.Hash() == self.selection.rangeStartHash
	}) {
		self.giveUpUnless(hasMoreToLoad)
		return false
	}

	selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commits, self.selection)
	if !found {
		// The other end of the range is yet to come
		self.giveUpUnless(hasMoreToLoad)
		return false
	}

	pending := *self
	self.clear()
	context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, pending.selection.mode)
	if pending.jump != nil {
		pending.jump.onSelected()
	}
	return true
}

// giveUpUnless gives up a jump if no more commits are to come, and tells it
// that the commit is missing
func (self *pendingCommitSelection) giveUpUnless(hasMoreToLoad bool) {
	if hasMoreToLoad || self.jump == nil {
		return
	}
	jump := self.jump
	self.clear()
	jump.onMissing()
}
