package diff_renderer

import (
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/samber/lo"
)

// minLineNumberWidth keeps the code in the same column for all hunks of a diff unless
// a file is very long
const minLineNumberWidth = 4

// lineNumberColumns says which line numbers are shown next to the lines of a hunk
type lineNumberColumns struct {
	// The number in the old version of the file. It is left out if there is no old
	// version, and in a combined diff, which has several of them.
	old bool
	// The number in the new version of the file, unless the file was deleted
	new   bool
	width int
}

// lineNumberColumnsOfHunk has to be called at the start of the hunk
func lineNumberColumnsOfHunk(hunk *hunk) lineNumberColumns {
	lastLine := hunk.newLine + hunk.newLinesLeft
	for i, oldLine := range hunk.oldLines {
		lastLine = max(lastLine, oldLine+hunk.oldLinesLeft[i])
	}
	return lineNumberColumns{
		old:   len(hunk.oldLines) == 1 && hunk.oldLines[0] != 0,
		new:   hunk.newLine != 0,
		width: max(minLineNumberWidth, len(strconv.Itoa(lastLine-1))),
	}
}

// totalWidth is the width of the columns including the space after each of them
func (self lineNumberColumns) totalWidth() int {
	return (self.width + 1) * (lo.Ternary(self.old, 1, 0) + lo.Ternary(self.new, 1, 0))
}

// lineNumbers returns the line numbers to put in front of a row. A number is 0 if the
// row shows nothing of that version of the file. They are links that open the file in
// the editor at lineToEdit.
func (self *renderer) lineNumbers(oldLine int, newLine int, lineToEdit int) string {
	columns := self.hunk.lineNumberColumns
	if !columns.old && !columns.new {
		return ""
	}

	result := ""
	if columns.old {
		result += self.lineNumber(oldLine, lineToEdit)
	}
	if columns.new {
		result += self.lineNumber(newLine, lineToEdit)
	}
	// If the line wraps, it continues below the code instead of below the numbers
	return styled(result, self.palette.faint) + gocui.WrapIndentMark
}

// lineNumber returns what to show in one of the columns, including the space after it
func (self *renderer) lineNumber(number int, lineToEdit int) string {
	columns := self.hunk.lineNumberColumns
	if number == 0 {
		return strings.Repeat(" ", columns.width+1)
	}
	text := strconv.Itoa(number)
	padding := strings.Repeat(" ", columns.width-len(text))
	if columns.new {
		// The editor shows the new version of the file, so this is the line to go to
		// for a deleted line too
		text = editLink(text, self.path, lineToEdit)
	}
	return padding + text + " "
}
