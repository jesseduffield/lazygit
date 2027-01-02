// Copyright 2014 The gocui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gocui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"github.com/samber/lo"
	"github.com/stefanhaller/tcell/v3"
	"github.com/stefanhaller/tcell/v3/color"
	"github.com/stretchr/testify/assert"
)

// WithSimulationScreen swaps the package-level Screen for a tcell
// terminfo-backed mock terminal so tests and benchmarks can call
// view.draw() and inspect rendered cells via Screen.Get(). The previous
// Screen is restored on test cleanup.
func WithSimulationScreen(tb testing.TB, width, height int) {
	tb.Helper()
	saved := Screen
	if err := (&Gui{}).tcellInitSimulation(width, height); err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		Screen.Fini()
		Screen = saved
	})
}

func TestWriteString(t *testing.T) {
	tests := []struct {
		existingLines  []string
		stringsToWrite []string
		expectedLines  [][]string
	}{
		{
			[]string{},
			[]string{""},
			[][]string{{}},
		},
		{
			[]string{},
			[]string{"1\n"},
			[][]string{{"1"}},
		},
		{
			[]string{},
			[]string{"1\n", "2\n"},
			[][]string{{"1"}, {"2"}},
		},
		{
			[]string{"a"},
			[]string{"1\n"},
			[][]string{{"1"}},
		},
		{
			[]string{"a\x00"},
			[]string{"1\n"},
			[][]string{{"1", "\x00"}},
		},
		{
			[]string{"ab"},
			[]string{"1\n"},
			[][]string{{"1", "b"}},
		},
		{
			[]string{"abc"},
			[]string{"1\n"},
			[][]string{{"1", "b", "c"}},
		},
		{
			[]string{},
			[]string{"1\r"},
			[][]string{{"1"}},
		},
		{
			[]string{"a"},
			[]string{"1\r"},
			[][]string{{"1"}},
		},
		{
			[]string{"a\x00"},
			[]string{"1\r"},
			[][]string{{"1", "\x00"}},
		},
		{
			[]string{"ab"},
			[]string{"1\r"},
			[][]string{{"1", "b"}},
		},
		{
			[]string{"abc"},
			[]string{"1\r"},
			[][]string{{"1", "b", "c"}},
		},
	}

	for _, test := range tests {
		v := NewView("name", 0, 0, 10, 10, OutputNormal)
		for _, l := range test.existingLines {
			v.buf.lines = append(v.buf.lines, lineType{cells: stringToCells(l)})
		}
		for _, s := range test.stringsToWrite {
			v.writeString(s)
		}
		resultingLines := lo.Map(v.buf.lines,
			func(l lineType, _ int) []string { return cellsToStrings(l.cells) })
		assert.Equal(t, test.expectedLines, resultingLines)
	}
}

func TestOverwriteLinesAfterContentEndingInANewline(t *testing.T) {
	v := NewView("name", 0, 0, 20, 10, OutputNormal)
	// The trailing newline is held back until more content arrives, so that the
	// view doesn't end in an empty line.
	v.writeString("a\nb\n")

	v.OverwriteLines(0, "x")

	assert.Equal(t, []string{"x", "b"}, v.BufferLines())
}

// A list that renders only the items on screen writes them with
// OverwriteLinesAndClearEverythingElse. The view has a line for every item, and the
// lines of the items that weren't written are empty.
func TestListThatRendersOnlyTheItemsOnScreen(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 4, OutputNormal) // InnerHeight 3
	visibleRows := func() []string {
		v.draw(true)
		return []string{screenRow(1, 1, 3), screenRow(2, 1, 3), screenRow(3, 1, 3)}
	}

	v.SetOrigin(0, 4)
	v.OverwriteLinesAndClearEverythingElse(10, 4, "e\nf\ng")

	assert.Equal(t, 10, v.LinesHeight())
	assert.Equal(t, 10, v.ViewLinesHeight())
	assert.Equal(t, []string{"", "", "", "", "e", "f", "g", "", "", ""}, v.BufferLines())
	assert.Equal(t, []string{"", "", "", "", "e", "f", "g", "", "", ""}, v.ViewBufferLines())
	assert.Equal(t, "\n\n\n\ne\nf\ng\n\n\n", v.Buffer())
	assert.Equal(t, []string{"e  ", "f  ", "g  "}, visibleRows())

	v.SetCursor(0, 1)
	assert.Equal(t, "f", v.SelectedLine())
	bufferLine, ok := v.BufferLineForViewLine(8)
	assert.Equal(t, 8, bufferLine)
	assert.True(t, ok)
	viewLine, ok := v.ViewLineForBufferLine(8)
	assert.Equal(t, 8, viewLine)
	assert.True(t, ok)

	// Scrolled down by one line, the list renders the items that are on screen now
	v.SetOrigin(0, 5)
	v.OverwriteLines(5, "f\ng\nh")
	assert.Equal(t, 10, v.ViewLinesHeight())
	assert.Equal(t, []string{"f  ", "g  ", "h  "}, visibleRows())
	// The view keeps only the lines that the list rendered last
	assert.Equal(t, []string{"", "", "", "", "", "f", "g", "h", "", ""}, v.BufferLines())
	assert.Len(t, v.buf.lines, 3)

	// The list got shorter
	v.SetOrigin(0, 0)
	v.OverwriteLinesAndClearEverythingElse(2, 0, "a\nb")
	assert.Equal(t, []string{"a", "b"}, v.BufferLines())
	assert.Equal(t, 2, v.ViewLinesHeight())
	assert.Equal(t, []string{"a  ", "b  ", "   "}, visibleRows())

	// Content that is set as a whole replaces the list
	v.SetContent("x\ny\nz\nw")
	assert.Equal(t, []string{"x", "y", "z", "w"}, v.BufferLines())
	assert.Equal(t, 4, v.ViewLinesHeight())
}

// A list that renders only the items on screen searches its model. The match in an item
// on screen is where the view shows it, but the match in an item off screen has no
// position in its line.
func TestSearchingAListThatRendersOnlyTheItemsOnScreen(t *testing.T) {
	v := NewView("name", 0, 0, 11, 4, OutputNormal) // InnerHeight 3

	v.SetOrigin(0, 4)
	v.OverwriteLinesAndClearEverythingElse(10, 4, "e\nxfx\ng")
	v.UpdateSearchResults("f", []SearchPosition{{XStart: 0, XEnd: 1, Y: 5}, {XStart: 0, XEnd: 1, Y: 8}})

	assert.Equal(t,
		[]SearchPosition{{XStart: 1, XEnd: 2, Y: 5}, {XStart: -1, XEnd: -1, Y: 8}},
		v.searcher.searchPositions)
}

// diffLineTexts returns the Text of each of the given contents.
func diffLineTexts(contents []DiffLineContent) []string {
	return lo.Map(contents, func(c DiffLineContent, _ int) string { return c.Text })
}

func TestDiffLineContentsTextIsTheTextAsWritten(t *testing.T) {
	tests := []struct {
		name              string
		stringsToWrite    []string
		expectedShown     []string
		expectedAsWritten []string
	}{
		{
			name:              "a line the cells spell as written",
			stringsToWrite:    []string{"abc\n"},
			expectedShown:     []string{"abc"},
			expectedAsWritten: []string{"abc"},
		},
		{
			name:              "a tab is kept rather than the spaces it fills",
			stringsToWrite:    []string{"a\tb\n"},
			expectedShown:     []string{"a   b"},
			expectedAsWritten: []string{"a\tb"},
		},
		{
			name:              "a carriage return is kept rather than the overwrite it causes",
			stringsToWrite:    []string{"abc\rde\n"},
			expectedShown:     []string{"dec"},
			expectedAsWritten: []string{"abc\rde"},
		},
		{
			// git writes a CRLF file's lines as "+foo\r", the color reset, "\n".
			name:              "escape sequences are left out",
			stringsToWrite:    []string{"\x1b[32m+foo\r\x1b[m\n"},
			expectedShown:     []string{"+foo"},
			expectedAsWritten: []string{"+foo\r"},
		},
		{
			// ConPTY writes a run of spaces as a cursor-forward escape.
			name:              "a cursor-forward escape stands for the spaces it skips",
			stringsToWrite:    []string{"\ta\x1b[2Cb\n"},
			expectedShown:     []string{"    a  b"},
			expectedAsWritten: []string{"\ta  b"},
		},
		{
			name:              "a line written in two parts",
			stringsToWrite:    []string{"a\t", "b\n"},
			expectedShown:     []string{"a   b"},
			expectedAsWritten: []string{"a\tb"},
		},
		{
			name:              "only the lines with a tab or a return are kept separately",
			stringsToWrite:    []string{"x\n", "y\tz\n", "w\n"},
			expectedShown:     []string{"x", "y   z", "w"},
			expectedAsWritten: []string{"x", "y\tz", "w"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			v := NewView("name", 0, 0, 20, 10, OutputNormal)
			for _, s := range test.stringsToWrite {
				v.writeString(s)
			}
			assert.Equal(t, test.expectedShown, v.BufferLines())
			assert.Equal(t, test.expectedAsWritten, diffLineTexts(v.DiffLineContents()))
		})
	}
}

