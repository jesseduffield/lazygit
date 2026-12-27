package diff_renderer

import (
	"slices"
	"strings"
	"unicode"

	"github.com/samber/lo"
)

// colorWordsRow is a row of a block of changes that is shown like git's --color-words
// does it. The block is shown as the text of the added lines, with the deleted words
// inserted where they used to be. As in git, only words count; changes in whitespace,
// which includes line breaks, aren't shown.
type colorWordsRow struct {
	segments []rowSegment
	// The deleted lines that end in this row and that have no segments anywhere,
	// because all of their words are still there. The row stands for them, too.
	withoutSegments []*contentLine
}

// rowSegment is a part of a deleted or an added line
type rowSegment struct {
	// This is contextLine for the words of an added line that didn't change
	shownAs lineKind
	line    *contentLine
	span    span
}

func (self rowSegment) text() string {
	return self.line.text[self.span.start:self.span.end]
}

// isLineBoundary returns whether the word at the given index is in a different line than
// the one before it. This is also true for the start and the end of the block.
func isLineBoundary(words []wordOfBlock, index int) bool {
	return index == 0 || index == len(words) || words[index-1].line != words[index].line
}

// colorWordsLayout arranges the lines of a block of changes in rows
type colorWordsLayout struct {
	deleted, added           []contentLine
	deletedWords, addedWords []wordOfBlock

	rows []colorWordsRow
	// Whether the last row is complete, so that the next segment starts a new one
	rowIsComplete bool
	// How much of the added lines is in the rows already
	addedLine, addedPos int
	// The first of the deleted lines that no row stands for yet
	nextDeletedLine int
}

// layOutColorWords arranges a block that has both deleted and added lines
func layOutColorWords(deleted, added []contentLine) *colorWordsLayout {
	layout := &colorWordsLayout{
		deleted:       slices.Clone(deleted),
		added:         added,
		deletedWords:  wordsOfBlock(deleted),
		addedWords:    wordsOfBlock(added),
		rowIsComplete: true,
	}

	runs := alignWords(
		wordSequence{lines: deleted, words: layout.deletedWords},
		wordSequence{lines: added, words: layout.addedWords})
	for _, run := range runs {
		if run.equal {
			layout.showUnchanged(run)
			continue
		}
		for i, part := range layout.splitAtLineBoundaries(run) {
			start, change, end := layout.splitOffCommonWords(part)
			layout.showUnchanged(start)
			layout.showChange(change, i > 0)
			layout.showUnchanged(end)
		}
	}

	layout.showAddedUpTo(len(added), 0, contextLine)
	layout.standForDeletedUpTo(len(deleted) - 1)
	return layout
}

// splitAtLineBoundaries splits the whole lines of a change off from the rest of it, so that
// they don't end up in the same row as a part of another line. For example, if the last word
// of a line was replaced and the next line was deleted, these are two parts. This is only
// possible if there is a line boundary in the change on both sides.
func (self *colorWordsLayout) splitAtLineBoundaries(run alignedRun) []alignedRun {
	boundaries := func(words []wordOfBlock, start, end int) (first int, last int, ok bool) {
		for first = start; !isLineBoundary(words, first); first++ {
			if first == end {
				return 0, 0, false
			}
		}
		for last = end; !isLineBoundary(words, last); last-- {
		}
		return first, last, true
	}
	aFirst, aLast, aOk := boundaries(self.deletedWords, run.aStart, run.aEnd)
	bFirst, bLast, bOk := boundaries(self.addedWords, run.bStart, run.bEnd)
	if !aOk || !bOk {
		return []alignedRun{run}
	}

	return lo.Filter([]alignedRun{
		{aStart: run.aStart, aEnd: aFirst, bStart: run.bStart, bEnd: bFirst},
		{aStart: aFirst, aEnd: aLast, bStart: bFirst, bEnd: bLast},
		{aStart: aLast, aEnd: run.aEnd, bStart: bLast, bEnd: run.bEnd},
	}, func(part alignedRun, _ int) bool { return part.aStart < part.aEnd || part.bStart < part.bEnd })
}

