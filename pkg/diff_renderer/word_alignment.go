package diff_renderer

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/samber/lo"
)

// minSimilarityAcrossLines is how similar the deleted and the added text of a change have
// to be for words to be matched up with words in other lines, in percent. This is meant
// for text that has different line breaks now. It is higher than minSimilarityPercent
// because the more text there is, the more words are the same by coincidence.
const minSimilarityAcrossLines = 60

// operatorCharacters are the punctuation characters that form a single word if they follow
// each other. For example, it is easier to read that == was replaced with != than that
// the first of two characters was.
const operatorCharacters = "=!<>&|+-*%^:~"

// wordOfBlock is a word in the deleted or the added lines of a block. Punctuation
// characters are words, too; whitespace isn't.
type wordOfBlock struct {
	line int
	span span
}

func wordsOfBlock(lines []contentLine) []wordOfBlock {
	var words []wordOfBlock
	for i, line := range lines {
		for pos := 0; pos < len(line.text); {
			rest := line.text[pos:]
			operatorLength := len(rest) - len(strings.TrimLeft(rest, operatorCharacters))
			end := pos + max(operatorLength, tokenLength(rest))
			if r, _ := utf8.DecodeRuneInString(rest); !unicode.IsSpace(r) {
				words = append(words, wordOfBlock{line: i, span: span{pos, end}})
			}
			pos = end
		}
	}
	return words
}

// wordRange is a range of consecutive words of a wordSequence
type wordRange struct {
	start, end int
}

// wordSequence is all the words of the deleted or the added lines of a block
type wordSequence struct {
	lines []contentLine
	words []wordOfBlock
}

// text returns the text from the first to the last word of a range that is within a line
func (self wordSequence) text(r wordRange) string {
	first, last := self.words[r.start], self.words[r.end-1]
	return self.lines[first.line].text[first.span.start:last.span.end]
}

// split splits a range before each word that isStart returns true for
func (self wordSequence) split(r wordRange, isStart func(previous, word wordOfBlock) bool) []wordRange {
	var result []wordRange
	start := r.start
	for i := r.start + 1; i < r.end; i++ {
		if isStart(self.words[i-1], self.words[i]) {
			result = append(result, wordRange{start, i})
			start = i
		}
	}
	if start < r.end {
		result = append(result, wordRange{start, r.end})
	}
	return result
}

func (self wordSequence) splitAtLineBreaks(r wordRange) []wordRange {
	return self.split(r, func(previous, word wordOfBlock) bool { return word.line != previous.line })
}

func (self wordSequence) splitAtWhitespace(r wordRange) []wordRange {
	return self.split(r, func(previous, word wordOfBlock) bool {
		return word.line != previous.line || word.span.start != previous.span.end
	})
}

// wordAligner finds out which words changed between the deleted and the added lines of a
// block.
//
// In code, many words and punctuation characters occur all over the place. If we compared
// all the words of a block at once, we would match up many of them in lines that have
// nothing to do with each other, and the result would be hard to read. So we compare what
// is between whitespace first. We look at the single words only where that changed, and
// only if enough of the text is still there.
type wordAligner struct {
	deleted, added wordSequence
	comparer       *lineComparer
	// For each of the deleted words, the index of the added word that it is matched up
	// with, or -1
	matches []int
}

func alignWords(deleted, added wordSequence) []alignedRun {
	aligner := &wordAligner{
		deleted:  deleted,
		added:    added,
		comparer: newLineComparer(),
		matches:  slices.Repeat([]int{-1}, len(deleted.words)),
	}

	deletedParts := deleted.splitAtWhitespace(wordRange{0, len(deleted.words)})
	addedParts := added.splitAtWhitespace(wordRange{0, len(added.words)})
	ids := func(sequence wordSequence, parts []wordRange) []int {
		return lo.Map(parts, func(part wordRange, _ int) int { return aligner.comparer.id(sequence.text(part)) })
	}
	for _, run := range align(ids(deleted, deletedParts), ids(added, addedParts)) {
		if run.aStart == run.aEnd || run.bStart == run.bEnd {
			continue
		}
		deletedRange := wordRange{deletedParts[run.aStart].start, deletedParts[run.aEnd-1].end}
		addedRange := wordRange{addedParts[run.bStart].start, addedParts[run.bEnd-1].end}
		if run.equal {
			aligner.match(deletedRange, addedRange)
		} else {
			aligner.compareChange(deletedRange, addedRange)
		}
	}

	return aligner.runs()
}