func TestDiffLineContentsTextOfAnOverwrittenLine(t *testing.T) {
	v := NewView("name", 0, 0, 20, 10, OutputNormal)
	v.writeString("a\tb\nc\td")

	// Overwriting a line starts it over: what it kept of its earlier text goes,
	// and the line below is left alone.
	v.OverwriteLines(0, "xy")

	assert.Equal(t, []string{"xy", "c   d"}, v.BufferLines())
	assert.Equal(t, []string{"xy", "c\td"}, diffLineTexts(v.DiffLineContents()))
}

func TestUpdatedCursorAndOrigin(t *testing.T) {
	tests := []struct {
		prevOrigin     int
		size           int
		cursor         int
		expectedCursor int
		expectedOrigin int
	}{
		{0, 10, 0, 0, 0},
		{0, 10, 9, 9, 0},
		{0, 10, 10, 9, 1},
		{0, 10, 19, 9, 10},
		{0, 10, 20, 9, 11},
		{20, 10, 19, 0, 19},
		{20, 10, 25, 5, 20},
	}

	for _, test := range tests {
		cursor, origin := updatedCursorAndOrigin(test.prevOrigin, test.size, test.cursor)
		assert.EqualValues(t, test.expectedCursor, cursor, "Cursor is wrong")
		assert.EqualValues(t, test.expectedOrigin, origin, "Origin in wrong")
	}
}

func TestRenderTextAreaClampsScrollOffset(t *testing.T) {
	// View with inner width 10: x0=0, x1=11 → Width=12, InnerWidth=10
	v := NewView("name", 0, 0, 11, 0, OutputNormal)
	v.Editable = true

	// Type 15 characters to overflow the viewport
	for i := 0; i < 15; i++ {
		v.TextArea.TypeCharacter("a")
	}
	// Cursor is at position 15, content width is 15
	cursorX, _ := v.TextArea.GetCursorXY()
	assert.Equal(t, 15, cursorX)

	// Simulate scrolling: set origin so viewport shows positions 6-15
	v.SetOrigin(6, 0)
	v.RenderTextArea()
	originX, _ := v.Origin()
	assert.Equal(t, 6, originX)

	// Now delete 11 characters so content is only 4 chars wide
	for i := 0; i < 11; i++ {
		v.TextArea.BackSpaceChar()
	}
	// Cursor is at position 4, content width is 4
	cursorX, _ = v.TextArea.GetCursorXY()
	assert.Equal(t, 4, cursorX)
	assert.Equal(t, 4, v.TextArea.GetContentWidth())

	// After rendering, origin should be clamped to 0 since content (4) < viewport (10)
	v.RenderTextArea()
	originX, _ = v.Origin()
	assert.Equal(t, 0, originX, "origin should be clamped to 0 when content is narrower than viewport")
}

func TestAutoRenderingHyperlinks(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal)
	v.AutoRenderHyperLinks = true

	v.writeString("htt")
	// No hyperlinks are generated for incomplete URLs
	assert.Equal(t, "", v.buf.lines[0].cells[0].hyperlink())
	// Writing more characters to the same line makes the link complete (even
	// though we didn't see a newline yet)
	v.writeString("ps://example.com")
	assert.Equal(t, "https://example.com", v.buf.lines[0].cells[0].hyperlink())

	v.Clear()
	// Valid but incomplete URL
	v.writeString("https://exa")
	assert.Equal(t, "https://exa", v.buf.lines[0].cells[0].hyperlink())
	// Writing more characters to the same fixes the link
	v.writeString("mple.com")
	assert.Equal(t, "https://example.com", v.buf.lines[0].cells[0].hyperlink())
}

// osc1717 wraps an OSC 1717 payload in the sequence a diff renderer emits it in:
// the ESC ] introducer with the OSC number, and ESC \ as the terminator.
func osc1717(payload string) string {
	return "\x1b]1717;" + payload + "\x1b\\"
}

func TestDiffLineContents(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)

	// A diff renderer prefixes each line it renders with a record naming the
	// file and the line's position in it: version;type;new-line;old-line;file.
	v.writeString(strings.Join([]string{
		osc1717("1;c;1;;foo.txt") + "line1",
		osc1717("1;d;2;2;foo.txt") + "old2",
		osc1717("1;a;2;;foo.txt") + "new2",
		"@@ a hunk header, which carries no record @@",
	}, "\n"))

	assert.Equal(t, []DiffLineContent{
		{Text: "line1", Metadata: []string{"1;c;1;;foo.txt"}},
		{Text: "old2", Metadata: []string{"1;d;2;2;foo.txt"}},
		{Text: "new2", Metadata: []string{"1;a;2;;foo.txt"}},
		// The record of the line before doesn't bleed onto this one.
		{Text: "@@ a hunk header, which carries no record @@"},
	}, v.DiffLineContents())
}

func TestDiffLineContentsWithSideBySideRecords(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)

	// A side-by-side renderer puts two diff lines on one rendered line, and so
	// emits a record before each half.
	v.writeString(strings.Join([]string{
		osc1717("1;c;1;;foo.txt") + "context " + osc1717("1;c;1;;foo.txt") + "context",
		osc1717("1;d;2;2;foo.txt") + "old2    " + osc1717("1;a;2;;foo.txt") + "new2",
	}, "\n"))

	assert.Equal(t, []DiffLineContent{
		// The two halves of a context line are the same diff line, stated twice.
		{Text: "context context", Metadata: []string{"1;c;1;;foo.txt"}},
		{Text: "old2    new2", Metadata: []string{"1;d;2;2;foo.txt", "1;a;2;;foo.txt"}},
	}, v.DiffLineContents())
}

func TestDiffLineContentsOfWrappedLine(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	// A line that gocui wraps is still one buffer line, so its record covers
	// every view line it is displayed on.
	v.writeString(osc1717("1;a;1;;foo.txt") + "a line too long to fit")

	assert.Equal(t, []DiffLineContent{
		{Text: "a line too long to fit", Metadata: []string{"1;a;1;;foo.txt"}},
	}, v.DiffLineContents())
	assert.Equal(t, 3, v.ViewLinesHeight())
	for viewLine := range 3 {
		bufferLine, ok := v.BufferLineForViewLine(viewLine)
		assert.True(t, ok)
		assert.Equal(t, 0, bufferLine)
	}
}

func TestDiffLineContentsWithRecordsCoveringNoCell(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)

	v.writeString(strings.Join([]string{
		// A banner announcing a file and its first hunk at once carries both
		// records back to back.
		osc1717("1;f;;;foo.txt") + osc1717("1;h;5;;foo.txt") + "foo.txt --- Go",
		// So does a modification whose deletion and addition are collapsed into
		// a single rendered line.
		osc1717("1;d;5;5;foo.txt") + osc1717("1;a;5;;foo.txt") + "595 new content",
		// A changed line that is empty is rendered as its record and nothing else.
		osc1717("1;a;6;;foo.txt"),
	}, "\n") + "\n")

	assert.Equal(t, []DiffLineContent{
		{Text: "foo.txt --- Go", Metadata: []string{"1;f;;;foo.txt", "1;h;5;;foo.txt"}},
		{Text: "595 new content", Metadata: []string{"1;d;5;5;foo.txt", "1;a;5;;foo.txt"}},
		{Text: "", Metadata: []string{"1;a;6;;foo.txt"}},
	}, v.DiffLineContents())
}

