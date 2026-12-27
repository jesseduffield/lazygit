package diff_renderer

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// columnDivider goes between the two columns of a side-by-side layout
const columnDivider = "│"

// cell is what one of the two columns shows next to what is in the other one. It has no
// rows if it is empty.
type cell struct {
	record                 string
	lineNumber, lineToEdit int
	// The text, wrapped to the width of the column. The view can't do this, because it
	// only wraps whole rows.
	rows [][]styledText
	// The style of the rest of the column after the text
	background style
}

// writeBlockSideBySide shows the current block of changes with each deleted line next to
// the added one that is the changed version of it. The other lines have rows of their
// own, so that they can be staged separately.
func (self *renderer) writeBlockSideBySide() {
	changes := compareLines(self.deleted, self.added)

	nextAdded := 0
	writeAddedUpTo := func(end int) {
		for ; nextAdded < end; nextAdded++ {
			self.writeContentLine(self.added[nextAdded], nil)
		}
	}
	for i, deleted := range self.deleted {
		pair := changes.pairs[i]
		writeAddedUpTo(pair)
		if len(self.added) > 0 {
			deleted.newLine = self.added[0].newLine + nextAdded
		}
		if pair == -1 {
			self.writeContentLine(deleted, nil)
			continue
		}
		added := self.added[pair]
		self.writeCells(
			self.cellOfLine(deleted, changes.inDeleted[i], deleted.oldLine),
			self.cellOfLine(added, changes.inAdded[pair], added.newLine))
		self.writeCells(self.cellOfNote(deleted.noNewlineNote), self.cellOfNote(added.noNewlineNote))
		nextAdded++
	}
	writeAddedUpTo(len(self.added))
}

// writeLineSideBySide shows a line that has no counterpart on the other side, or one that
// is the same on both sides
func (self *renderer) writeLineSideBySide(line contentLine) {
	left, right := inColumnsOf(line.kind,
		self.cellOfLine(line, nil, line.oldLine), self.cellOfLine(line, nil, line.newLine))
	if line.kind == contextLine {
		// It is a single line of the diff
		right.record = ""
	}
	self.writeCells(left, right)
}

// inColumnsOf leaves only those of the two cells that a line of the given kind has
func inColumnsOf(kind lineKind, left, right cell) (cell, cell) {
	switch kind {
	case deletedLine:
		return left, cell{}
	case addedLine:
		return cell{}, right
	default:
		return left, right
	}
}

func (self *renderer) cellOfLine(line contentLine, emphasized []span, lineNumber int) cell {
	background, _ := self.stylesOfLine(line)
	return cell{
		record:     self.recordOfLine(line),
		lineNumber: lineNumber,
		lineToEdit: line.newLine,
		rows:       wrapStyledText(self.styledCode(line, emphasized), self.columnWidth()-self.lineNumberWidth()),
		background: background,
	}
}

// cellOfNote returns a cell with git's note about a missing newline, or an empty one if
// there is no note
func (self *renderer) cellOfNote(note string) cell {
	if note == "" {
		return cell{}
	}
	return cell{rows: wrapStyledText(
		[]styledText{{note, self.palette.faint}}, self.columnWidth()-self.lineNumberWidth())}
}

// columnWidth returns the width of each of the two columns, with the line numbers. If a
// column of the view is left over, the background of the right column covers it.
func (self *renderer) columnWidth() int {
	return (self.options.Width - utils.StringWidth(columnDivider)) / 2
}

// lineNumberWidth returns the width of the line numbers in each of the two columns
func (self *renderer) lineNumberWidth() int {
	return self.hunk.lineNumberColumns.totalWidth() / 2
}

// writeCells shows two cells next to each other. Every row has the records of both, even if
// only one of them has text in it, so that it doesn't matter which of the rows is staged.
func (self *renderer) writeCells(left, right cell) {
	for i := range max(len(left.rows), len(right.rows)) {
		leftText, leftWidth, leftBackground := self.rowOfCell(left, i)
		rightText, _, rightBackground := self.rowOfCell(right, i)

		row := left.record + leftText +
			styled(strings.Repeat(" ", max(0, self.columnWidth()-leftWidth)), leftBackground) +
			styled(columnDivider, self.palette.faint) +
			right.record + rightText
		if rightBackground != "" {
			row += fillStyle(rightBackground)
		}
		self.writeRow(row, false)
	}
}

// rowOfCell returns the text of one of the rows of a cell, its width, and the background of
// the rest of that row. There is nothing in the row if the cell has fewer rows.
func (self *renderer) rowOfCell(cell cell, index int) (text string, width int, background style) {
	if index >= len(cell.rows) {
		return "", 0, ""
	}

	width = self.lineNumberWidth()
	if width > 0 {
		lineNumber := lo.Ternary(index == 0, cell.lineNumber, 0)
		text = styled(self.lineNumber(lineNumber, cell.lineToEdit), self.palette.faint)
	}
	for _, part := range cell.rows[index] {
		text += styled(part.text, part.style)
		width += utils.StringWidth(part.text)
	}
	return text, width, cell.background
}

// wrapStyledText splits a text into rows of the given width, at the same places as the view
// does this for a long line
func wrapStyledText(parts []styledText, width int) [][]styledText {
	text := strings.Join(lo.Map(parts, func(part styledText, _ int) string { return part.text }), "")
	if utils.StringWidth(text) <= width {
		return [][]styledText{parts}
	}

	lines, _, _ := utils.WrapViewLinesToWidth(true, true, text, max(1, width), 0)
	rows := make([][]styledText, len(lines))
	for i, line := range lines {
		rows[i], parts = splitStyledText(parts, len(line))
		text = text[len(line):]
		// If a line is wrapped at a space, the space is left out
		if i < len(lines)-1 && strings.HasPrefix(text, " ") {
			_, parts = splitStyledText(parts, 1)
			text = text[1:]
		}
	}
	return rows
}

// splitStyledText splits a text after the given number of bytes
func splitStyledText(parts []styledText, length int) (before, after []styledText) {
	for i, part := range parts {
		if length < len(part.text) {
			if length > 0 {
				before = append(before, styledText{part.text[:length], part.style})
			}
			after = append(after, styledText{part.text[length:], part.style})
			return before, append(after, parts[i+1:]...)
		}
		before = append(before, part)
		length -= len(part.text)
	}
	return before, nil
}
