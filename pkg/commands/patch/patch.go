package patch

import (
	"github.com/samber/lo"
)

type Patch struct {
	// header of the patch (split on newlines) e.g.
	// diff --git a/filename b/filename
	// index dcd3485..1ba5540 100644
	// --- a/filename
	// +++ b/filename
	header []string
	// hunks of the patch
	hunks []*Hunk
}

// Returns a new patch with the specified transformation applied (e.g.
// only selecting a subset of changes).
// Leaves the original patch unchanged.
func (self *Patch) Transform(opts TransformOpts) *Patch {
	return transform(self, opts)
}

// Returns the patch as a plain string
func (self *Patch) FormatPlain() string {
	return formatPlain(self)
}

// Returns a range of lines from the patch as a plain string (range is inclusive)
func (self *Patch) FormatRangePlain(startIdx int, endIdx int) string {
	return formatRangePlain(self, startIdx, endIdx)
}

// Returns the patch as a string with ANSI color codes for displaying in a view
func (self *Patch) FormatView(opts FormatViewOpts) string {
	return formatView(self, opts)
}

// Returns the lines of the patch
func (self *Patch) Lines() []*PatchLine {
	lines := make([]*PatchLine, 0, self.LineCount())
	for _, line := range self.header {
		lines = append(lines, &PatchLine{Content: line, Kind: PATCH_HEADER})
	}

	for _, hunk := range self.hunks {
		lines = hunk.appendLinesTo(lines)
	}

	return lines
}

// Returns the old-file starting line number of the hunk containing the given
// patch line index. Returns 0 if the line is not inside any hunk.
func (self *Patch) HunkOldStartForLine(idx int) int {
	hunkIdx := self.HunkContainingLine(idx)
	if hunkIdx == -1 {
		return 0
	}
	return self.hunks[hunkIdx].oldStart
}

// Returns the patch line index of the first line in the given hunk
func (self *Patch) HunkStartIdx(hunkIndex int) int {
	hunkIndex = lo.Clamp(hunkIndex, 0, len(self.hunks)-1)

	result := len(self.header)
	for i := range hunkIndex {
		result += self.hunks[i].lineCount()
	}
	return result
}

// Returns the patch line index of the last line in the given hunk
func (self *Patch) HunkEndIdx(hunkIndex int) int {
	hunkIndex = lo.Clamp(hunkIndex, 0, len(self.hunks)-1)

	return self.HunkStartIdx(hunkIndex) + self.hunks[hunkIndex].lineCount() - 1
}

// IsWellFormed reports whether every hunk's body matches the lengths declared in
// its header. A faithful unified diff always satisfies this; a rendering that
// restructured the diff body does not — a diff renderer that puts line numbers in
// a gutter, say, shifts the +/- marker off the start of each line, so every body
// line reads as context and the computed lengths no longer match the header. That
// makes this the test for whether a rendered diff can be parsed as a unified diff
// at all, rather than trusting a mis-parse. Only meaningful for patches produced
// by Parse, which is where the declared lengths come from.
func (self *Patch) IsWellFormed() bool {
	return self.isWellFormed(false)
}

// IsWellFormedSoFar is IsWellFormed for a patch parsed from a diff we have only the
// beginning of. Its last hunk holds the first lines of a body that hasn't all arrived,
// so every hunk but the last has to match its header exactly, as before, while the last
// one only has to fit within what its header declares.
//
// The check exists to tell a faithful rendering from a restructured one, and it still
// does that. A rendering that moves the +/- marker off the start of the line makes us
// read a change as context, and a context line counts towards both lengths, so such a
// hunk comes out longer than its header declares rather than shorter.
func (self *Patch) IsWellFormedSoFar() bool {
	return self.isWellFormed(true)
}

func (self *Patch) isWellFormed(lastHunkMayBeIncomplete bool) bool {
	for i, hunk := range self.hunks {
		if lastHunkMayBeIncomplete && i == len(self.hunks)-1 {
			return hunk.oldLength() <= hunk.declaredOldLength &&
				hunk.newLength() <= hunk.declaredNewLength
		}
		if hunk.oldLength() != hunk.declaredOldLength || hunk.newLength() != hunk.declaredNewLength {
			return false
		}
	}
	return true
}