// splitOffCommonWords splits off the words that both sides of a change have in common at the
// start and at the end. For example, if the last argument of a call was replaced, the
// parenthesis after it is still the same. Whole lines stay whole.
func (self *colorWordsLayout) splitOffCommonWords(change alignedRun) (start, middle, end alignedRun) {
	middle = change
	if !self.startsLine(change) || !self.endsLine(change) {
		isSameWord := func(deletedIndex, addedIndex int) bool {
			deleted, added := self.deletedWords[deletedIndex], self.addedWords[addedIndex]
			return self.deleted[deleted.line].text[deleted.span.start:deleted.span.end] ==
				self.added[added.line].text[added.span.start:added.span.end]
		}
		hasBoth := func() bool { return middle.aStart < middle.aEnd && middle.bStart < middle.bEnd }
		for hasBoth() && isSameWord(middle.aStart, middle.bStart) {
			middle.aStart++
			middle.bStart++
		}
		for hasBoth() && isSameWord(middle.aEnd-1, middle.bEnd-1) {
			middle.aEnd--
			middle.bEnd--
		}
	}
	start = alignedRun{equal: true, aStart: change.aStart, aEnd: middle.aStart, bStart: change.bStart, bEnd: middle.bStart}
	end = alignedRun{equal: true, aStart: middle.aEnd, aEnd: change.aEnd, bStart: middle.bEnd, bEnd: change.bEnd}
	return start, middle, end
}

// startsLine returns whether a change starts at the start of a line on both sides
func (self *colorWordsLayout) startsLine(change alignedRun) bool {
	return isLineBoundary(self.deletedWords, change.aStart) && isLineBoundary(self.addedWords, change.bStart)
}

// endsLine returns whether a change ends at the end of a line on both sides
func (self *colorWordsLayout) endsLine(change alignedRun) bool {
	return isLineBoundary(self.deletedWords, change.aEnd) && isLineBoundary(self.addedWords, change.bEnd)
}

func (self *colorWordsLayout) showUnchanged(run alignedRun) {
	for i := range run.aEnd - run.aStart {
		word := self.addedWords[run.bStart+i]
		self.showAddedUpTo(word.line, word.span.end, contextLine)
		if isLineBoundary(self.deletedWords, run.aStart+i+1) {
			self.standForDeletedUpTo(self.deletedWords[run.aStart+i].line)
		}
	}
}

// showChange adds the deleted and the added words of a change. continuesChange says that
// it is one of the later parts of a change that was split; blank lines before it belong to
// the change then.
func (self *colorWordsLayout) showChange(change alignedRun, continuesChange bool) {
	hasDeleted, hasAdded := change.aStart < change.aEnd, change.bStart < change.bEnd

	if hasDeleted {
		first, last := self.deletedWords[change.aStart], self.deletedWords[change.aEnd-1]
		switch {
		case self.startsLine(change) && self.endsLine(change):
			if change.bStart > 0 {
				self.showAddedUpTo(self.addedWords[change.bStart-1].line+1, 0, contextLine)
			}
			if continuesChange {
				first.line = self.nextDeletedLine
			}
			first.span.start, last.span.end = 0, len(self.deleted[last.line].text)
			self.showDeleted(first, last)
			self.rowIsComplete = true
		case hasAdded:
			word := self.addedWords[change.bStart]
			self.showAddedUpTo(word.line, word.span.start, contextLine)
			self.showDeleted(first, last)
		case self.startsLine(change):
			// The words are deleted from the start of a line that goes on. Show them after
			// its indentation, with the space that is between them and the next word.
			next := self.addedWords[change.bStart]
			self.showAddedUpTo(next.line, next.span.start, contextLine)
			last.span.end = self.deletedWords[change.aEnd].span.start
			self.showDeleted(first, last)
		default:
			if !isLineBoundary(self.deletedWords, change.aStart) {
				// Without the space before it, the first word would stick to the previous one
				first.span.start = self.deletedWords[change.aStart-1].span.end
			}
			self.showDeleted(first, last)
		}
	}

	if hasAdded {
		first, last := self.addedWords[change.bStart], self.addedWords[change.bEnd-1]
		self.showAddedUpTo(first.line, first.span.start, lo.Ternary(continuesChange, addedLine, contextLine))
		self.showAddedUpTo(last.line, last.span.end, addedLine)
	}
}

func (self *colorWordsLayout) addSegment(segment rowSegment) {
	if self.rowIsComplete {
		self.rows = append(self.rows, colorWordsRow{})
		self.rowIsComplete = false
	}

	row := &self.rows[len(self.rows)-1]
	if len(row.segments) > 0 {
		last := &row.segments[len(row.segments)-1]
		if last.line == segment.line && last.shownAs == segment.shownAs && last.span.end == segment.span.start {
			last.span.end = segment.span.end
			return
		}
	}
	row.segments = append(row.segments, segment)
}

