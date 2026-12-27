package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestAwaitedDiffLines(t *testing.T) {
	line := func(lineType types.DiffLineType, newLine int, oldLine int, path string) types.DiffLineInfo {
		return types.DiffLineInfo{Path: "/repo/" + path, Type: lineType, NewLine: newLine, OldLine: oldLine}
	}

	scenarios := []struct {
		name  string
		lines []types.DiffLineInfo
		rows  [][]string
		// The number of rows after which all lines have loaded, or -1 if there have to be
		// more rows than these
		expected int
	}{
		{
			name:     "no lines to wait for",
			rows:     [][]string{{"1;c;1;;file"}},
			expected: 0,
		},
		{
			name: "waits for all lines, whatever their order",
			lines: []types.DiffLineInfo{
				line(types.DiffLineDeleted, 2, 2, "file"),
				line(types.DiffLineDeleted, 2, 3, "file"),
				line(types.DiffLineAdded, 2, 0, "file"),
			},
			rows: [][]string{
				{"1;c;1;;file"},
				{"1;a;2;;file", "1;d;2;2;file"},
				{"1;d;3;3;file"},
				{"1;c;3;;file"},
			},
			expected: 4,
		},
		{
			name:  "finds an added line that is a context line now",
			lines: []types.DiffLineInfo{line(types.DiffLineAdded, 2, 0, "file")},
			rows: [][]string{
				{"1;c;1;;file"},
				{"1;c;2;;file"},
				{"1;c;3;;file"},
			},
			expected: 3,
		},
		{
			name: "waits for all rows of the last line if the renderer wraps it",
			lines: []types.DiffLineInfo{
				line(types.DiffLineDeleted, 1, 1, "file"),
				line(types.DiffLineAdded, 1, 0, "file"),
			},
			rows: [][]string{
				{"1;d;1;1;file", "1;a;1;;file"},
				{"1;d;1;1;file", "1;a;1;;file"},
				{"1;d;1;1;file"},
				{"1;a;2;;file"},
				{"1;c;3;;file"},
			},
			expected: 4,
		},
		{
			name: "stops at a later context line if a line is gone",
			lines: []types.DiffLineInfo{
				line(types.DiffLineDeleted, 2, 2, "file"),
				line(types.DiffLineAdded, 2, 0, "file"),
			},
			rows: [][]string{
				{"1;c;1;;file"},
				{"1;c;2;;file"},
				{"1;c;3;;file"},
				{"1;c;4;;file"},
			},
			expected: 3,
		},
		{
			name: "doesn't stop at a later change or hunk header, which can come before the lines",
			lines: []types.DiffLineInfo{
				line(types.DiffLineContext, 1, 0, "file"),
				line(types.DiffLineDeleted, 2, 4, "file"),
			},
			rows: [][]string{
				{"1;h;3;;file"},
				{"1;c;1;;file"},
				{"1;d;2;2;file", "1;a;2;;file"},
				{"1;d;2;3;file", "1;a;3;;file"},
				{"1;d;2;4;file", "1;a;4;;file"},
				{},
			},
			expected: 6,
		},
		{
			name:  "stops at the next file if a line is gone",
			lines: []types.DiffLineInfo{line(types.DiffLineContext, 9, 0, "b")},
			rows: [][]string{
				{"1;f;;;a"},
				{"1;c;20;;a"},
				{"1;f;;;b"},
				{"1;a;8;;b"},
				{},
				{"1;f;;;c"},
			},
			expected: 6,
		},
		{
			name: "waits for the last file if the lines are from several files",
			lines: []types.DiffLineInfo{
				line(types.DiffLineAdded, 20, 0, "a"),
				line(types.DiffLineFileHeader, 0, 0, "b"),
				line(types.DiffLineContext, 1, 0, "b"),
			},
			rows: [][]string{
				{"1;f;;;a"},
				{"1;c;21;;a"},
				{"1;f;;;b"},
				{"1;c;2;;b"},
			},
			expected: 4,
		},
		{
			name:     "keeps waiting if the lines haven't been reached",
			lines:    []types.DiffLineInfo{line(types.DiffLineAdded, 5, 0, "b")},
			rows:     [][]string{{"1;f;;;a"}, {"1;a;5;;a"}, {"1;f;;;b"}, {"1;c;4;;b"}},
			expected: -1,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			awaited := newAwaitedDiffLines(s.lines, "/repo")

			loadedAfter := -1
			if awaited.allLoaded() {
				loadedAfter = 0
			}
			for i, metadata := range s.rows {
				awaited.rowLoaded(gocui.DiffLineContent{Metadata: metadata})
				if loadedAfter == -1 && awaited.allLoaded() {
					loadedAfter = i + 1
				}
			}

			assert.Equal(t, s.expected, loadedAfter)
		})
	}
}