func (self *Patch) ContainsChanges() bool {
	return lo.SomeBy(self.hunks, func(hunk *Hunk) bool {
		return hunk.containsChanges()
	})
}

// Takes a line index in the patch and returns the line number in the new file.
// If the line is a header line, returns 1.
// If the line is a hunk header line, returns the first file line number in that hunk.
// If the line is out of range below, returns the last file line number in the last hunk.
func (self *Patch) LineNumberOfLine(idx int) int {
	if idx < len(self.header) || len(self.hunks) == 0 {
		return 1
	}

	hunkIdx := self.HunkContainingLine(idx)
	// cursor out of range, return last file line number
	if hunkIdx == -1 {
		lastHunk := self.hunks[len(self.hunks)-1]
		return lastHunk.newStart + lastHunk.newLength() - 1
	}

	hunk := self.hunks[hunkIdx]
	hunkStartIdx := self.HunkStartIdx(hunkIdx)
	idxInHunk := idx - hunkStartIdx

	if idxInHunk == 0 {
		return hunk.newStart
	}

	lines := hunk.bodyLines[:idxInHunk-1]
	offset := nLinesWithKind(lines, []PatchLineKind{ADDITION, CONTEXT})
	return hunk.newStart + offset
}

// Takes a line index in the patch and returns the line number in the old file.
// This is the old-file counterpart of LineNumberOfLine; for a deletion it gives
// the line's position in the old file (additions get the position they sit at).
// If the line is a header line, returns 1.
// If the line is a hunk header line, returns the first old-file line number in that hunk.
// If the line is out of range below, returns the last old-file line number in the last hunk.
func (self *Patch) OldLineNumberOfLine(idx int) int {
	if idx < len(self.header) || len(self.hunks) == 0 {
		return 1
	}

	hunkIdx := self.HunkContainingLine(idx)
	// cursor out of range, return last file line number
	if hunkIdx == -1 {
		lastHunk := self.hunks[len(self.hunks)-1]
		return lastHunk.oldStart + lastHunk.oldLength() - 1
	}

	hunk := self.hunks[hunkIdx]
	hunkStartIdx := self.HunkStartIdx(hunkIdx)
	idxInHunk := idx - hunkStartIdx

	if idxInHunk == 0 {
		return hunk.oldStart
	}

	lines := hunk.bodyLines[:idxInHunk-1]
	offset := nLinesWithKind(lines, []PatchLineKind{DELETION, CONTEXT})
	return hunk.oldStart + offset
}

// LineNumbersOfLines returns what LineNumberOfLine and OldLineNumberOfLine return for
// each line of the patch. It numbers all of them in one pass, whereas calling those
// two for every line takes time quadratic in the length of a hunk.
func (self *Patch) LineNumbersOfLines() (newLineNumbers []int, oldLineNumbers []int) {
	newLineNumbers = make([]int, 0, self.LineCount())
	oldLineNumbers = make([]int, 0, self.LineCount())
	for range self.header {
		newLineNumbers = append(newLineNumbers, 1)
		oldLineNumbers = append(oldLineNumbers, 1)
	}
	for _, hunk := range self.hunks {
		newLineNumber, oldLineNumber := hunk.newStart, hunk.oldStart
		// The hunk's header line has the numbers of the hunk's first line.
		newLineNumbers = append(newLineNumbers, newLineNumber)
		oldLineNumbers = append(oldLineNumbers, oldLineNumber)
		for _, line := range hunk.bodyLines {
			newLineNumbers = append(newLineNumbers, newLineNumber)
			oldLineNumbers = append(oldLineNumbers, oldLineNumber)
			if line.Kind == ADDITION || line.Kind == CONTEXT {
				newLineNumber++
			}
			if line.Kind == DELETION || line.Kind == CONTEXT {
				oldLineNumber++
			}
		}
	}
	return newLineNumbers, oldLineNumbers
}