func TestDiffLineContentsOfARewrittenLine(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)
	v.writeString(strings.Join([]string{
		osc1717("1;c;1;;foo.txt") + "line1",
		osc1717("1;c;2;;foo.txt") + "line2",
		"last line",
	}, "\n"))

	// The records of a line that is written again are the ones it is written with,
	// even when the line's earlier records were taken from it already.
	v.OverwriteLines(0, osc1717("1;a;7;;bar.txt")+"new1")

	assert.Equal(t, []DiffLineContent{
		{Text: "new1", Metadata: []string{"1;a;7;;bar.txt"}},
		{Text: "line2", Metadata: []string{"1;c;2;;foo.txt"}},
		{Text: "last line"},
	}, v.DiffLineContents())
}

func TestDiffLineMetadata(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)
	v.writeString(strings.Join([]string{
		osc1717("1;d;2;2;foo.txt") + "old2    " + osc1717("1;a;2;;foo.txt") + "new2",
		"@@ a hunk header, which carries no record @@",
		osc1717("1;c;3;;foo.txt") + "line3",
	}, "\n"))

	assert.Equal(t, [][]string{
		{"1;d;2;2;foo.txt", "1;a;2;;foo.txt"},
		nil,
		{"1;c;3;;foo.txt"},
	}, v.DiffLineMetadata())
}

func TestDiffLineContentsSwallowsHandshake(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)

	// A diff renderer announces itself with a version-only record before the
	// diff. It must leave no trace: no visible bytes, no line of its own, and
	// above all no record on the line that follows it.
	v.writeString(osc1717("1") + strings.Join([]string{
		"diff --git a/foo.txt b/foo.txt",
		osc1717("1;a;1;;foo.txt") + "added",
	}, "\n"))

	assert.Equal(t, []DiffLineContent{
		{Text: "diff --git a/foo.txt b/foo.txt"},
		{Text: "added", Metadata: []string{"1;a;1;;foo.txt"}},
	}, v.DiffLineContents())
}

// An async re-render builds into an off-screen buffer and swaps it in once it
// has enough to paint, so readers keep seeing the previous render — coherent and
// consistent — until the new content appears in one step. See View.offscreen.
func TestOffscreenRender(t *testing.T) {
	v := NewView("name", 0, 0, 80, 10, OutputNormal)

	v.writeString("a\nb\nc")
	assert.Equal(t, []string{"a", "b", "c"}, v.ViewBufferLines())

	// Render new, longer content off-screen.
	v.BeginOffscreenRender()
	v.writeString("w\nx\ny\nz")

	// The displayed buffer is untouched: readers still see the previous render.
	assert.Equal(t, []string{"a", "b", "c"}, v.ViewBufferLines())

	// Swapping in reveals the new content in one step.
	v.SwapInOffscreenRender()
	assert.Equal(t, []string{"w", "x", "y", "z"}, v.ViewBufferLines())

	// A further write now appends to the displayed buffer directly.
	v.writeString("\nmore")
	assert.Equal(t, []string{"w", "x", "y", "z", "more"}, v.ViewBufferLines())
}

// When a render produces fewer view lines than the previous one,
// refreshViewLinesIfNeeded must truncate viewLines to the new content rather
// than leaving the previous render's entries in the tail: with the off-screen
// render there is no half-loaded buffer whose tail we'd want to keep showing,
// and a leftover tail is just stale lines describing content that is gone.
func TestViewLinesTruncatedByShorterRender(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	// Two lines of 27 characters each wrap into 3 view lines apiece.
	v.writeString(strings.Repeat("a", 27) + "\n" + strings.Repeat("b", 27))
	assert.Equal(t, 6, v.ViewLinesHeight())

	// Re-render with three short, unwrapped lines: only 3 view lines remain.
	v.BeginOffscreenRender()
	v.writeString("aaa\nbbb\nccc")
	v.SwapInOffscreenRender()
	assert.Equal(t, 3, v.ViewLinesHeight())
	assert.Equal(t, []string{"aaa", "bbb", "ccc"}, v.ViewBufferLines())
}

func TestBufferLineForViewLine(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	// Buffer line 0 is short (view line 0); buffer line 1 wraps into three view
	// lines (1, 2, 3); buffer line 2 is short again (view line 4).
	v.writeString("short\n" + strings.Repeat("b", 27) + "\nlast")

	for viewLine, wantBufferLine := range []int{0, 1, 1, 1, 2} {
		bufferLine, ok := v.BufferLineForViewLine(viewLine)
		assert.True(t, ok)
		assert.Equal(t, wantBufferLine, bufferLine)
	}

	_, ok := v.BufferLineForViewLine(5)
	assert.False(t, ok)

	_, ok = v.BufferLineForViewLine(-1)
	assert.False(t, ok)
}

func TestViewLineForBufferLine(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	// A wrapped buffer line maps to the first of the view lines it spans.
	v.writeString("short\n" + strings.Repeat("b", 27) + "\nlast")

	for bufferLine, wantViewLine := range []int{0, 1, 4} {
		viewLine, ok := v.ViewLineForBufferLine(bufferLine)
		assert.True(t, ok)
		assert.Equal(t, wantViewLine, viewLine)
	}

	_, ok := v.ViewLineForBufferLine(3)
	assert.False(t, ok)
}

func TestLastViewLineForBufferLine(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	// A wrapped buffer line maps to the last of the view lines it spans.
	v.writeString("short\n" + strings.Repeat("b", 27) + "\nlast")

	for bufferLine, wantViewLine := range []int{0, 3, 4} {
		viewLine, ok := v.LastViewLineForBufferLine(bufferLine)
		assert.True(t, ok)
		assert.Equal(t, wantViewLine, viewLine)
	}

	_, ok := v.LastViewLineForBufferLine(3)
	assert.False(t, ok)
}

func TestSelectedBufferLineRange(t *testing.T) {
	v := NewView("name", 0, 0, 10, 10, OutputNormal) // InnerWidth is 9
	v.Wrap = true

	_, _, ok := v.SelectedBufferLineRange()
	assert.False(t, ok)

	// Buffer line 1 wraps into view lines 1, 2 and 3.
	v.writeString("short\n" + strings.Repeat("b", 27) + "\nlast")

	// A range from the middle of the wrapped line to the line below it covers both
	// lines.
	v.FocusPoint(0, 2, false)
	v.SetRangeSelectStart(4)
	first, last, ok := v.SelectedBufferLineRange()
	assert.True(t, ok)
	assert.Equal(t, 1, first)
	assert.Equal(t, 2, last)
}

// While an async re-render loads, it swaps in only a partially-filled buffer at
// its first paint and keeps appending lines afterwards. The scrollbar must keep
// using the pre-load height until the load ends, so the thumb doesn't shrink and
// snap back as the rest streams in. See View.scrollbarHeightFloor.
func TestScrollbarHeightHeldWhileLoading(t *testing.T) {
	v := NewView("name", 0, 0, 80, 12, OutputNormal)

	// Initial render: 100 lines, scrolled well down.
	v.writeString(strings.Repeat("x\n", 100))
	v.SetOrigin(0, 80)
	assert.Equal(t, 100, v.scrollbarContentHeight())

	// A re-render begins while the previous render is still shown: hold the
	// scrollbar height at the current value.
	v.FreezeScrollbarHeight()

	// The off-screen render swaps in only a screenful at its first paint.
	v.BeginOffscreenRender()
	v.writeString(strings.Repeat("y\n", 30))
	v.SwapInOffscreenRender()

	// The displayed buffer is now short, but the scrollbar height stays held, so
	// the thumb keeps its position instead of jumping.
	assert.Equal(t, 30, v.ViewLinesHeight())
	assert.Equal(t, 100, v.scrollbarContentHeight())

	// The rest of the content streams in.
	v.writeString(strings.Repeat("y\n", 70))
	assert.Equal(t, 100, v.scrollbarContentHeight())

	// Once the load ends, the scrollbar tracks the real content directly again.
	v.UnfreezeScrollbarHeight()
	assert.Equal(t, 100, v.scrollbarContentHeight())
}

