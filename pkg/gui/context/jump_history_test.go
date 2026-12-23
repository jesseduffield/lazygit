package context

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/mergeconflicts"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func entry(hash string, line int) JumpHistoryEntry {
	return JumpHistoryEntry{
		SelectedHash:   hash,
		RangeStartHash: hash,
		Line:           types.DiffLineInfo{Path: "/repo/file.txt", Type: types.DiffLineDeleted, OldLine: line},
	}
}

func goBack(t *testing.T, history *JumpHistory) JumpHistoryEntry {
	t.Helper()
	result, ok := history.GoBack()
	assert.True(t, ok)
	return result
}

func goForward(t *testing.T, history *JumpHistory) JumpHistoryEntry {
	t.Helper()
	result, ok := history.GoForward()
	assert.True(t, ok)
	return result
}

func TestJumpHistoryGoesBackAndForward(t *testing.T) {
	history := JumpHistory{}
	assert.False(t, history.CanGoBack())
	assert.False(t, history.CanGoForward())

	history.Record(entry("c", 1), entry("b", 2))
	history.Record(entry("b", 3), entry("a", 4))
	assert.True(t, history.CanGoBack())
	assert.False(t, history.CanGoForward())

	// The jump from b replaced the place where the first jump landed, since it
	// started there
	assert.Equal(t, entry("b", 3), goBack(t, &history))
	assert.Equal(t, entry("c", 1), goBack(t, &history))
	assert.False(t, history.CanGoBack())
	_, ok := history.GoBack()
	assert.False(t, ok)

	assert.Equal(t, entry("b", 3), goForward(t, &history))
	assert.Equal(t, entry("a", 4), goForward(t, &history))
	assert.False(t, history.CanGoForward())
	_, ok = history.GoForward()
	assert.False(t, ok)
}

func TestJumpHistoryKeepsWhereAJumpLandedIfTheNextOneStartsElsewhere(t *testing.T) {
	history := JumpHistory{}
	history.Record(entry("c", 1), entry("b", 2))
	history.Record(entry("n", 3), entry("a", 4))

	assert.Equal(t, entry("n", 3), goBack(t, &history))
	assert.Equal(t, entry("b", 2), goBack(t, &history))
	assert.Equal(t, entry("c", 1), goBack(t, &history))
}

func TestJumpHistoryForgetsWhereTheUserWentBackFrom(t *testing.T) {
	history := JumpHistory{}
	history.Record(entry("c", 1), entry("b", 2))
	history.Record(entry("b", 3), entry("a", 4))
	goBack(t, &history)
	goBack(t, &history)

	history.Record(entry("c", 5), entry("x", 6))
	assert.False(t, history.CanGoForward())
	assert.Equal(t, entry("c", 5), goBack(t, &history))
	assert.False(t, history.CanGoBack())
}

func TestJumpHistoryTreatsTheEndsOfARangeAlike(t *testing.T) {
	history := JumpHistory{}
	from := JumpHistoryEntry{SelectedHash: "c", RangeStartHash: "d"}
	history.Record(from, entry("b", 2))
	goBack(t, &history)

	reversed := JumpHistoryEntry{SelectedHash: "d", RangeStartHash: "c"}
	history.Record(reversed, entry("a", 4))
	assert.Equal(t, reversed, goBack(t, &history))
	assert.False(t, history.CanGoBack())
}

func TestJumpHistoryKeepsAPlaceInTheFilesPanelApartFromItsCommit(t *testing.T) {
	history := JumpHistory{}
	inFilesPanel := entry("c", 1)
	inFilesPanel.Diff = JumpDiffOfUnstagedChanges
	history.Record(inFilesPanel, entry("b", 2))
	goBack(t, &history)

	history.Record(entry("c", 3), entry("a", 4))
	assert.Equal(t, entry("c", 3), goBack(t, &history))
	assert.Equal(t, inFilesPanel, goBack(t, &history))
}

func TestJumpHistoryKeepsPlacesInTheMergeConflictsOfDifferentFilesApart(t *testing.T) {
	inMergeConflict := func(path string, conflictIndex int) JumpHistoryEntry {
		return JumpHistoryEntry{
			SelectedHash:   "c",
			RangeStartHash: "c",
			Line:           types.DiffLineInfo{Path: path},
			Diff:           JumpDiffOfMergeConflict,
			Conflict:       mergeconflicts.Place{ConflictIndex: conflictIndex},
		}
	}
	history := JumpHistory{}
	history.Record(inMergeConflict("/repo/a.txt", 0), entry("b", 2))
	goBack(t, &history)

	// Another hunk of the same file replaces the place in that file
	history.Record(inMergeConflict("/repo/a.txt", 1), entry("a", 3))
	assert.Equal(t, inMergeConflict("/repo/a.txt", 1), goBack(t, &history))
	assert.False(t, history.CanGoBack())

	history.Record(inMergeConflict("/repo/b.txt", 0), entry("x", 4))
	assert.Equal(t, inMergeConflict("/repo/b.txt", 0), goBack(t, &history))
	assert.Equal(t, inMergeConflict("/repo/a.txt", 1), goBack(t, &history))
}

func TestJumpHistoryKeepsAPlaceInATodoApartFromTheCommitWithTheSameHash(t *testing.T) {
	history := JumpHistory{}
	inTodo := entry("c", 1)
	inTodo.SelectedIsTODO, inTodo.RangeStartIsTODO = true, true
	history.Record(inTodo, entry("b", 2))
	goBack(t, &history)

	history.Record(entry("c", 3), entry("a", 4))
	assert.Equal(t, entry("c", 3), goBack(t, &history))
	assert.Equal(t, inTodo, goBack(t, &history))
}

func TestJumpHistoryForgetsTheOldestPlaces(t *testing.T) {
	history := JumpHistory{}
	for i := range maxJumpHistoryEntries {
		history.Record(entry(fmt.Sprintf("from%d", i), i), entry(fmt.Sprintf("to%d", i), i))
	}

	steps := 0
	last := JumpHistoryEntry{}
	for history.CanGoBack() {
		last = goBack(t, &history)
		steps++
	}
	assert.Equal(t, maxJumpHistoryEntries-1, steps)
	assert.Equal(t, entry(fmt.Sprintf("from%d", maxJumpHistoryEntries/2), maxJumpHistoryEntries/2), last)
}

func TestJumpHistoryClear(t *testing.T) {
	history := JumpHistory{}
	history.Record(entry("c", 1), entry("b", 2))
	history.Clear()
	assert.False(t, history.CanGoBack())
	assert.False(t, history.CanGoForward())
}