// Returns hunk index containing the line at the given patch line index
func (self *Patch) HunkContainingLine(idx int) int {
	for hunkIdx, hunk := range self.hunks {
		hunkStartIdx := self.HunkStartIdx(hunkIdx)
		if idx >= hunkStartIdx && idx < hunkStartIdx+hunk.lineCount() {
			return hunkIdx
		}
	}
	return -1
}

// Returns the patch line index of the next change (i.e. addition or deletion)
// that matches the same "included" state, given the includedLines. If you don't
// care about included states, pass nil for includedLines and false for included.
func (self *Patch) GetNextChangeIdxOfSameIncludedState(idx int, includedLines []int, included bool) (int, bool) {
	idx = lo.Clamp(idx, 0, self.LineCount()-1)

	lines := self.Lines()

	isMatch := func(i int, line *PatchLine) bool {
		sameIncludedState := lo.Contains(includedLines, i) == included
		return line.IsChange() && sameIncludedState
	}

	for i, line := range lines[idx:] {
		if isMatch(i+idx, line) {
			return i + idx, true
		}
	}

	// there are no changes from the cursor onwards so we'll instead
	// return the index of the last change
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if isMatch(i, line) {
			return i, true
		}
	}

	return 0, false
}

// Returns the patch line index of the next change (i.e. addition or deletion).
func (self *Patch) GetNextChangeIdx(idx int) int {
	result, _ := self.GetNextChangeIdxOfSameIncludedState(idx, nil, false)
	return result
}

// Returns the length of the patch in lines
func (self *Patch) LineCount() int {
	count := len(self.header)
	for _, hunk := range self.hunks {
		count += hunk.lineCount()
	}
	return count
}

// Returns the number of hunks of the patch
func (self *Patch) HunkCount() int {
	return len(self.hunks)
}

// Adjust the given line number (one-based) according to the current patch. The
// patch is supposed to be a diff of an old file state against the working
// directory; the line number is a line number in that old file, and the
// function returns the corresponding line number in the working directory file.
func (self *Patch) AdjustLineNumber(lineNumber int) int {
	adjustedLineNumber := lineNumber
	for _, hunk := range self.hunks {
		if hunk.oldStart >= lineNumber {
			break
		}

		if hunk.oldStart+hunk.oldLength() > lineNumber {
			return hunk.newStart
		}

		adjustedLineNumber += hunk.newLength() - hunk.oldLength()
	}

	return adjustedLineNumber
}

// OldLineNumber is the reverse of AdjustLineNumber: given the line number
// (one-based) of a line in the new file, it returns the one in the old file.
// Each hunk shifts the lines after it by the difference of the number of lines
// that it removes and adds. A line that the patch changes stands for a line that
// the change replaces: the one at the same place among the lines of the change,
// or the last of them if the change replaces fewer lines. ok is false for a line
// that the patch adds without replacing any. It reads the lines that a hunk
// removes and adds from the header of the hunk, so it only works for a patch
// without context lines. The patch must come from Parse.
func (self *Patch) OldLineNumber(newLineNumber int) (oldLineNumber int, ok bool) {
	offset := 0
	for _, hunk := range self.hunks {
		if hunk.changesNewLine(newLineNumber) {
			if hunk.declaredOldLength == 0 {
				return 0, false
			}
			return hunk.oldStart + min(newLineNumber-hunk.newStart, hunk.declaredOldLength-1), true
		}

		// An empty range starts at the line before the place where the hunk
		// goes, so the line after the hunk is the one after that line
		newLineAfter := hunk.newStart + max(hunk.declaredNewLength, 1)
		oldLineAfter := hunk.oldStart + max(hunk.declaredOldLength, 1)
		if newLineNumber < newLineAfter {
			break
		}
		offset = oldLineAfter - newLineAfter
	}
	return newLineNumber + offset, true
}