// If a synchronous render (e.g. a string render) supersedes a still-loading diff
// before it reaches its end, the held scrollbar height must be released, so the
// scrollbar reflects the new content rather than the abandoned load's height.
func TestScrollbarHeightReleasedWhenContentReplaced(t *testing.T) {
	v := NewView("name", 0, 0, 80, 12, OutputNormal)

	v.writeString(strings.Repeat("x\n", 100))
	v.FreezeScrollbarHeight()
	assert.Equal(t, 100, v.scrollbarContentHeight())

	// A synchronous render replaces the content before the (notional) load ends.
	v.SetContent("just a few\nshort lines\nhere")
	assert.Equal(t, 3, v.scrollbarContentHeight())
}

func TestContainsColoredText(t *testing.T) {
	hexColor := func(text string, hexStr string) []cell {
		cells := make([]cell, len(text))
		hex := GetColor(hexStr)
		for i, chr := range text {
			cells[i] = cell{fgColor: hex, chr: string(chr)}
		}
		return cells
	}
	red := "#ff0000"
	green := "#00ff00"
	redStr := func(text string) []cell { return hexColor(text, red) }
	greenStr := func(text string) []cell { return hexColor(text, green) }

	concat := func(lines ...[]cell) []cell {
		var cells []cell
		for _, line := range lines {
			cells = append(cells, line...)
		}
		return cells
	}

	tests := []struct {
		lines      [][]cell
		fgColorStr string
		text       string
		expected   bool
	}{
		{
			lines:      [][]cell{concat(redStr("a"))},
			fgColorStr: red,
			text:       "a",
			expected:   true,
		},
		{
			lines:      [][]cell{concat(redStr("a"))},
			fgColorStr: red,
			text:       "b",
			expected:   false,
		},
		{
			lines:      [][]cell{concat(redStr("a"))},
			fgColorStr: green,
			text:       "b",
			expected:   false,
		},
		{
			lines:      [][]cell{concat(redStr("hel"), greenStr("lo"), redStr(" World!"))},
			fgColorStr: red,
			text:       "hello",
			expected:   false,
		},
		{
			lines:      [][]cell{concat(redStr("hel"), greenStr("lo"), redStr(" World!"))},
			fgColorStr: green,
			text:       "lo",
			expected:   true,
		},
		{
			lines: [][]cell{
				redStr("hel"),
				redStr("lo"),
			},
			fgColorStr: red,
			text:       "hello",
			expected:   false,
		},
	}

	for i, test := range tests {
		lines := make([]lineType, len(test.lines))
		for j, cells := range test.lines {
			lines[j] = lineType{cells: cells}
		}
		v := &View{buf: &viewBuffer{lines: lines}}
		assert.Equal(t, test.expected, v.ContainsColoredText(test.fgColorStr, test.text), "Test %d failed", i)
	}
}

func TestWriteCursorPositionEscape(t *testing.T) {
	// ConPTY presents its child's output as a screen buffer and uses cursor
	// positioning escapes (CUP, `\x1b[<row>;<col>H`) to skip over blank rows
	// rather than emitting empty LFs for them. The escape interpreter must
	// synthesize the row advances those CUPs imply; otherwise non-blank rows
	// that the child separated with blank lines end up adjacent in the view.
	v := NewView("name", 0, 0, 20, 10, OutputNormal)
	// "a", then "skip to row 3" (i.e. one blank row), then "b".
	v.writeString("a\r\n\x1b[3;1Hb\r\n")

	got := make([][]string, 0, len(v.buf.lines))
	for _, l := range v.buf.lines {
		got = append(got, cellsToStrings(l.cells))
	}

	assert.Equal(t, [][]string{{"a"}, {}, {"b"}}, got)
}

func TestWriteCursorPositionEscapeAcrossWrites(t *testing.T) {
	// Mirrors the production flow: bufio.Scanner splits the pty output on
	// LF and feeds the view one Write per line (each with a trailing \n
	// appended). The parser's screen-row counter must keep ticking across
	// writes; otherwise CUPs are evaluated against a stale row and
	// overshoot, producing too many blank lines instead of the right
	// number.
	v := NewView("name", 0, 0, 30, 30, OutputNormal)
	v.writeString("a\n")
	v.writeString("b\n")
	// ConPTY is on row 3 here; CUP to row 5 should skip exactly one row.
	v.writeString("c\x1b[5;1Hd\n")

	got := make([][]string, 0, len(v.buf.lines))
	for _, l := range v.buf.lines {
		got = append(got, cellsToStrings(l.cells))
	}
	assert.Equal(t, [][]string{
		{"a"},
		{"b"},
		{"c"},
		{},
		{"d"},
	}, got)
}

func TestWriteCursorPositionEscapeInOffscreenRender(t *testing.T) {
	// Soft-wrap counting has to work in an off-screen render too: the content
	// width the parser counts wraps against is set by SetContentWidth before the
	// render starts, so the off-screen buffer's parser has to pick it up. If it
	// doesn't, no wraps are counted and the CUP below is evaluated against a
	// stale row, overshooting into an extra blank line.
	v := NewView("name", 0, 0, 30, 30, OutputNormal)
	v.SetContentWidth(5)

	v.BeginOffscreenRender()
	// Seven characters soft-wrap once on a 5-column screen, putting ConPTY on
	// row 2; CUP to row 3 should then skip no rows at all.
	v.writeString("aaaaaaa\x1b[3;1Hb\n")
	v.SwapInOffscreenRender()

	got := make([][]string, 0, len(v.buf.lines))
	for _, l := range v.buf.lines {
		got = append(got, cellsToStrings(l.cells))
	}
	assert.Equal(t, [][]string{
		{"a", "a", "a", "a", "a", "a", "a"},
		{"b"},
	}, got)
}

func TestWriteCursorForwardEscape(t *testing.T) {
	// ConPTY compresses runs of default-colored spaces into ECH (\x1b[NX,
	// "clear N cells, cursor stationary") + CUF (\x1b[NC, "cursor forward
	// N") rather than emitting them literally. The interpreter has to
	// materialize CUF as N visible spaces; otherwise the gap collapses
	// and content that followed the indentation slides left.
	v := NewView("name", 0, 0, 20, 10, OutputNormal)
	// "a" + ECH 5 + CUF 5 + "b" — visually "a     b".
	v.writeString("a\x1b[5X\x1b[5Cb\n")

	got := make([][]string, 0, len(v.buf.lines))
	for _, l := range v.buf.lines {
		got = append(got, cellsToStrings(l.cells))
	}

	assert.Equal(t, [][]string{{"a", " ", " ", " ", " ", " ", "b"}}, got)
}

