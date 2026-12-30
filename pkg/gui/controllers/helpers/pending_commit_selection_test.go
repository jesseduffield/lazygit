package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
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

// selectionsOf returns a selection of each of the commits with the given
// hashes
func selectionsOf(hashes ...string) []*localCommitSelectionRange {
	return lo.Map(hashes, func(hash string, _ int) *localCommitSelectionRange {
		return &localCommitSelectionRange{selectedHash: hash, rangeStartHash: hash}
	})
}

// recordingJump is a commit jump that records which of its functions were
// called
type recordingJump struct {
	wanted   bool
	selected int
	// The index of the selection that was made last
	selectedIdx int
	missing     int
	dropped     int
}

func (self *recordingJump) jump() *commitJump {
	return &commitJump{
		isWanted: func() bool { return self.wanted },
		onSelected: func(idx int) {
			self.selected++
			self.selectedIdx = idx
		},
		onMissing: func() { self.missing++ },
		onDropped: func() { self.dropped++ },
	}
}

func TestPendingCommitSelectionWaitsForItsCommits(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("c"), nil)

	commits := makeCommits("a", "b")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], true))
	assert.Equal(t, 0, context.selectedIdx)

	commits = makeCommits("a", "b", "c", "d")
	assert.True(t, pending.selectArrived(context, commits, commits[2:], true))
	assert.Equal(t, 2, context.selectedIdx)
	assert.Equal(t, 2, context.rangeStartIdx)
	assert.Equal(t, traits.RangeSelectModeNone, context.mode)

	// The selection is done
	assert.Nil(t, pending.selections)
}

func TestPendingCommitSelectionIsDroppedWhenTheUserMovesTheSelection(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("c"), nil)

	context.selectedIdx = 1
	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[2:], false))
	assert.Equal(t, 1, context.selectedIdx)
	assert.Nil(t, pending.selections)
}

func TestPendingCommitSelectionIsTaken(t *testing.T) {
	context := &fakeCommitListContext{}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("b"), nil)

	selections, jump := pending.take(context)
	assert.Equal(t, selectionsOf("b"), selections)
	assert.Nil(t, jump)
	selections, _ = pending.take(context)
	assert.Nil(t, selections, "taking forgets the selection")

	pending.set(context, selectionsOf("b"), nil)
	context.selectedIdx = 1
	selections, _ = pending.take(context)
	assert.Nil(t, selections, "the user moved the selection")
}

func TestPendingCommitJumpWaitsForItsCommit(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("c"), recorder.jump())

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
	pending.set(context, selectionsOf("x"), recorder.jump())

	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], false))
	assert.Equal(t, 0, recorder.selected)
	assert.Equal(t, 1, recorder.missing)
	assert.Equal(t, 0, recorder.dropped)
	assert.Nil(t, pending.selections)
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
			pending.set(context, selectionsOf("c"), recorder.jump())

			if s.moveSelection {
				context.selectedIdx = 1
			}
			recorder.wanted = s.wanted

			commits := makeCommits("a", "b", "c")
			assert.False(t, pending.selectArrived(context, commits, commits[2:], false))
			assert.Equal(t, 0, recorder.selected)
			assert.Equal(t, 0, recorder.missing)
			assert.Equal(t, 1, recorder.dropped)
			assert.Nil(t, pending.selections)
		})
	}
}

func TestPendingCommitSelectionIsTakenWithItsJump(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	jump := recorder.jump()
	pending.set(context, selectionsOf("c"), jump)

	selections, takenJump := pending.take(context)
	assert.Equal(t, selectionsOf("c"), selections)
	assert.Same(t, jump, takenJump)
	assert.Equal(t, 0, recorder.dropped)

	pending.set(context, selectionsOf("c"), jump)
	recorder.wanted = false
	selections, takenJump = pending.take(context)
	assert.Nil(t, selections)
	assert.Nil(t, takenJump)
	assert.Equal(t, 1, recorder.dropped)
}

func TestPendingCommitJumpIsDroppedWhenTheListGetsAnotherSelection(t *testing.T) {
	context := &fakeCommitListContext{}
	first := &recordingJump{wanted: true}
	second := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}

	pending.set(context, selectionsOf("c"), first.jump())
	pending.set(context, selectionsOf("d"), second.jump())
	assert.Equal(t, 1, first.dropped)
	assert.Equal(t, 0, second.dropped)
	assert.Equal(t, selectionsOf("d"), pending.selections)

	pending.drop()
	assert.Equal(t, 1, second.dropped)
	assert.Nil(t, pending.selections)
}

func TestPendingCommitJumpSelectsTheFirstOfItsCommitsThatArrives(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("e", "c", "d"), recorder.jump())

	commits := makeCommits("a", "b")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], true))
	assert.Equal(t, 0, recorder.selected)

	// Of the commits that arrive together, the one that comes first in the
	// list is selected
	commits = makeCommits("a", "b", "c", "d", "e")
	assert.True(t, pending.selectArrived(context, commits, commits[2:], true))
	assert.Equal(t, 2, context.selectedIdx)
	assert.Equal(t, 1, recorder.selected)
	assert.Equal(t, 1, recorder.selectedIdx)
	assert.Nil(t, pending.selections)
}

func TestPendingCommitJumpGivesUpWhenAllCommitsArrivedWithoutAnyOfItsCommits(t *testing.T) {
	context := &fakeCommitListContext{}
	recorder := &recordingJump{wanted: true}
	pending := pendingCommitSelection{}
	pending.set(context, selectionsOf("x", "y"), recorder.jump())

	commits := makeCommits("a", "b", "c")
	assert.False(t, pending.selectArrived(context, commits, commits[1:], false))
	assert.Equal(t, 0, recorder.selected)
	assert.Equal(t, 1, recorder.missing)
	assert.Nil(t, pending.selections)
}