// match matches up two ranges that have the same words
func (self *wordAligner) match(deleted, added wordRange) {
	for i := range deleted.end - deleted.start {
		self.matches[deleted.start+i] = added.start + i
	}
}

// compareChange matches up the words that are still there in a part of the block that
// changed
func (self *wordAligner) compareChange(deleted, added wordRange) {
	if self.matchIfSimilar(deleted, added, minSimilarityAcrossLines) {
		return
	}

	deletedLines, addedLines := self.deleted.splitAtLineBreaks(deleted), self.added.splitAtLineBreaks(added)
	tokenizeAll := func(sequence wordSequence, lines []wordRange) []tokenizedLine {
		return lo.Map(lines, func(line wordRange, _ int) tokenizedLine { return self.tokenize(sequence, line) })
	}
	pairs := self.comparer.pairLines(tokenizeAll(self.deleted, deletedLines), tokenizeAll(self.added, addedLines))
	for i, j := range pairs {
		if j != -1 {
			self.matchIfSimilar(deletedLines[i], addedLines[j], minSimilarityPercent)
		}
	}
}

// matchIfSimilar matches up the words that two ranges have in common, if these are at least
// minPercent of the text. It returns whether they are.
func (self *wordAligner) matchIfSimilar(deleted, added wordRange, minPercent int) bool {
	deletedTokens, addedTokens := self.tokenize(self.deleted, deleted), self.tokenize(self.added, added)
	runs := lo.Filter(align(deletedTokens.ids, addedTokens.ids), func(run alignedRun, _ int) bool { return run.equal })

	common := lo.SumBy(runs, func(run alignedRun) int {
		return self.tokenize(self.deleted, wordRange{deleted.start + run.aStart, deleted.start + run.aEnd}).length
	})
	if common == 0 || 100*2*common < minPercent*(deletedTokens.length+addedTokens.length) {
		return false
	}

	for _, run := range runs {
		self.match(
			wordRange{deleted.start + run.aStart, deleted.start + run.aEnd},
			wordRange{added.start + run.bStart, added.start + run.bEnd})
	}
	return true
}

// tokenize returns a range of words in the form that a lineComparer works with. Punctuation
// is left out of what makes two lines similar, because all lines of code have some.
func (self *wordAligner) tokenize(sequence wordSequence, r wordRange) tokenizedLine {
	result := tokenizedLine{}
	for i := r.start; i < r.end; i++ {
		text := sequence.text(wordRange{i, i + 1})
		id := self.comparer.id(text)
		result.ids = append(result.ids, id)
		if firstRune, _ := utf8.DecodeRuneInString(text); isWordRune(firstRune) {
			result.sortedIDs = append(result.sortedIDs, id)
			result.length += self.comparer.lengths[id]
		}
	}
	slices.Sort(result.sortedIDs)
	return result
}

// runs returns the matches in the form that align returns
func (self *wordAligner) runs() []alignedRun {
	var runs []alignedRun
	for i, j := 0, 0; i < len(self.matches) || j < len(self.added.words); {
		run := alignedRun{aStart: i, bStart: j}
		if i < len(self.matches) && self.matches[i] == j {
			run.equal = true
			for i < len(self.matches) && self.matches[i] == j {
				i++
				j++
			}
		} else {
			for i < len(self.matches) && self.matches[i] == -1 {
				i++
			}
			j = len(self.added.words)
			if i < len(self.matches) {
				j = self.matches[i]
			}
		}
		run.aEnd, run.bEnd = i, j
		runs = append(runs, run)
	}
	return runs
}