// showAddedUpTo adds what comes next in the added lines, up to a position in one of them.
// The line can be the one after the last, to add all that is left.
func (self *colorWordsLayout) showAddedUpTo(line int, pos int, shownAs lineKind) {
	for self.addedLine < line {
		end := len(self.added[self.addedLine].text)
		// An empty line has nothing to show, but it needs a row
		if self.addedPos < end || end == 0 {
			self.addSegment(rowSegment{shownAs, &self.added[self.addedLine], span{self.addedPos, end}})
		}
		self.rowIsComplete = true
		self.addedLine++
		self.addedPos = 0
	}
	if self.addedPos < pos {
		self.addSegment(rowSegment{shownAs, &self.added[self.addedLine], span{self.addedPos, pos}})
		self.addedPos = pos
	}
}

// showDeleted adds the text of the deleted lines from the first to the last of the given
// words
func (self *colorWordsLayout) showDeleted(first, last wordOfBlock) {
	for i := first.line; i <= last.line; i++ {
		line := self.deletedLineHere(i)
		start, end := 0, len(line.text)
		if i == first.line {
			start = first.span.start
		} else {
			self.rowIsComplete = true
		}
		if i == last.line {
			end = last.span.end
		}
		self.addSegment(rowSegment{deletedLine, line, span{start, end}})
		self.standForDeletedUpTo(i - 1)
		self.nextDeletedLine = max(self.nextDeletedLine, i+1)
	}
}

// standForDeletedUpTo makes the last row stand for the deleted lines up to the given one,
// except for those that an earlier row stands for already
func (self *colorWordsLayout) standForDeletedUpTo(line int) {
	row := &self.rows[len(self.rows)-1]
	for ; self.nextDeletedLine <= line; self.nextDeletedLine++ {
		row.withoutSegments = append(row.withoutSegments, self.deletedLineHere(self.nextDeletedLine))
	}
}

// deletedLineHere returns a deleted line with its position in the new version of the file
// set to where we are in the added lines
func (self *colorWordsLayout) deletedLineHere(index int) *contentLine {
	line := &self.deleted[index]
	line.newLine = self.added[0].newLine + self.addedLine
	return line
}

// wholeLine returns the line that the row shows if this is a deleted or an added line that
// has nothing in common with the lines on the other side
func (self colorWordsRow) wholeLine() (*contentLine, bool) {
	line := self.segments[0].line
	isOnlyLine := lo.EveryBy(self.segments, func(segment rowSegment) bool { return segment.line == line })
	changed, hasChange := lo.Find(self.segments, func(segment rowSegment) bool { return segment.shownAs != contextLine })
	isBlank := func(text string) bool { return strings.TrimSpace(text) == "" }
	return line, isOnlyLine && hasChange &&
		isBlank(line.text[:changed.span.start]) && isBlank(line.text[changed.span.end:])
}

func (self *renderer) writeColorWords(layout *colorWordsLayout) {
	for _, row := range layout.rows {
		self.writeColorWordsRow(row)
	}
}

func (self *renderer) writeColorWordsRow(row colorWordsRow) {
	var text strings.Builder
	oldLine, newLine := 0, 0
	for _, line := range row.withoutSegments {
		text.WriteString(self.recordOfLine(*line))
		oldLine = lo.CoalesceOrEmpty(oldLine, line.oldLine)
	}

	if line, ok := row.wholeLine(); ok {
		self.output.WriteString(text.String())
		self.writeContentLine(*line, nil)
		return
	}

	for _, segment := range row.segments {
		if segment.line.kind == deletedLine {
			oldLine = lo.CoalesceOrEmpty(oldLine, segment.line.oldLine)
		} else {
			newLine = segment.line.newLine
		}
	}

	tabs := tabExpander{tabWidth: self.options.TabWidth}
	for i, segment := range row.segments {
		if i == 0 || segment.line != row.segments[i-1].line {
			text.WriteString(self.recordOfLine(*segment.line))
		}
		if i == 0 {
			text.WriteString(self.lineNumbers(oldLine, newLine, segment.line.newLine))
		}
		segmentText := segment.text()
		if segment.span.start == 0 {
			// Don't draw the indentation as a part of the words after it
			withoutIndentation := strings.TrimLeftFunc(segmentText, unicode.IsSpace)
			text.WriteString(tabs.expand(strings.TrimSuffix(segmentText, withoutIndentation)))
			segmentText = withoutIndentation
		}
		text.WriteString(styled(tabs.expand(segmentText), self.styleOfSegment(segment)))
	}
	self.writeRow(text.String(), false)
}

func (self *renderer) styleOfSegment(segment rowSegment) style {
	switch segment.shownAs {
	case deletedLine:
		return self.palette.deleted.normal
	case addedLine:
		return self.palette.added.normal
	default:
		return ""
	}
}
