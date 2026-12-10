package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

type fakeCommitListContext struct {
	types.Context
	selectedIdx   int
	rangeStartIdx int
	mode          traits.RangeSelectMode
}

func (self *fakeCommitListContext) GetSelectedLineIdx() int {
	return self.selectedIdx
}

func (self *fakeCommitListContext) ClampSelection() {}

func (self *fakeCommitListContext) SetSelectionRangeAndMode(selectedIdx int, rangeStartIdx int, mode traits.RangeSelectMode) {
	self.selectedIdx = selectedIdx
	self.rangeStartIdx = rangeStartIdx
	self.mode = mode
}

func selectionOf(hash string) *localCommitSelectionRange {
	return &localCommitSelectionRange{selectedHash: hash, rangeStartHash: hash}
}

func TestPendingCommitSelectionWaitsForItsCommits(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("c"))

	commits := makeCommits("a", "b")
	assert.False(t, pending.selectArrived(context, commits, commits[1:]))
	assert.Equal(t, 0, context.selectedIdx)

	commits = makeCommits("a", "b", "c", "d")
	assert.True(t, pending.selectArrived(context, commits, commits[2:]))
	assert.Equal(t, 2, context.selectedIdx)
	assert.Equal(t, 2, context.rangeStartIdx)
	assert.Equal(t, traits.RangeSelectModeNone, context.mode)

	// The selection is done
	assert.Nil(t, pending.selection)
}

func TestPendingCommitSelectionIsDroppedWhenTheUserMovesTheSelection(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("c"))

	context.selectedIdx = 1
	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[2:]))
	assert.Equal(t, 1, context.selectedIdx)
	assert.Nil(t, pending.selection)
}

func TestPendingCommitSelectionIsTaken(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("b"))

	assert.Equal(t, selectionOf("b"), pending.take(context))
	assert.Nil(t, pending.take(context), "taking forgets the selection")

	pending.set(context, selectionOf("c"))
	context.selectedIdx = 1
	assert.Nil(t, pending.take(context), "the user moved the selection")
}
