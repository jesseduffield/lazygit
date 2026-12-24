package diff_renderer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// combinedDiffPath returns the path of the file whose section the given line opens
// in a combined diff, and "" for every other line. The line has the path only once,
// and without a prefix.
func combinedDiffPath(line string) string {
	for _, prefix := range []string{"diff --cc ", "diff --combined "} {
		if field, ok := strings.CutPrefix(line, prefix); ok {
			path, _ := patch.UnquoteDiffPath(field)
			return path
		}
	}
	return ""
}

var fileHeaderLinePrefixes = []string{
	"old mode ", "new mode ", "mode ", "deleted file mode ", "new file mode ",
	"copy from ", "copy to ", "rename from ", "rename to ",
	"similarity index ", "dissimilarity index ", "index ",
	"--- ", "+++ ", "Binary files ",
}

// isFileHeaderLine reports whether a line that comes after the one that opens the
// section of a file belongs to the file's header too
func isFileHeaderLine(line string) bool {
	return lo.SomeBy(fileHeaderLinePrefixes, func(prefix string) bool {
		return strings.HasPrefix(line, prefix)
	})
}

// writeFileHeader shows the header of a file in a single row, and makes the file
// the current one.
func (self *renderer) writeFileHeader() {
	lines := self.headerLines
	self.headerLines = nil

	field := func(prefix string) string {
		for _, line := range lines {
			if value, ok := strings.CutPrefix(line, prefix); ok {
				return value
			}
		}
		return ""
	}
	pathField := func(prefix string) string {
		path, _ := patch.UnquoteDiffPath(field(prefix))
		return path
	}

	self.path = combinedDiffPath(lines[0])
	if self.path == "" {
		self.path = patch.PathFromDiffHeader(lines)
	}

	tr := self.options.Tr
	var notes []string
	if copiedFrom := pathField("copy from "); copiedFrom != "" {
		notes = append(notes, utils.ResolvePlaceholderString(tr.DiffHeaderCopiedFile, map[string]string{"path": copiedFrom}))
	}
	if field("new file mode ") != "" {
		notes = append(notes, tr.DiffHeaderNewFile)
	}
	isDeleted := field("deleted file mode ") != ""
	if isDeleted {
		notes = append(notes, tr.DiffHeaderDeletedFile)
	}
	if oldMode, newMode := field("old mode "), field("new mode "); oldMode != "" && newMode != "" {
		notes = append(notes, utils.ResolvePlaceholderString(tr.DiffHeaderModeChange,
			map[string]string{"oldMode": oldMode, "newMode": newMode}))
	}
	if field("Binary files ") != "" {
		notes = append(notes, tr.DiffHeaderBinaryFile)
	}

	title := styled(self.path, self.palette.fileHeader)
	if !isDeleted {
		title = editLink(title, self.path, 0)
	}
	if renamedFrom := pathField("rename from "); renamedFrom != "" {
		title = styled(renamedFrom+" → ", self.palette.fileHeaderNote) + title
	}
	self.writeFileHeaderRow(title, strings.Join(notes, ", "))
}

// writeSubmoduleHeader shows the line that git writes for a submodule as the header
// of a file. The commits that git lists below it are left as they are.
func (self *renderer) writeSubmoduleHeader(line string) {
	self.path = patch.SubmodulePath(line)
	note := strings.TrimSuffix(strings.TrimPrefix(line, "Submodule "+self.path+" "), ":")
	self.writeFileHeaderRow(styled(self.path, self.palette.fileHeader), note)
	self.path = ""
}

// writeFileHeaderRow shows a title and a note, with a rule after them that goes to
// the edge of the view
func (self *renderer) writeFileHeaderRow(title string, note string) {
	self.separateFromPrevious()
	row := self.record(fileHeaderRecord, "", "") + title
	if note != "" {
		row += styled(" "+note, self.palette.fileHeaderNote)
	}
	if width := self.columnsLeftAfter(row) - 1; width > 0 {
		row += " " + styled(strings.Repeat("─", width), self.palette.fileHeaderRule)
	}
	self.writeRow(row, false)
}

// columnsLeftAfter returns how many columns are left between the end of a row and
// the edge of the view. If the view wraps the row, this is about the last line of it.
func (self *renderer) columnsLeftAfter(row string) int {
	lines, _, _ := utils.WrapViewLinesToWidth(self.options.WrapLines, false, row, self.options.Width, 0)
	return self.options.Width - utils.WidthIgnoringEscapeSequences(lines[len(lines)-1])
}

// writeHunkHeader shows where a hunk is: the file, the number of its first line, and
// the function that git says it is in. The file is there because its own header may
// be far above.
func (self *renderer) writeHunkHeader(newLine int, function string) {
	lineNumber := strconv.Itoa(newLine)
	row := self.record(hunkHeaderRecord, lineNumber, "") +
		editLink(styled(self.path+"@"+lineNumber, self.palette.hunkHeader), self.path, newLine)
	if function != "" {
		row += styled(": "+function, self.palette.hunkHeaderNote)
	}
	self.writeRow(row, false)
}

// editLink makes text a link that opens a file in the editor, at the given line
// unless that is 0
func editLink(text string, path string, line int) string {
	url := "lazygit-edit://" + path
	if line > 0 {
		url = fmt.Sprintf("%s:%d", url, line)
	}
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, text)
}
