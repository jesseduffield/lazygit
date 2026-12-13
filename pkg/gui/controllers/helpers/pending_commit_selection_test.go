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

// recordingJump is a commit jump that records which of its functions were
// called
type recordingJump struct {
	wanted   bool
	selected int
	missing  int
	dropped  int
}

func (self *recordingJump) jump() *commitJump {
	return &commitJump{
		isWanted:   func() bool { return self.wanted },
		onSelected: func() { self.selected++ },
		onMissing:  func() { self.missing++ },
		onDropped:  func() { self.dropped++ },
	}
}

func TestPendingCommitSelectionWaitsForItsCommits(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("c"), nil)

	commits := makeCommits("a", "b")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], true))
	assert.Equal(t, 0, context.selectedIdx)

	commits = makeCommits("a", "b", "c", "d")
	assert.True(t, pending.selectArrived(context, commits, commits[2:], true))
	assert.Equal(t, 2, context.selectedIdx)
	assert.Equal(t, 2, context.rangeStartIdx)
	assert.Equal(t, traits.RangeSelectModeNone, context.mode)

	// The selection is done
	assert.Nil(t, pending.selection)
}

func TestPendingCommitSelectionIsDroppedWhenTheUserMovesTheSelection(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("c"), nil)

	context.selectedIdx = 1
	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[2:], false))
	assert.Equal(t, 1, context.selectedIdx)
	assert.Nil(t, pending.selection)
}

func TestPendingCommitSelectionIsTaken(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("b"), nil)

	selection, jump := pending.take(context)
	assert.Equal(t, selectionOf("b"), selection)
	assert.Nil(t, jump)
	selection, _ = pending.take(context)
	assert.Nil(t, selection, "taking forgets the selection")

	pending.set(context, selectionOf("b"), nil)
	context.selectedIdx = 1
	selection, _ = pending.take(context)
	assert.Nil(t, selection, "the user moved the selection")
}

func TestPendingCommitJumpWaitsForItsCommit(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("c"), recorder.jump())

	commits := makeCommits("a", "b")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], true))
	assert.Equal(t, 0, recorder.selected)
	assert.Equal(t, 0, recorder.missing)

	commits = makeCommits("a", "b", "c", "d")
	assert.True(t, pending.selectArrived(context, commits, commits[2:], true))
	assert.Equal(t, 2, context.selectedIdx)
	assert.Equal(t, 1, recorder.selected)
	assert.Equal(t, 0, recorder.missing)

	// The jump is over
	assert.False(t, pending.selectArrived(context, commits, commits[2:], false))
	assert.Equal(t, 1, recorder.selected)
	assert.Equal(t, 0, recorder.missing)
	assert.Equal(t, 0, recorder.dropped)
}

func TestPendingCommitJumpGivesUpWhenAllCommitsArrivedWithoutItsCommit(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	pending.set(context, selectionOf("x"), recorder.jump())

	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], false))
	assert.Equal(t, 0, recorder.selected)
	assert.Equal(t, 1, recorder.missing)
	assert.Equal(t, 0, recorder.dropped)
	assert.Nil(t, pending.selection)
}

func TestPendingCommitJumpIsDroppedWhenTheUserMovesOn(t *testing.T) {
	scenarios := []struct {
		name          string
		moveSelection bool
		wanted        bool
	}{
		{name: "user moved the selection of the list", moveSelection: true, wanted: true},
		{name: "user left the place of the jump", moveSelection: false, wanted: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			context := &fakeCommitListContext{}
			recorder := &recordingJump{wanted: true}
			pending := pendingCommitSelection{}
			pending.set(context, selectionOf("c"), recorder.jump())

			if s.moveSelection {
				context.selectedIdx = 1
			}
			recorder.wanted = s.wanted

			commits := makeCommits("a", "b", "c")
			assert.False(t, pending.selectArrived(context, commits, commits[2:], false))
			assert.Equal(t, 0, recorder.selected)
			assert.Equal(t, 0, recorder.missing)
			assert.Equal(t, 1, recorder.dropped)
			assert.Nil(t, pending.selection)
		})
	}
}

func TestPendingCommitSelectionIsTakenWithItsJump(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	jump := recorder.jump()
	pending.set(context, selectionOf("c"), jump)

	selection, takenJump := pending.take(context)
	assert.Equal(t, selectionOf("c"), selection)
	assert.Same(t, jump, takenJump)
	assert.Equal(t, 0, recorder.dropped)

	pending.set(context, selectionOf("c"), jump)
	recorder.wanted = false
	selection, takenJump = pending.take(context)
	assert.Nil(t, selection)
	assert.Nil(t, takenJump)
	assert.Equal(t, 1, recorder.dropped)
}

func TestPendingCommitJumpIsDroppedWhenTheListGetsAnotherSelection(t *testing.T) {
	context := &fakeCommitListContext{}
	first := &recordingJump{wanted: true}
	second := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}

	pending.set(context, selectionOf("c"), first.jump())
	pending.set(context, selectionOf("d"), second.jump())
	assert.Equal(t, 1, first.dropped)
	assert.Equal(t, 0, second.dropped)
	assert.Equal(t, selectionOf("d"), pending.selection)

	pending.drop()
	assert.Equal(t, 1, second.dropped)
	assert.Nil(t, pending.selection)
}
