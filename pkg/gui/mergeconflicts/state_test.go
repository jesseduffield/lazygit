package mergeconflicts

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindConflicts(t *testing.T) {
	type scenario struct {
		name     string
		content  string
		expected []*mergeConflict
	}

	scenarios := []scenario{
		{
			name:     "empty",
			content:  "",
			expected: []*mergeConflict{},
		},
		{
			name: "various conflicts",
			content: `++<<<<<<< HEAD
foo
++=======
bar
++>>>>>>> branch

<<<<<<< HEAD: foo/bar/baz.go
foo
bar
=======
baz
>>>>>>> branch

++<<<<<<< MERGE_HEAD
foo
++=======
bar
++>>>>>>> branch

++<<<<<<< Updated upstream
foo
++=======
bar
++>>>>>>> branch

++<<<<<<< ours
foo
++=======
bar
++>>>>>>> branch

<<<<<<< Updated upstream: foo/bar/baz.go
foo
bar
=======
baz
>>>>>>> branch

<<<<<<< HEAD
foo
||||||| fffffff
bar
=======
baz
>>>>>>> branch
`,
			expected: []*mergeConflict{
				{
					start:    0,
					ancestor: -1,
					target:   2,
					end:      4,
				},
				{
					start:    6,
					ancestor: -1,
					target:   9,
					end:      11,
				},
				{
					start:    13,
					ancestor: -1,
					target:   15,
					end:      17,
				},
				{
					start:    19,
					ancestor: -1,
					target:   21,
					end:      23,
				},
				{
					start:    25,
					ancestor: -1,
					target:   27,
					end:      29,
				},
				{
					start:    31,
					ancestor: -1,
					target:   34,
					end:      36,
				},
				{
					start:    38,
					ancestor: 40,
					target:   42,
					end:      44,
				},
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.EqualValues(t, s.expected, findConflicts(s.content, defaultConflictMarkerSize))
		})
	}
}

const twoConflicts = `one
<<<<<<< HEAD
ours 1
=======
theirs 1a
theirs 1b
>>>>>>> branch
two
<<<<<<< HEAD
ours 2
||||||| base
base 2
=======
>>>>>>> branch
three
`

func TestSelectedLines(t *testing.T) {
	state := NewState()
	assert.Nil(t, state.SelectedLines())

	state.SetContent(twoConflicts, "file.txt", 0)
	assert.Equal(t, []int{3}, state.SelectedLines())
	state.SelectNextConflictHunk()
	assert.Equal(t, []int{5, 6}, state.SelectedLines())

	state.SelectNextConflict()
	state.SelectPrevConflictHunk()
	state.SelectPrevConflictHunk()
	assert.Equal(t, []int{10}, state.SelectedLines())
	state.SelectNextConflictHunk()
	assert.Equal(t, []int{12}, state.SelectedLines())
	state.SelectNextConflictHunk()
	assert.Equal(t, []int{}, state.SelectedLines())
	first, last, ok := state.SelectedConflictLines()
	assert.True(t, ok)
	assert.Equal(t, 9, first)
	assert.Equal(t, 14, last)
}

func TestSelectPlace(t *testing.T) {
	state := NewState()
	state.SetContent(twoConflicts, "file.txt", 0)
	state.SelectNextConflict()
	state.SelectNextConflictHunk()
	state.SelectNextConflictHunk()
	place := state.SelectedPlace()
	assert.Equal(t, Place{
		ConflictText:  "<<<<<<< HEAD\nours 2\n||||||| base\nbase 2\n=======\n>>>>>>> branch",
		ConflictIndex: 1,
		Selection:     BOTTOM,
	}, place)

	// Resolving the first conflict moves the second one up
	state.PushContent("one\nours 1\ntwo\n<<<<<<< HEAD\nours 2\n||||||| base\nbase 2\n=======\n>>>>>>> branch\nthree\n")
	state.SelectPrevConflictHunk()
	assert.True(t, state.SelectPlace(place))
	assert.Equal(t, BOTTOM, state.Selection())
	assert.Equal(t, []int{}, state.SelectedLines())

	state.PushContent("one\nours 1\ntwo\nours 2\nthree\n")
	assert.False(t, state.SelectPlace(place))
}

func TestSelectPlaceOfConflictWithTheSameTextAsAnother(t *testing.T) {
	conflict := "<<<<<<< HEAD\nours\n=======\ntheirs\n>>>>>>> branch\n"
	state := NewState()
	state.SetContent(conflict+"one\n"+conflict+"two\n"+conflict, "file.txt", 0)
	state.SelectNextConflict()
	state.SelectNextConflictHunk()
	place := state.SelectedPlace()

	state.SelectNextConflict()
	state.SelectPrevConflictHunk()
	assert.True(t, state.SelectPlace(place))
	assert.Equal(t, place, state.SelectedPlace())
	assert.Equal(t, []int{10}, state.SelectedLines())
}