func TestWriteCursorPositionEscapeWithSoftWraps(t *testing.T) {
	// If a logical line is longer than ConPTY's terminal width, ConPTY
	// soft-wraps it onto multiple physical rows in its screen, and any
	// subsequent CUP is addressed against the post-wrap row count. To
	// keep our screen-row counter accurate we have to count those wraps
	// as we write the cells. InnerWidth here is 5; "abcdefghij" (10
	// cells) wraps onto 2 rows, so ConPTY is on row 3 after the LF and a
	// CUP to row 4 should skip exactly one row.
	v := NewView("name", 0, 0, 6, 30, OutputNormal) // Width=7, InnerWidth=5
	v.writeString("abcdefghij\n")
	v.writeString("\x1b[4;1Hxyz\n")

	got := make([][]string, 0, len(v.buf.lines))
	for _, l := range v.buf.lines {
		got = append(got, cellsToStrings(l.cells))
	}
	assert.Equal(t, [][]string{
		{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"},
		{},
		{"x", "y", "z"},
	}, got)
}

func stringToCells(s string) []cell {
	var cells []cell
	state := -1
	for len(s) > 0 {
		var c string
		var w int
		c, s, w, state = uniseg.FirstGraphemeClusterInString(s, state)
		cells = append(cells, cell{chr: c, width: w})
	}
	return cells
}

func cellsToString(cells []cell) string {
	var s strings.Builder
	for _, c := range cells {
		s.WriteString(c.chr)
	}
	return s.String()
}

func cellsToStrings(cells []cell) []string {
	return lo.Map(cells, func(c cell, _ int) string { return c.chr })
}

func TestWrapIndentMark(t *testing.T) {
	v := NewView("name", 0, 0, 11, 10, OutputNormal) // InnerWidth is 10
	v.Wrap = true
	fmt.Fprintf(v, "1 %sone two three\none two three\n漢 %sone two three", WrapIndentMark, WrapIndentMark)

	assert.Equal(t, []string{"1 one two three", "one two three", "漢 one two three"}, v.BufferLines())
	assert.Equal(t, []string{"1 one two", "  three", "one two", "three", "漢 one two", "   three"}, v.ViewBufferLines())

	v.Clear()
	fmt.Fprint(v, "one two three")
	assert.Equal(t, []string{"one two", "three"}, v.ViewBufferLines())
}

func TestLineWrap(t *testing.T) {
	testCases := []struct {
		name     string
		line     string
		columns  int
		indent   int
		expected []string
	}{
		{
			name:    "Wrap on space",
			line:    "Hello World",
			columns: 5,
			expected: []string{
				"Hello",
				"World",
			},
		},
		{
			name:    "Wrap on hyphen",
			line:    "Hello-World",
			columns: 6,
			expected: []string{
				"Hello-",
				"World",
			},
		},
		{
			name:    "Wrap on hyphen 2",
			line:    "Blah Hello-World",
			columns: 12,
			expected: []string{
				"Blah Hello-",
				"World",
			},
		},
		{
			name:    "Wrap on hyphen 3",
			line:    "Blah Hello-World",
			columns: 11,
			expected: []string{
				"Blah Hello-",
				"World",
			},
		},
		{
			name:    "Wrap on hyphen 4",
			line:    "Blah Hello-World",
			columns: 10,
			expected: []string{
				"Blah Hello",
				"-World",
			},
		},
		{
			name:    "Wrap on space 2",
			line:    "Blah Hello World",
			columns: 10,
			expected: []string{
				"Blah Hello",
				"World",
			},
		},
		{
			name:    "Wrap on space with more words",
			line:    "Longer word here",
			columns: 10,
			expected: []string{
				"Longer",
				"word here",
			},
		},
		{
			name:    "Split word that's too long",
			line:    "ThisWordIsWayTooLong",
			columns: 10,
			expected: []string{
				"ThisWordIs",
				"WayTooLong",
			},
		},
		{
			name:    "Split word that's too long over multiple lines",
			line:    "ThisWordIsWayTooLong",
			columns: 5,
			expected: []string{
				"ThisW",
				"ordIs",
				"WayTo",
				"oLong",
			},
		},
		{
			name:    "Word that's too long after a space at the start of the line",
			line:    " ThisWordIsWayTooLong",
			columns: 10,
			expected: []string{
				"",
				"ThisWordIs",
				"WayTooLong",
			},
		},
		{
			name:    "Word that's too long after two spaces, the second of which starts a row",
			line:    "Previously  ThisWordIsWayTooLong",
			columns: 10,
			expected: []string{
				"Previously",
				"",
				"ThisWordIs",
				"WayTooLong",
			},
		},
		{
			name:    "Lots of hyphens",
			line:    "one-two-three-four-five",
			columns: 8,
			expected: []string{
				"one-two-",
				"three-",
				"four-",
				"five",
			},
		},
		{
			name:    "Several lines using all the available width",
			line:    "aaa bb cc ddd-ee ff",
			columns: 5,
			expected: []string{
				"aaa",
				"bb cc",
				"ddd-",
				"ee ff",
			},
		},
		{
			name:    "Multi-cell runes",
			line:    "🐤🐤🐤 🐝🐝 🙉 🦊🦊🦊-🐬🐬 🦢🦢",
			columns: 9,
			expected: []string{
				"🐤🐤🐤",
				"🐝🐝 🙉",
				"🦊🦊🦊-",
				"🐬🐬 🦢🦢",
			},
		},
		{
			name:    "Space in last column",
			line:    "hello world",
			columns: 6,
			expected: []string{
				"hello",
				"world",
			},
		},
		{
			name:    "Hyphen in last column",
			line:    "hello-world",
			columns: 6,
			expected: []string{
				"hello-",
				"world",
			},
		},
		{
			name:    "English text",
			line:    "+The sea reach of the Thames stretched before us like the bedinnind of an interminable waterway. In the offind the sea and the sky were welded todether without a joint, and in the luminous space the tanned sails of the bardes drifting blah blah",
			columns: 81,
			expected: []string{
				"+The sea reach of the Thames stretched before us like the bedinnind of an",
				"interminable waterway. In the offind the sea and the sky were welded todether",
				"without a joint, and in the luminous space the tanned sails of the bardes",
				"drifting blah blah",
			},
		},
		{
			name:    "Indent",
			line:    "12 one two three-four five",
			columns: 10,
			indent:  3,
			expected: []string{
				"12 one two",
				"   three-",
				"   four",
				"   five",
			},
		},
		{
			name:    "Indent with a word that's too long",
			line:    "12 ThisWordIsWayTooLong",
			columns: 10,
			indent:  3,
			expected: []string{
				"12 ThisWor",
				"   dIsWayT",
				"   ooLong",
			},
		},
		{
			name:    "Indent with a word that's too long after a space",
			line:    "12 // ThisWordIsWayTooLong",
			columns: 10,
			indent:  3,
			expected: []string{
				"12 //",
				"   ThisWor",
				"   dIsWayT",
				"   ooLong",
			},
		},
		{
			name:    "Indent with multi-cell runes",
			line:    "12 🐤🐤🐤 🐝🐝🐝🐝",
			columns: 9,
			indent:  3,
			expected: []string{
				"12 🐤🐤🐤",
				"   🐝🐝🐝",
				"   🐝",
			},
		},
		{
			name:    "Multi-cell runes after a space at the start of the line",
			line:    " 🐤🐤🐤",
			columns: 5,
			expected: []string{
				"",
				"🐤🐤",
				"🐤",
			},
		},
		{
			name:    "Multi-cell runes after two spaces, the second of which starts a row",
			line:    "hello  🐤🐤🐤",
			columns: 5,
			expected: []string{
				"hello",
				"",
				"🐤🐤",
				"🐤",
			},
		},
		{
			name:    "Indent that takes up more than half of the width",
			line:    "12 one two",
			columns: 5,
			indent:  3,
			expected: []string{
				"12",
				"one",
				"two",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lineCells := stringToCells(tc.line)

			result := lineWrap(lineCells, tc.columns, tc.indent)

			resultStrings := make([]string, len(result))
			for i, line := range result {
				resultStrings[i] = cellsToString(line)
			}

			assert.EqualValues(t, tc.expected, resultStrings)
		})
	}
}

// TestNewlineTerminatedLineClearsTrailingBg verifies that a '\n' resets
// any attributes (e.g. AttrReverse-driven background) past the line's
// content, so a reversed cell at the end doesn't bleed into the empty
// area to the right.
func TestNewlineTerminatedLineClearsTrailingBg(t *testing.T) {
	WithSimulationScreen(t, 14, 5)

	v := NewView("name", 0, 0, 11, 4, OutputNormal)

	// \x1b[7m sets reverse; \x1b[31m sets fg=red. With reverse the cell
	// renders with bg=red. The trailing area past "foo" must NOT extend
	// the red bg because '\n' marks the line as cleanly terminated.
	v.writeString("\x1b[7m\x1b[31mfoo\x1b[0m\n")
	v.draw(true)

	// First row: cells 1..3 are "foo" (render with red bg via reverse),
	// cells 4..10 are trailing and should be plain default.
	for x := 4; x <= 10; x++ {
		_, style, _ := Screen.Get(x, 1)
		assert.Equal(t, tcell.ColorDefault, style.GetForeground(),
			"trailing cell at (%d, 1) should have default fg", x)
		assert.False(t, style.HasReverse(),
			"trailing cell at (%d, 1) should not have reverse attribute", x)
	}
}

// TestUnterminatedReverseLineDoesNotExtend verifies that an unterminated
// line ending with an AttrReverse cell does NOT propagate the reversed
// background past the line's content — matching real terminal behavior
// (try `print '\x1b[7m\x1b[31mfoo'` in a shell). The trailing area
// is rendered as plain default.
func TestUnterminatedReverseLineDoesNotExtend(t *testing.T) {
	WithSimulationScreen(t, 14, 5)

	v := NewView("name", 0, 0, 11, 4, OutputNormal)

	// Reverse + red fg, "foo", no termination. The trailing cells past
	// "foo" should be plain default, NOT a continuation of the red bg.
	v.writeString("\x1b[7m\x1b[31mfoo")
	v.draw(true)

	// Cells 4..10 are trailing and should be default with no reverse.
	for x := 4; x <= 10; x++ {
		_, style, _ := Screen.Get(x, 1)
		assert.Equal(t, tcell.ColorDefault, style.GetForeground(),
			"trailing cell at (%d, 1) should have default fg", x)
		assert.False(t, style.HasReverse(),
			"trailing cell at (%d, 1) should not have reverse attribute", x)
	}
}

// TestShortFilledLineExtendsBgWithoutWrap verifies that '\x1b[K' fills
// the rest of the line with the current bg color for a line that's
// short enough to fit within the view's inner width.
func TestShortFilledLineExtendsBgWithoutWrap(t *testing.T) {
	WithSimulationScreen(t, 14, 5)

	v := NewView("name", 0, 0, 11, 4, OutputNormal)

	// \x1b[41m sets bg=red. "hi" fits within InnerWidth=10; \x1b[K should
	// fill the remaining 8 cells with red.
	v.writeString("\x1b[41mhi\x1b[K\x1b[0m\n")
	v.draw(true)

	// All ten cells at (1..10, 1) should have red bg.
	for x := 1; x <= 10; x++ {
		_, style, _ := Screen.Get(x, 1)
		assert.Equal(t, color.Maroon, style.GetBackground(),
			"cell at (%d, 1) should have red bg", x)
	}
}

// TestWrappedFilledLineExtendsBgToEdge verifies that when a line is
// filled to the edge with \x1b[K (the pattern used by `delta` for diff
// lines) but exceeds the view's inner width, every wrapped segment
// extends the fill background past its content to the right edge.
func TestWrappedFilledLineExtendsBgToEdge(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	// View dimensions: Width=12 (x0=0..x1=11), Height=6; InnerWidth=10,
	// InnerHeight=4. Frame inset of 1 places content cells at screen
	// (1..10, 1..4).
	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.Wrap = true

	// Content with spaces so word wrap ends each segment before the
	// right edge: "aaa bbb ccc ddd eee" wraps at InnerWidth=10 to three
	// segments — "aaa bbb" / "ccc ddd" / "eee". Each row's trailing area
	// must pick up the red fill from \x1b[K.
	v.writeString("\x1b[41m" + "aaa bbb ccc ddd eee" + "\x1b[0m\x1b[41m\x1b[K\x1b[0m\n")
	v.draw(true)

	// All three wrapped rows should have the red fill background across
	// the full InnerWidth, including the trailing cells past each row's
	// last word.
	for y := 1; y <= 3; y++ {
		for x := 1; x <= 10; x++ {
			_, style, _ := Screen.Get(x, y)
			assert.Equal(t, color.Maroon, style.GetBackground(),
				"cell at (%d, %d) should have red bg", x, y)
		}
	}
}

// TestMulticolorWrappedFillUsesLastCellOfEachSegment demonstrates that
// when a wrapped line switches bg color part-way through and ends with
// \x1b[K, the trailing area on each wrapped row should match the bg
// that was active where that row's content ended — not the \x1b[K bg,
// which would bleed the color from the end of the logical line back
// into the earlier wrapped rows.
func TestMulticolorWrappedFillUsesLastCellOfEachSegment(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	// View dimensions: Width=12 (x0=0..x1=11), Height=6; InnerWidth=10,
	// InnerHeight=4. Frame inset of 1 places content cells at screen
	// (1..10, 1..4).
	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.Wrap = true

	// Content "aaa bbb ccc" is 11 cells; lineWrap breaks at the space
	// between "bbb" and "ccc" (index 7) so segment 1 is "aaa bbb" (red,
	// last cell red) and segment 2 is "ccc" (green, last cell green).
	// \x1b[K records the green bg on the source line.
	v.writeString("\x1b[41maaa bbb\x1b[42m ccc\x1b[K\x1b[0m\n")
	v.draw(true)

	// Row 1's content ends with a red cell at x=7, so trailing columns
	// 8..10 should pick up red rather than the \x1b[K's green.
	for x := 8; x <= 10; x++ {
		_, style, _ := Screen.Get(x, 1)
		assert.Equal(t, color.Maroon, style.GetBackground(),
			"trailing cell at (%d, 1) should have red bg (matching segment's last cell)", x)
	}

	// Row 2's content ends with a green cell at x=3, so trailing
	// columns 4..10 should pick up green (matching both the segment's
	// last cell and the \x1b[K bg — these happen to agree here).
	for x := 4; x <= 10; x++ {
		_, style, _ := Screen.Get(x, 2)
		assert.Equal(t, color.Green, style.GetBackground(),
			"trailing cell at (%d, 2) should have green bg", x)
	}
}

func TestEraseInLineInCopiedContent(t *testing.T) {
	from := NewView("from", 0, 0, 10, 10, OutputTrue)
	from.SetContent("hello")
	v := NewView("name", 0, 0, 10, 10, OutputTrue)
	v.CopyContent(from)

	v.SetWritePos(2, 0)
	_, _ = v.Write([]byte("\x1b[K"))

	assert.Equal(t, []string{"he"}, v.BufferLines())
}

func TestApplySelTextColor(t *testing.T) {
	scenarios := []struct {
		name         string
		fgColor      Attribute
		selTextColor Attribute
		expected     Attribute
	}{
		{
			name:         "adds attributes",
			fgColor:      ColorRed | AttrUnderline,
			selTextColor: AttrBold,
			expected:     ColorRed | AttrUnderline | AttrBold,
		},
		{
			name:         "replaces the color",
			fgColor:      ColorRed | AttrUnderline,
			selTextColor: ColorWhite | AttrBold,
			expected:     ColorWhite | AttrUnderline | AttrBold,
		},
		{
			name:         "replaces an RGB color",
			fgColor:      NewRGBColor(0x12, 0x34, 0x56),
			selTextColor: ColorBlue,
			expected:     ColorBlue,
		},
		{
			name:         "leaves the text alone if default",
			fgColor:      ColorRed | AttrUnderline,
			selTextColor: ColorDefault,
			expected:     ColorRed | AttrUnderline,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, applySelTextColor(s.fgColor, s.selTextColor))
		})
	}
}

