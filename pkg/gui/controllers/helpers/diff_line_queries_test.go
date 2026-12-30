package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestChangeBlockStart(t *testing.T) {
	// A diff with three change blocks separated by context:
	//   0 file header   1 hunk header   2 context
	//   3 +   4 +                         (block A)
	//   5 context
	//   6 -                               (block B)
	//   7 context
	//   8 +                               (block C)
	isChange := []bool{false, false, false, true, true, false, true, false, true}

	scenarios := []struct {
		name     string
		from     int
		forward  bool
		expected int
		found    bool
	}{
		{"forward from a header lands on the first block", 0, true, 3, true},
		{"forward from separating context lands on the next block", 5, true, 6, true},
		{"forward from the start of a block skips to the next", 3, true, 6, true},
		{"forward from inside a block skips the rest of it", 4, true, 6, true},
		{"forward from the last block finds nothing", 8, true, 0, false},
		{"backward from a later block lands on the previous one's start", 8, false, 6, true},
		{"backward from a block start lands on the previous block's start", 6, false, 3, true},
		{"backward from inside the first block finds nothing", 4, false, 0, false},
		{"backward from the first block's start finds nothing", 3, false, 0, false},
		{"backward from context lands on the preceding block's start", 7, false, 6, true},
		{"an anchor past the end finds nothing", 9, true, 0, false},
		{"a negative anchor finds nothing", -1, true, 0, false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			got, found := changeBlockStart(isChange, s.from, s.forward)
			assert.Equal(t, s.found, found)
			if s.found {
				assert.Equal(t, s.expected, got)
			}
		})
	}
}

func TestFileStarts(t *testing.T) {
	scenarios := []struct {
		name     string
		paths    []string
		expected []diffFileStart
	}{
		{
			name:     "a parseable diff begins each file at its header",
			paths:    []string{"a", "a", "a", "b", "b"},
			expected: []diffFileStart{{path: "a", row: 0}, {path: "b", row: 3}},
		},
		{
			name:     "a diff whose headers carry no path begins each file at its first content line",
			paths:    []string{"", "", "a", "a", "", "", "b", "b"},
			expected: []diffFileStart{{path: "a", row: 2}, {path: "b", row: 6}},
		},
		{
			name:     "an unlocated row within a file doesn't begin another one",
			paths:    []string{"a", "", "a", "b"},
			expected: []diffFileStart{{path: "a", row: 0}, {path: "b", row: 3}},
		},
		{
			name:     "a diff with no located rows shows no files",
			paths:    []string{"", ""},
			expected: []diffFileStart{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, fileStarts(s.paths))
		})
	}
}

func TestFileStart(t *testing.T) {
	// A parseable two-file diff: every row carries its file's path, headers included,
	// as the buffer parser reports it.
	parseable := []string{"a", "a", "a", "a", "b", "b", "b", "b"}

	// The same diff as a renderer that doesn't say which file its headers belong to
	// emits it: only content lines carry the path, so navigation can land no higher
	// than each file's first content line.
	contentOnly := []string{"", "", "a", "a", "", "", "b", "b"}

	// Three such files, to exercise navigating from one file's untagged header to the
	// next: the row just above b's header is a's content, so the anchor's file has to
	// be found by scanning down (b) rather than up (a) — otherwise next-file would
	// jump back into b and a second press couldn't advance.
	contentOnlyThree := []string{"", "", "a", "a", "", "", "b", "b", "", "", "c", "c"}

	// A renderer that does tag its header rows: the file header and the hunk-header box
	// carry the file's path, but the blank separator rows around them carry nothing.
	// Navigation must land on the header's first row, not the blank line above it.
	//    0 blank   1-2 file hdr   3 blank   4-6 hunk hdr box   7 content
	//    8 blank   9-10 file hdr  11 blank  12-13 hunk hdr box  14 content
	headerTagged := []string{"", "a", "a", "", "a", "a", "a", "a", "", "b", "b", "", "b", "b", "b"}

	scenarios := []struct {
		name     string
		paths    []string
		from     int
		forward  bool
		expected int
		found    bool
	}{
		{"forward lands on the next file's header", parseable, 1, true, 4, true},
		{"forward from the last file finds nothing", parseable, 5, true, 0, false},
		{"backward lands on the previous file's header", parseable, 5, false, 0, true},
		{"backward from the first file finds nothing", parseable, 1, false, 0, false},
		{"forward lands on the next file's first content line", contentOnly, 2, true, 6, true},
		{"backward lands on the previous file's first content line", contentOnly, 7, false, 2, true},
		{"forward from an untagged header advances past it", contentOnly, 0, true, 6, true},
		{"a second forward press advances again", contentOnlyThree, 4, true, 10, true},
		{"forward lands on a tagged file header", headerTagged, 7, true, 9, true},
		{"backward lands on a tagged file header", headerTagged, 14, false, 1, true},
		{"a diff with no located rows finds nothing", []string{"", ""}, 0, true, 0, false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			got, found := fileStart(s.paths, s.from, s.forward)
			assert.Equal(t, s.found, found)
			if s.found {
				assert.Equal(t, s.expected, got)
			}
		})
	}
}

func TestLinesWithOldSide(t *testing.T) {
	header := types.DiffLineInfo{Type: types.DiffLineHunkHeader, NewLine: 1}
	context1 := types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 1}
	deleted2 := types.DiffLineInfo{Type: types.DiffLineDeleted, NewLine: 2, OldLine: 2}
	added2 := types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 2}
	context3 := types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 3}
	deleted4 := types.DiffLineInfo{Type: types.DiffLineDeleted, NewLine: 4, OldLine: 4}
	added4 := types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 4}
	added5 := types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 5}
	context6 := types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 6}
	added7 := types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 7}
	context8 := types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 8}
	identities := [][]types.DiffLineInfo{
		// 0: a hunk header, and a context line
		{header},
		{context1},
		// 2: a modification shown side by side on one row, and a context line
		{deleted2, added2},
		{context3},
		// 4: a change block that replaces a line with two lines, and a context
		// line
		{deleted4},
		{added4},
		{added5},
		{context6},
		// 8: a line that is only added, a context line, and a row without
		// identity
		{added7},
		{context8},
		nil,
	}

	scenarios := []struct {
		name     string
		first    int
		last     int
		expected []types.DiffLineInfo
	}{
		{"a header", 0, 0, []types.DiffLineInfo{}},
		{"all rows", 0, 10, []types.DiffLineInfo{context1, deleted2, added2, context3, deleted4, added4, added5, context6, context8}},
		{"the row of a modification", 2, 2, []types.DiffLineInfo{deleted2, added2}},
		{"an added line whose deleted line is above the range", 6, 6, []types.DiffLineInfo{added5}},
		{"a line that is only added", 8, 8, []types.DiffLineInfo{}},
		{"a range past the end", 9, 20, []types.DiffLineInfo{context8}},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, linesWithOldSide(identities, s.first, s.last))
		})
	}
}
