package diff_renderer

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// maxBlockLines is how many deleted lines, or added lines after them, we keep back
// at most to compare them. If there are more, they are shown without comparing
// them, so that the first screenful of the diff doesn't have to wait for them.
const maxBlockLines = 5000

type lineKind int

const (
	contextLine lineKind = iota
	deletedLine
	addedLine
)

// contentLine is a line of a file in a diff
type contentLine struct {
	kind lineKind
	// What the line is shown as. This differs from kind in a conflict, where the
	// lines of one version of the file are shown as a diff against another one.
	shownAs lineKind
	// The columns with the + and - signs. They are only shown for a combined diff,
	// where they say which of the parents a line comes from.
	signs            string
	text             string
	whitespaceErrors []span
	move             moveInfo
	// For a deleted line, newLine is where it would be in the new version
	oldLine, newLine int
	// Whether git's note about a missing newline at the end of the file follows it
	noNewlineNote string
}

// hunk keeps track of where we are in a hunk
type hunk struct {
	// The number of the next line, for each parent. There is more than one in a
	// combined diff.
	oldLines []int
	newLine  int
	// How many lines of the hunk are still to come
	oldLinesLeft []int
	newLinesLeft int

	lineNumberColumns lineNumberColumns
	// Whether the two versions of the file are shown next to each other
	sideBySide bool
	// The kind of the last line that we have seen
	lastLineKind lineKind
}

// isWholeFile returns whether the file doesn't exist on one of the two sides. It has
// to be asked at the start of the hunk.
func (self *hunk) isWholeFile() bool {
	return self.newLine == 0 || (len(self.oldLines) == 1 && self.oldLines[0] == 0)
}

func (self *hunk) done() bool {
	return self.newLinesLeft <= 0 && lo.EveryBy(self.oldLinesLeft, func(n int) bool { return n <= 0 })
}

type renderer struct {
	output  *bytes.Buffer
	options Options
	palette palette

	// The lines of the file header we are in; nil if we aren't in one
	headerLines []string
	// The path of the current file
	path string
	// nil if we aren't in a hunk
	hunk *hunk
	// The lines of the current block of changes that we haven't shown yet
	deleted, added []contentLine
	// Whether the current block turned out to be too long to compare its lines
	blockTooLong bool
	// The conflict we are in, if any
	conflict *conflict

	wroteAnything    bool
	lastLineWasBlank bool
}

func newRenderer(output *bytes.Buffer, options Options) *renderer {
	return &renderer{
		output:  output,
		options: options,
		palette: newPalette(options.LightBackground, options.BackgroundColor, options.Colors),
	}
}

// addLine takes the next line of git's output, without the newline
func (self *renderer) addLine(rawLine string) {
	line, whitespaceErrors := stripColors(rawLine)

	if self.headerLines != nil {
		if isFileHeaderLine(line) {
			self.headerLines = append(self.headerLines, line)
			return
		}
		self.writeFileHeader()
	}

	if self.hunk != nil {
		if strings.HasPrefix(line, `\ `) {
			self.addNoNewlineNote(line)
			return
		}
		if !self.hunk.done() && self.addHunkLine(rawLine, line, whitespaceErrors) {
			return
		}
		if self.hunk.done() {
			self.finishHunk()
		}
	}

	switch {
	case strings.HasPrefix(line, patch.DiffFilePrefix), combinedDiffPath(line) != "":
		self.headerLines = []string{line}
	case self.path != "" && strings.HasPrefix(line, "@@"):
		self.startHunk(line)
	case patch.SubmodulePath(line) != "":
		self.path = ""
		self.writeSubmoduleHeader(line)
	default:
		if line == "" {
			// The next commit of a log, for example, isn't part of the last file
			self.path = ""
		}
		// Whatever comes before, between and after the diffs of the files, such as
		// the commit message, is shown as git shows it
		self.writeRow(rawLine, line == "")
	}
}

// finish shows what we have kept back at the end of the output
func (self *renderer) finish() {
	if self.headerLines != nil {
		self.writeFileHeader()
	}
	self.finishHunk()
}

var hunkHeaderPattern = regexp.MustCompile(`^(@@+)((?: -\d+(?:,\d+)?)+) \+(\d+)(?:,(\d+))? @@+ ?(.*)$`)