// A view that wraps draws one line of its content as several view lines, and the
// cursor and the range anchor count those. What is asked about a selection is
// which lines of the content it covers, so those are what it has to be reported
// in.
func TestSelectedLinesOfWrappedContent(t *testing.T) {
	v := NewView("name", 0, 0, 11, 10, OutputNormal) // InnerWidth 10
	v.Wrap = true
	v.Highlight = true

	// "a line that wraps" takes two view lines, so the four lines of content are
	// drawn as five: "one", "two", "a line th", "at wraps", "four".
	v.writeString("one\ntwo\na line that wraps\nfour\n")
	assert.Equal(t, 5, v.ViewLinesHeight())

	// The cursor on the wrapped line's second half is on that line.
	v.FocusPoint(0, 3, false)
	assert.Equal(t, "a line that wraps", v.SelectedLine())

	// A range over both halves of the wrapped line covers one line of content.
	v.SetRangeSelectStart(2)
	assert.Equal(t, []string{"a line that wraps"}, v.SelectedLines())
}

func TestLineFlashReversesTheSelectionBarWithoutChangingSelection(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.Highlight = true
	v.SelBgColor = ColorBlue
	v.SelectedLineColorWidth = 2
	v.writeString("one\ntwo\nthree\n")
	v.FocusPoint(0, 1, false)
	v.SetLineFlash(1)
	v.draw(true)

	for x := 1; x <= 2; x++ {
		_, style, _ := Screen.Get(x, 2)
		assert.True(t, style.HasReverse(), "selection-bar cell at (%d, 2) should flash", x)
	}
	_, style, _ := Screen.Get(3, 2)
	assert.False(t, style.HasReverse(), "the flash should stop after the selection bar")
	assert.Equal(t, "two", v.SelectedLine(), "flashing should not change the selection")

	v.ClearLineFlash()
	v.draw(true)
	_, style, _ = Screen.Get(1, 2)
	assert.False(t, style.HasReverse(), "clearing should remove the flash")
}