// OldLinesOfLine returns the numbers (one-based) of the lines in the old file
// that a line in the new file stands for, given its number. A line that the
// patch doesn't change stands for the one that OldLineNumber returns. A line
// that the patch changes stands for the line most similar to it of those that
// its change replaces, if that line is similar enough (see mostSimilarLine).
// Otherwise there is no telling which of them it replaces, and it stands for
// all of them. A line that the patch adds without replacing any stands for
// none. Like OldLineNumber, it only works for a patch without context lines,
// which must come from Parse.
func (self *Patch) OldLinesOfLine(newLineNumber int) []int {
	hunk, found := lo.Find(self.hunks, func(hunk *Hunk) bool { return hunk.changesNewLine(newLineNumber) })
	if !found {
		oldLineNumber, _ := self.OldLineNumber(newLineNumber)
		return []int{oldLineNumber}
	}

	deleted := lo.FilterMap(hunk.bodyLines, func(line *PatchLine, _ int) (string, bool) {
		return line.Content[1:], line.IsDeletion()
	})
	added := lo.FilterMap(hunk.bodyLines, func(line *PatchLine, _ int) (string, bool) {
		return line.Content[1:], line.IsAddition()
	})
	if idx := newLineNumber - hunk.newStart; idx < len(added) {
		if similarIdx, ok := mostSimilarLine(added[idx], deleted); ok {
			return []int{hunk.oldStart + similarIdx}
		}
	}
	return lo.RangeFrom(hunk.oldStart, len(deleted))
}

// OldLineRange is OldLineNumber for the range of lines from newStart to newEnd
// in the new file, both included. If the range ends with the last line of a
// change, it covers all the lines that the change replaces. If the patch adds
// the first line of the range without replacing any, the range starts at the
// line of the old file after the added lines; if it adds the last line, the
// range ends at the line before them. ok is false if the patch adds all lines
// of the range. Like OldLineNumber, it only works for a patch without context
// lines, which must come from Parse.
func (self *Patch) OldLineRange(newStart int, newEnd int) (oldStart int, oldEnd int, ok bool) {
	hunkThatChanges := func(newLineNumber int) *Hunk {
		hunk, _ := lo.Find(self.hunks, func(hunk *Hunk) bool { return hunk.changesNewLine(newLineNumber) })
		return hunk
	}

	oldStart, ok = self.OldLineNumber(newStart)
	if !ok {
		// The old start of a hunk that only adds lines is the line before them
		oldStart = hunkThatChanges(newStart).oldStart + 1
	}

	oldEnd, ok = self.OldLineNumber(newEnd)
	if hunk := hunkThatChanges(newEnd); hunk != nil {
		if !ok {
			oldEnd = hunk.oldStart
		} else if newEnd == hunk.newStart+hunk.declaredNewLength-1 {
			oldEnd = hunk.oldStart + hunk.declaredOldLength - 1
		}
	}

	return oldStart, oldEnd, oldStart <= oldEnd
}

// LinesDeletedAfter returns the numbers of the lines of the old file that the
// patch deletes between the line of the new file with the given number and
// the one after it, without adding any lines there. For lines deleted at the
// start of the file, the number is 0. Like OldLineNumber, it only works for a
// patch without context lines, which must come from Parse.
func (self *Patch) LinesDeletedAfter(newLineNumber int) []int {
	hunk, found := lo.Find(self.hunks, func(hunk *Hunk) bool {
		return hunk.declaredNewLength == 0 && hunk.newStart == newLineNumber
	})
	if !found {
		return nil
	}
	return lo.RangeFrom(hunk.oldStart, hunk.declaredOldLength)
}

// ChangesLine reports whether the patch adds the line of the new file with the
// given number, as opposed to leaving it unchanged. Like OldLineNumber, it only
// works for a patch without context lines, which must come from Parse.
func (self *Patch) ChangesLine(newLineNumber int) bool {
	return lo.SomeBy(self.hunks, func(hunk *Hunk) bool { return hunk.changesNewLine(newLineNumber) })
}