func (self *renderer) startHunk(line string) {
	match := hunkHeaderPattern.FindStringSubmatch(line)
	if match == nil {
		self.writeRow(line, false)
		return
	}

	hunk := &hunk{newLine: atoi(match[3]), newLinesLeft: 1}
	if match[4] != "" {
		hunk.newLinesLeft = atoi(match[4])
	}
	for oldRange := range strings.FieldsSeq(match[2]) {
		start, count, hasCount := strings.Cut(strings.TrimPrefix(oldRange, "-"), ",")
		hunk.oldLines = append(hunk.oldLines, atoi(start))
		hunk.oldLinesLeft = append(hunk.oldLinesLeft, lo.Ternary(hasCount, atoi(count), 1))
	}
	if self.options.LineNumbers {
		hunk.lineNumberColumns = lineNumberColumnsOfHunk(hunk)
	}
	// If the file doesn't exist on one of the sides, that side would be empty. A combined
	// diff has more than two versions of the file.
	hunk.sideBySide = self.options.Layout == SideBySideLayout && len(hunk.oldLines) == 1 && !hunk.isWholeFile()
	self.hunk = hunk

	self.separateFromPrevious()
	// The header of a new or a deleted file is enough for its only hunk
	if !hunk.isWholeFile() {
		self.writeHunkHeader(hunk.newLine, match[5])
		self.writeRow("", true)
	}
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// addHunkLine adds a line of a hunk. It returns false if the line isn't one, which
// happens if git writes a warning in the middle of its output.
func (self *renderer) addHunkLine(rawLine string, line string, whitespaceErrors []span) bool {
	parentCount := len(self.hunk.oldLines)
	if line == "" && parentCount == 1 {
		// With diff.suppressBlankEmpty, git leaves the space of an empty context
		// line out
		line = " "
	}
	if len(line) < parentCount || strings.Trim(line[:parentCount], " +-") != "" {
		return false
	}

	content := contentLine{
		signs:   line[:parentCount],
		text:    strings.TrimSuffix(line[parentCount:], "\r"),
		move:    moveInfoOfLine(rawLine),
		newLine: self.hunk.newLine,
	}
	for _, s := range whitespaceErrors {
		start, end := s.start-parentCount, min(s.end-parentCount, len(content.text))
		if start >= 0 && start < end {
			content.whitespaceErrors = append(content.whitespaceErrors, span{start, end})
		}
	}

	isDeleted := strings.Contains(content.signs, "-")
	switch {
	case isDeleted:
		content.kind = deletedLine
	case strings.Contains(content.signs, "+"):
		content.kind = addedLine
	}
	content.shownAs = content.kind
	self.hunk.lastLineKind = content.kind
	for i, sign := range []byte(content.signs) {
		// A deleted line was in the parents that have a - for it, any other line
		// was in the ones that have a space
		if sign == '-' || (sign == ' ' && !isDeleted) {
			if content.oldLine == 0 {
				content.oldLine = self.hunk.oldLines[i]
			}
			self.hunk.oldLines[i]++
			self.hunk.oldLinesLeft[i]--
		}
	}
	if !isDeleted {
		self.hunk.newLine++
		self.hunk.newLinesLeft--
	}

	if !self.addConflictLine(content) {
		self.addContentLine(content)
	}
	return true
}

func (self *renderer) addContentLine(line contentLine) {
	switch line.kind {
	case contextLine:
		self.finishBlock()
		self.writeContentLine(line, nil)
	case deletedLine:
		if len(self.added) > 0 {
			self.finishBlock()
		}
		// A file that was deleted has nothing to compare its lines with
		if self.hunk.newLinesLeft == 0 && self.hunk.newLine == 0 {
			self.writeContentLine(line, nil)
			return
		}
		self.deleted = append(self.deleted, line)
		self.limitBlock(len(self.deleted))
	case addedLine:
		if len(self.deleted) == 0 {
			self.writeContentLine(line, nil)
			return
		}
		self.added = append(self.added, line)
		self.limitBlock(len(self.added))
	}
}

// limitBlock shows the lines of the current block without comparing them if there
// are too many of them
func (self *renderer) limitBlock(count int) {
	if count > maxBlockLines {
		self.blockTooLong = true
		self.writeBlock()
	}
}

func (self *renderer) finishBlock() {
	self.writeBlock()
	self.blockTooLong = false
}

func (self *renderer) finishHunk() {
	self.finishConflict()
	self.finishBlock()
	self.hunk = nil
}

func (self *renderer) addNoNewlineNote(note string) {
	switch {
	case len(self.added) > 0:
		self.added[len(self.added)-1].noNewlineNote = note
	case len(self.deleted) > 0:
		self.deleted[len(self.deleted)-1].noNewlineNote = note
	default:
		self.writeNoNewlineNote(note, self.hunk.lastLineKind)
	}
}

// writeBlock shows the lines of the current block of changes, with the words that
// changed emphasized
func (self *renderer) writeBlock() {
	switch {
	case len(self.deleted) == 0:
		// Added lines are kept back only if they come after deleted ones
		return
	case self.canShowBlockAsColorWords():
		self.writeColorWords(layOutColorWords(self.deleted, self.added))
	case self.hunk.sideBySide && !self.blockTooLong:
		self.writeBlockSideBySide()
	default:
		var changes comparison
		if !self.blockTooLong {
			changes = compareLines(self.deleted, self.added)
		}
		self.writeContentLines(self.deleted, changes.inDeleted)
		self.writeContentLines(self.added, changes.inAdded)
	}
	self.deleted, self.added = nil, nil
}

func (self *renderer) canShowBlockAsColorWords() bool {
	return self.options.Layout == ColorWordsLayout && !self.blockTooLong &&
		len(self.added) > 0 &&
		// In a combined diff, the signs say which of the parents a line comes from. A row
		// with the words of several lines has no place for them.
		len(self.hunk.oldLines) == 1
}

// compareLines compares the deleted and the added lines of a block. Moved lines are
// left out of the comparison. What they have to say is that nothing changed in them.
func compareLines(deleted, added []contentLine) comparison {
	result := newComparison(len(deleted), len(added))
	changed := func(lines []contentLine) (indices []int, texts []string) {
		for i, line := range lines {
			if !line.move.moved {
				indices = append(indices, i)
				texts = append(texts, line.text)
			}
		}
		return indices, texts
	}
	deletedIndices, deletedTexts := changed(deleted)
	addedIndices, addedTexts := changed(added)
	changes := newLineComparer().compare(deletedTexts, addedTexts)
	for i, j := range changes.pairs {
		if j != -1 {
			result.pairs[deletedIndices[i]] = addedIndices[j]
		}
	}
	for i, spans := range changes.inDeleted {
		result.inDeleted[deletedIndices[i]] = spans
	}
	for i, spans := range changes.inAdded {
		result.inAdded[addedIndices[i]] = spans
	}
	return result
}

func (self *renderer) writeContentLines(lines []contentLine, emphasized [][]span) {
	for i, line := range lines {
		var spans []span
		if i < len(emphasized) {
			spans = emphasized[i]
		}
		self.writeContentLine(line, spans)
	}
}

func (self *renderer) writeContentLine(line contentLine, emphasized []span) {
	if self.hunk.sideBySide {
		self.writeLineSideBySide(line)
	} else {
		self.writeLineUnified(line, emphasized)
	}
	if line.noNewlineNote != "" {
		self.writeNoNewlineNote(line.noNewlineNote, line.kind)
	}
}

func (self *renderer) writeLineUnified(line contentLine, emphasized []span) {
	var row strings.Builder
	row.WriteString(self.recordOfLine(line))

	normalStyle, _ := self.stylesOfLine(line)
	row.WriteString(self.lineNumbers(line.oldLine, lo.Ternary(line.kind != deletedLine, line.newLine, 0), line.newLine))
	if len(self.hunk.oldLines) > 1 {
		row.WriteString(styled(line.signs, normalStyle.with(self.palette.faint)))
	}

	for _, part := range self.styledCode(line, emphasized) {
		row.WriteString(styled(part.text, part.style))
	}

	if normalStyle != "" {
		row.WriteString(fillStyle(normalStyle))
	}
	self.writeRow(row.String(), false)
}

// styledText is a part of a row that has a style of its own
type styledText struct {
	text  string
	style style
}

// styledCode returns the text of a line, split up where the style changes, and with
// its tabs replaced with spaces
func (self *renderer) styledCode(line contentLine, emphasized []span) []styledText {
	normalStyle, emphasizedStyle := self.stylesOfLine(line)

	var parts []styledText
	pos := 0
	tabs := tabExpander{tabWidth: self.options.TabWidth}
	addUpTo := func(end int, s style) {
		if end > pos {
			parts = append(parts, styledText{tabs.expand(line.text[pos:end]), s})
			pos = end
		}
	}
	addWithEmphasis := func(end int) {
		for _, s := range emphasized {
			if s.end > pos && s.start < end {
				addUpTo(min(s.start, end), normalStyle)
				addUpTo(min(s.end, end), emphasizedStyle)
			}
		}
		addUpTo(end, normalStyle)
	}
	for _, s := range line.whitespaceErrors {
		addWithEmphasis(s.start)
		addUpTo(s.end, self.palette.whitespaceError)
	}
	addWithEmphasis(len(line.text))
	return parts
}

func (self *renderer) stylesOfLine(line contentLine) (normal, emphasized style) {
	var styles changeStyles
	switch line.shownAs {
	case contextLine:
		return "", ""
	case deletedLine:
		styles = self.palette.deleted
	case addedLine:
		styles = self.palette.added
	}

	if line.move.moved {
		moved := lo.Ternary(line.move.alternative, styles.movedAlternative, styles.moved)
		if line.move.dimmed {
			moved = moved.with(dim)
		}
		return moved, moved
	}
	return styles.normal, styles.emphasized
}

// writeNoNewlineNote shows git's note about a missing newline below a line of the given
// kind
func (self *renderer) writeNoNewlineNote(note string, kind lineKind) {
	if self.hunk.sideBySide {
		self.writeCells(inColumnsOf(kind, self.cellOfNote(note), self.cellOfNote(note)))
		return
	}
	indentation := strings.Repeat(" ", self.hunk.lineNumberColumns.totalWidth())
	self.writeRow(indentation+styled(note, self.palette.faint), false)
}

func (self *renderer) writeRow(row string, isBlank bool) {
	self.output.WriteString(row)
	self.output.WriteByte('\n')
	self.wroteAnything = true
	self.lastLineWasBlank = isBlank
}

// separateFromPrevious writes a blank row, unless there is one already or we are at
// the top
func (self *renderer) separateFromPrevious() {
	if self.wroteAnything && !self.lastLineWasBlank {
		self.writeRow("", true)
	}
}

// tabExpander replaces the tabs in the code of a row, which it gets part by part
type tabExpander struct {
	tabWidth int
	// The column of the code where the next part starts
	column int
}

func (self *tabExpander) expand(part string) string {
	var text string
	text, self.column = expandTabs(part, self.column, self.tabWidth)
	return text
}

// expandTabs replaces the tabs in a part of a line with spaces. If we left this to the
// view, it would count the tab stops from its left edge, and not from the start of the
// code. The part starts at the given column of the code; expandTabs also returns the
// column where it ends.
func expandTabs(text string, column int, tabWidth int) (string, int) {
	if tabWidth < 1 {
		tabWidth = 4
	}

	var result strings.Builder
	for {
		beforeTab, afterTab, hasTab := strings.Cut(text, "\t")
		result.WriteString(beforeTab)
		column += utils.StringWidth(beforeTab)
		if !hasTab {
			return result.String(), column
		}

		spaces := tabWidth - column%tabWidth
		result.WriteString(strings.Repeat(" ", spaces))
		column += spaces
		text = afterTab
	}
}

func styled(text string, s style) string {
	if s == "" || text == "" {
		return text
	}
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", s, text)
}

// fillStyle returns what to put at the end of a row to extend the background to
// the edge of the view
func fillStyle(s style) string {
	return fmt.Sprintf("\x1b[%sm\x1b[K\x1b[0m", s)
}

// The types of an OSC 1717 record. This is how a diff renderer tells lazygit
// which line of the diff a row shows, see
// https://github.com/stefanhaller/diff-line-metadata-spec.
const (
	contextRecord    = "c"
	addedRecord      = "a"
	deletedRecord    = "d"
	fileHeaderRecord = "f"
	hunkHeaderRecord = "h"
)

func (self *renderer) record(recordType string, newLine string, oldLine string) string {
	return fmt.Sprintf("\x1b]1717;1;%s;%s;%s;%s\x1b\\", recordType, newLine, oldLine, self.path)
}

func (self *renderer) recordOfLine(line contentLine) string {
	newLine := strconv.Itoa(line.newLine)
	switch line.kind {
	case deletedLine:
		return self.record(deletedRecord, newLine, strconv.Itoa(line.oldLine))
	case addedLine:
		return self.record(addedRecord, newLine, "")
	default:
		return self.record(contextRecord, newLine, "")
	}
}