// The selection bar on the right edge covers a double-width character that reaches
// into it, like the bar on the left edge does.
func TestSelectionBarOnTheRightEdgeCoversADoubleWidthCharacter(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Highlight = true
	v.SelBgColor = ColorBlue
	v.SelectedLineColorWidth = 2

	// に takes view columns 7 and 8, and the bar the last two, 8 and 9.
	v.writeString("abcdefgにj\n")
	v.draw(true)

	// The frame puts view column x at screen column x+1.
	highlighted := func(x int) bool {
		_, style, _ := Screen.Get(x+1, 1)
		return style.GetBackground() != tcell.ColorDefault
	}
	assert.False(t, highlighted(6))
	assert.True(t, highlighted(7), "に reaches into the bar")
	assert.True(t, highlighted(9))
}

// Resizing a view throws away the wrapping of its content and wraps it again for
// the new width, which moves every line of it to a different view line. The
// positions into the view count view lines, so they all have to come along.
func TestResizingAWrappingViewKeepsItsPlaceInTheContent(t *testing.T) {
	g := &Gui{}
	v, _ := g.SetView("name", 0, 0, 11, 10, 0) // InnerWidth 10
	v.Wrap = true
	v.Highlight = true

	// Two wrapping lines, with a single line between them: eight view lines for
	// five lines of content.
	v.writeString("one\na line that wraps\ntwo\nanother wrapping line\nthree\n")
	assert.Equal(t, 8, v.ViewLinesHeight())

	// A range over the whole of the second wrapping line, which is drawn as view
	// lines 4 to 6.
	v.SetRangeSelectStart(4)
	v.FocusPoint(0, 6, false)
	assert.Equal(t, []string{"another wrapping line"}, v.SelectedLines())

	// Widen the view so that nothing wraps any more.
	_, _ = g.SetView("name", 0, 0, 31, 10, 0) // InnerWidth 30
	assert.Equal(t, 5, v.ViewLinesHeight())

	assert.Equal(t, []string{"another wrapping line"}, v.SelectedLines())
}

// A double-width character that starts in the last column doesn't fit, and shows as a
// blank there rather than reaching into the frame.
func TestDoubleWidthCharacterAtTheRightEdge(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10

	v.writeString("abcdefghiプ\n")
	v.draw(true)

	// The frame puts view column 9 at screen column 10.
	chr, _, width := Screen.Get(10, 1)
	assert.Equal(t, " ", chr)
	assert.Equal(t, 1, width)
}

// A double-width character that is scrolled halfway out to the left shows as a blank
// in the column it still reaches into, so that the column is drawn like every other.
func TestDoubleWidthCharacterCutOffAtTheLeftEdge(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Highlight = true
	v.SelBgColor = ColorBlue

	v.writeString("にプ\n")
	v.SetOriginX(1)
	v.draw(true)

	// The frame puts view column 0 at screen column 1.
	chr, style, _ := Screen.Get(1, 1)
	assert.Equal(t, " ", chr)
	assert.Equal(t,
		true,
		style.GetBackground() != tcell.ColorDefault,
		"the selection covers the column")

	chr, _, _ = Screen.Get(2, 1)
	assert.Equal(t, "プ", chr)
}

// The inclusion gutter reserves columns at the left of every line, draws its marker
// on the marked lines only, and moves the content out of the way.
func TestInclusionGutter(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	// InnerWidth 10; the frame puts view x=0 at screen x=1.
	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.Wrap = true
	v.InclusionGutterMarker = "✓"

	v.writeString("aaa\nbbb\nccc\n")

	// The gutter is two columns wide — the marker and a space; mark the middle line.
	v.SetInclusionGutter(true, []bool{false, true, false})
	v.draw(true)

	chr, _, _ := Screen.Get(1, 1)
	assert.Equal(t, " ", chr, "an unmarked line has no marker")
	chr, _, _ = Screen.Get(1, 2)
	assert.Equal(t, "✓", chr, "a marked line has one")
	chr, _, _ = Screen.Get(1, 3)
	assert.Equal(t, " ", chr, "an unmarked line has no marker")

	// The content begins after the gutter: view x=2, i.e. screen x=3.
	chr, _, _ = Screen.Get(3, 1)
	assert.Equal(t, "a", chr)
	chr, _, _ = Screen.Get(3, 2)
	assert.Equal(t, "b", chr)
	chr, _, _ = Screen.Get(3, 3)
	assert.Equal(t, "c", chr)

	// Hiding the gutter puts the content back at the left edge.
	v.SetInclusionGutter(false, nil)
	v.draw(true)
	chr, _, _ = Screen.Get(1, 1)
	assert.Equal(t, "a", chr)
}

// A search match beside the inclusion gutter is highlighted where it is drawn.
func TestSearchMatchBesideTheInclusionGutter(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.InclusionGutterMarker = "✓"

	v.writeString("0123456789\n")
	v.SetInclusionGutter(true, []bool{true})
	v.UpdateSearchResults("34", nil)
	v.draw(true)

	highlightedColumns := func(y int) string {
		s := ""
		for x := 1; x <= 10; x++ {
			_, style, _ := Screen.Get(x, y)
			s += lo.Ternary(style.GetBackground() != tcell.ColorDefault, "#", ".")
		}
		return s
	}
	// The row reads "✓ 01234567", so the match is at view columns 5 and 6.
	assert.Equal(t,
		".....##...",
		highlightedColumns(1))

	// Scrolled sideways, a match that begins in the columns scrolled off to the left
	// is highlighted where it shows, and not in the gutter.
	v.UpdateSearchResults("12", nil)
	v.SetOriginX(2)
	v.draw(true)
	// The row reads "✓ 23456789", so the "2" of the match is at view column 2.
	assert.Equal(t,
		"..#.......",
		highlightedColumns(1))
}

// A hyperlink beside the inclusion gutter is underlined while the mouse is over it.
func TestHoveredHyperlinkBesideTheInclusionGutter(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.InclusionGutterMarker = "✓"
	v.UnderlineHyperLinksOnlyOnHover = true

	v.writeString("ab\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\cdefg\n")
	v.SetInclusionGutter(true, []bool{true})

	// The row reads "✓ ablinkcd". Point at the "l" of "link", at view column 4,
	// which the frame puts at screen column 5.
	v.onMouseMove(5, 1)
	v.draw(true)

	underlinedColumns := func(y int) string {
		s := ""
		for x := 1; x <= 10; x++ {
			_, style, _ := Screen.Get(x, y)
			s += lo.Ternary(style.HasUnderline(), "_", ".")
		}
		return s
	}
	assert.Equal(t,
		"....____..",
		underlinedColumns(1))

	// Scrolled sideways, a hyperlink that begins in the columns scrolled off to the
	// left is underlined where it shows, and not in the gutter. The row reads
	// "✓ inkcdefg"; point at the "k" of "link", at view column 4 again.
	v.SetOriginX(3)
	v.onMouseMove(5, 1)
	v.draw(true)
	assert.Equal(t,
		"..___.....",
		underlinedColumns(1))
}

// Clicking a hyperlink beside the inclusion gutter opens it.
func TestClickHyperlinkBesideTheInclusionGutter(t *testing.T) {
	g := newTestGui(t)
	v, _ := g.SetView("main", 0, 0, 20, 10, 0)
	v.InclusionGutterMarker = "✓"

	v.writeString("\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\ text\n")
	v.SetInclusionGutter(true, []bool{true})

	opened := []string{}
	g.SetOpenHyperlinkFunc(func(link string, _ string) error {
		opened = append(opened, link)
		return nil
	})

	// The row reads "✓ link text". Click the "k" of "link", at view column 5, which
	// the frame puts at screen column 6.
	assert.NoError(t, g.onKey(&GocuiEvent{
		Type: eventMouse, MouseX: 6, MouseY: 1,
		Key: NewKeyName(MouseLeft),
	}))
	assert.Equal(t,
		[]string{"https://example.com"},
		opened)
}

// Content scrolled to the right goes under the gutter, not over it: the gutter
// stays where it is, and the content shows from the scroll position onwards.
func TestInclusionGutterWithHorizontallyScrolledContent(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.InclusionGutterMarker = "✓"

	v.writeString("0123456789abcdef\n0123456789abcdef\n")
	v.SetInclusionGutter(true, []bool{true, false})
	v.SetOriginX(3)
	v.draw(true)

	row := func(y int) string {
		s := ""
		for x := 1; x <= 10; x++ {
			chr, _, _ := Screen.Get(x, y)
			s += chr
		}
		return s
	}
	assert.Equal(t, "✓ 3456789a", row(1))
	assert.Equal(t, "  3456789a", row(2))
}

// Selecting a search match that is off screen to the side scrolls the view so that
// the match starts a third of the way across it, or back to the left edge if that
// is enough to show the match. A match on screen leaves the view where it is.
func TestSelectSearchResultScrollsTheMatchIntoView(t *testing.T) {
	v := NewView("name", 0, 0, 13, 5, OutputNormal) // InnerWidth 12

	v.writeString("0123456789abcdefghijklmnopqrstuvwxyz\n")

	v.UpdateSearchResults("uv", nil)
	v.SelectSearchResult(0)
	assert.Equal(t, 26, v.OriginX(), "u is at 30, and a third of the width is 4")

	v.UpdateSearchResults("yz", nil)
	v.SelectSearchResult(0)
	assert.Equal(t, 26, v.OriginX(), "the match is on screen")

	v.UpdateSearchResults("mn", nil)
	v.SelectSearchResult(0)
	assert.Equal(t, 18, v.OriginX())

	v.UpdateSearchResults("ab", nil)
	v.SelectSearchResult(0)
	assert.Equal(t, 0, v.OriginX(), "the match fits without scrolling")

	// The gutter leaves the content ten columns, of which a third is 3.
	v.InclusionGutterMarker = "✓"
	v.SetInclusionGutter(true, []bool{false})
	v.UpdateSearchResults("ab", nil)
	v.SelectSearchResult(0)
	assert.Equal(t, 7, v.OriginX(), "a is at 10, and doesn't fit in the first ten columns")
}

// A view scrolled further right than its content needs goes back as far as it takes
// to put the end of the widest line at the right edge, and no further.
func TestClampOriginXToContent(t *testing.T) {
	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.InclusionGutterMarker = "✓"

	// The widest line is 16 wide.
	v.writeString("0123456789abcdef\nshort\n")

	v.SetOriginX(4)
	v.ClampOriginXToContent()
	assert.Equal(t, 4, v.OriginX(), "the widest line still reaches the right edge")

	v.SetOriginX(10)
	v.ClampOriginXToContent()
	assert.Equal(t, 6, v.OriginX())

	// The gutter leaves the content eight columns.
	v.SetInclusionGutter(true, []bool{false, false})
	v.SetOriginX(10)
	v.ClampOriginXToContent()
	assert.Equal(t, 8, v.OriginX())

	// Content that fits needs no scrolling at all.
	v.Clear()
	v.writeString("short\n")
	v.ClampOriginXToContent()
	assert.Equal(t, 0, v.OriginX())
}

// A marked line the view wraps is marked on every segment it is drawn as, so that
// the mark doesn't look like it belongs to the first part of the line alone. The
// gutter takes its columns out of the width the content wraps in.
func TestInclusionGutterMarksEverySegmentOfAWrappedLine(t *testing.T) {
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Wrap = true
	v.InclusionGutterMarker = "✓"

	// Ten cells, wrapping at eight once the two-column gutter is shown.
	v.writeString("0123456789\n")
	v.SetInclusionGutter(true, []bool{true})
	v.draw(true)

	chr, _, _ := Screen.Get(1, 1)
	assert.Equal(t, "✓", chr)
	chr, _, _ = Screen.Get(3, 1)
	assert.Equal(t, "0", chr)
	chr, _, _ = Screen.Get(10, 1)
	assert.Equal(t, "7", chr, "the content wraps at the width the gutter leaves it")

	chr, _, _ = Screen.Get(1, 2)
	assert.Equal(t, "✓", chr, "the line's second segment is marked too")
	chr, _, _ = Screen.Get(3, 2)
	assert.Equal(t, "8", chr)
}

// Showing the gutter narrows the content, so the content wraps again — and the
// positions into it, which count the segments lines are drawn as, have to come
// along, as they do for any other change of width.
func TestShowingTheInclusionGutterKeepsThePlaceInTheContent(t *testing.T) {
	v := NewView("name", 0, 0, 11, 10, OutputNormal) // InnerWidth 10
	v.Wrap = true
	v.Highlight = true
	v.InclusionGutterMarker = "✓"

	v.writeString("one\ntwo\nthree\nsomethingfartoolong\n")
	assert.Equal(t, 5, v.ViewLinesHeight())

	v.FocusPoint(0, 2, false)
	assert.Equal(t, "three", v.SelectedLine())

	// With eight columns left for the content, the last line wraps into three
	// segments rather than two.
	v.SetInclusionGutter(true, []bool{false, false, true, false})
	assert.Equal(t, 6, v.ViewLinesHeight())
	assert.Equal(t, "three", v.SelectedLine())
}

func TestStartsWithPrintableASCIICluster(t *testing.T) {
	// Wherever the shortcut applies, uniseg must agree with it: the character is a
	// cluster of its own, and one column wide.
	agreesWithUniseg := func(p []byte) {
		if !startsWithPrintableASCIICluster(p) {
			return
		}
		cluster, _, width, _ := uniseg.FirstGraphemeCluster(p, -1)
		assert.Equal(t, p[:1], cluster, "%q", p)
		assert.Equal(t, 1, width, "%q", p)
	}
	for first := range byte(utf8.RuneSelf) {
		agreesWithUniseg([]byte{first})
		for second := range byte(utf8.RuneSelf) {
			agreesWithUniseg([]byte{first, second})
		}
	}

	assert.True(t, startsWithPrintableASCIICluster([]byte("ab")))
	assert.False(t, startsWithPrintableASCIICluster([]byte("e\u0301")))
	assert.False(t, startsWithPrintableASCIICluster([]byte("\t")))
	assert.False(t, startsWithPrintableASCIICluster([]byte("\r\n")))
	assert.False(t, startsWithPrintableASCIICluster([]byte("\x1b[")))
}

// filesPanelContent returns n lines shaped like the lines of the files panel, with
// colors and file icons.
func filesPanelContent(n int) string {
	var sb strings.Builder
	for i := range n {
		fmt.Fprintf(&sb, "    ??\x1b[39m \x1b[0m\x1b[38;2;255;202;41m\U000f031e\x1b[0m\x1b[39m \x1b[0m\x1b[39msome_module_file_%06d.js\x1b[0m\n", i)
	}
	return sb.String()
}

// diffContent returns n lines shaped like the output of `git diff --color`.
func diffContent(n int) string {
	var sb strings.Builder
	for i := range n {
		switch i % 4 {
		case 0:
			fmt.Fprintf(&sb, "\x1b[32m+\tif err := doSomething(ctx, %d); err != nil {\x1b[m\n", i)
		case 1:
			fmt.Fprintf(&sb, "\x1b[31m-\t\treturn fmt.Errorf(\"failed to do something: %%w\", err)\x1b[m\n")
		default:
			fmt.Fprintf(&sb, " \t// an unchanged context line with a bit of text, number %d\n", i)
		}
	}
	return sb.String()
}

func BenchmarkSetContentFilesPanel(b *testing.B) {
	content := filesPanelContent(100_000)
	b.ReportAllocs()
	for b.Loop() {
		v := NewView("name", 0, 0, 100, 40, OutputTrue)
		v.SetContent(content)
	}
}

// A diff arrives in the main view a line at a time.
func BenchmarkWriteDiffLineByLine(b *testing.B) {
	lines := bytes.SplitAfter([]byte(diffContent(100_000)), []byte("\n"))
	b.ReportAllocs()
	for b.Loop() {
		v := NewView("name", 0, 0, 100, 40, OutputTrue)
		for _, line := range lines {
			_, _ = v.Write(line)
		}
	}
}
