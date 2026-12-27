package diff_renderer

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// minSimilarityPercent is how similar a deleted and an added line have to be for
// the added line to count as a changed version of the deleted one. It is the share
// of their characters, not counting whitespace, that is in words that the two
// lines have in common.
const minSimilarityPercent = 40

// maxLinePairs is how many pairs of a deleted and an added line pairLines
// compares at most. In a block with more of them, it compares each line only
// with those at about the same place in the block.
const maxLinePairs = 250_000

// span is a range of bytes of a line
type span struct {
	start, end int
}

// comparison is what we have found out about the lines of a block of changes
type comparison struct {
	// For each deleted line, the index of the added line that is the changed version of
	// it, or -1
	pairs []int
	// The parts to emphasize in each of the deleted and the added lines. There are none
	// for a line that isn't in a pair.
	inDeleted, inAdded [][]span
}

func newComparison(deletedCount, addedCount int) comparison {
	return comparison{
		pairs:     slices.Repeat([]int{-1}, deletedCount),
		inDeleted: make([][]span, deletedCount),
		inAdded:   make([][]span, addedCount),
	}
}

// tokenizedLine is a line split into tokens. A token is a word, or a single
// character outside of one.
type tokenizedLine struct {
	text string
	// The IDs of the tokens. Tokens with the same text have the same ID.
	ids []int
	// Where each token ends in text
	ends []int
	// The IDs of the tokens that aren't whitespace, sorted
	sortedIDs []int
	// The number of characters that aren't whitespace
	length int
}

// lineComparer finds out which words changed between the deleted and the added
// lines of a block of changes.
type lineComparer struct {
	ids map[string]int
	// The number of characters of each token, by ID; 0 for whitespace
	lengths []int
}

func newLineComparer() *lineComparer {
	return &lineComparer{ids: map[string]int{}}
}

// compare finds out what changed between the deleted and the added lines of a block
func (self *lineComparer) compare(deleted, added []string) comparison {
	result := newComparison(len(deleted), len(added))
	if len(deleted) == 0 || len(added) == 0 {
		return result
	}

	deletedLines, addedLines := self.tokenizeAll(deleted), self.tokenizeAll(added)
	result.pairs = self.pairLines(deletedLines, addedLines)
	for i, j := range result.pairs {
		if j != -1 {
			result.inDeleted[i], result.inAdded[j] = self.changedSpans(deletedLines[i], addedLines[j])
		}
	}
	return result
}

func (self *lineComparer) tokenizeAll(lines []string) []tokenizedLine {
	result := make([]tokenizedLine, len(lines))
	for i, line := range lines {
		result[i] = self.tokenize(line)
	}
	return result
}

func (self *lineComparer) tokenize(text string) tokenizedLine {
	line := tokenizedLine{text: text}
	for pos := 0; pos < len(text); {
		end := pos + tokenLength(text[pos:])
		id := self.id(text[pos:end])
		line.ids = append(line.ids, id)
		line.ends = append(line.ends, end)
		if length := self.lengths[id]; length > 0 {
			line.sortedIDs = append(line.sortedIDs, id)
			line.length += length
		}
		pos = end
	}
	slices.Sort(line.sortedIDs)
	return line
}

func (self *lineComparer) id(token string) int {
	id, ok := self.ids[token]
	if !ok {
		id = len(self.lengths)
		self.ids[token] = id
		length := utf8.RuneCountInString(token)
		if firstRune, _ := utf8.DecodeRuneInString(token); unicode.IsSpace(firstRune) {
			length = 0
		}
		self.lengths = append(self.lengths, length)
	}
	return id
}

// tokenLength returns the length in bytes of the token at the start of text
func tokenLength(text string) int {
	length := 0
	for _, r := range text {
		if !isWordRune(r) {
			break
		}
		length += utf8.RuneLen(r)
	}
	if length > 0 {
		return length
	}
	if text[0] < utf8.RuneSelf {
		return 1
	}
	character, _, _, _ := uniseg.FirstGraphemeClusterInString(text, -1)
	return len(character)
}

func isWordRune(r rune) bool {
	return r != utf8.RuneError && (r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r))
}

// pairLines matches the deleted lines of a block up with the added ones that are
// changed versions of them. The result has the index of the added line for each
// deleted one, or -1.
//
// Pairs don't cross each other. Of all the ways to pair the lines, it takes the
// one where the lines of the pairs have the most in common. Taking the first line
// that is similar enough would be simpler, but in code, many lines are similar
// enough to their neighbors.
func (self *lineComparer) pairLines(deleted, added []tokenizedLine) []int {
	// How far from its place in the block a line is looked for
	reach := len(added)
	if len(deleted)*len(added) > maxLinePairs {
		reach = maxLinePairs / len(deleted) / 2
	}
	rowBounds := func(i int) (int, int) {
		center := i * len(added) / len(deleted)
		return max(0, center-reach), min(len(added), center+reach)
	}

	// The cells of a row are for the prefixes of added from low to high. They say
	// what the best pairs of these with a prefix of deleted are worth, and what
	// was done with the last line of the two prefixes.
	type step byte
	const (
		skipDeleted step = iota
		skipAdded
		pair
	)
	const unreachable = -1
	steps := make([][]step, len(deleted)+1)
	previous, current := make([]int, len(added)+1), make([]int, len(added)+1)

	for i := 1; i <= len(deleted); i++ {
		low, high := rowBounds(i)
		previousLow, previousHigh := rowBounds(i - 1)
		steps[i] = make([]step, high-low+1)
		for j := low; j <= high; j++ {
			best, bestStep := unreachable, skipDeleted
			if j <= previousHigh {
				best = previous[j]
			}
			if j > low && current[j-1] > best {
				best, bestStep = current[j-1], skipAdded
			}
			if j > previousLow && j-1 <= previousHigh {
				if value, ok := self.pairValue(deleted[i-1], added[j-1]); ok && previous[j-1]+value > best {
					best, bestStep = previous[j-1]+value, pair
				}
			}
			current[j], steps[i][j-low] = best, bestStep
		}
		previous, current = current, previous
	}

	pairs := make([]int, len(deleted))
	j := len(added)
	for i := len(deleted); i > 0; {
		low, _ := rowBounds(i)
		switch steps[i][j-low] {
		case skipDeleted:
			i--
			pairs[i] = -1
		case skipAdded:
			j--
		case pair:
			i--
			j--
			pairs[i] = j
		}
	}
	return pairs
}

// pairValue returns what pairing two lines is worth, or false if they are not
// similar enough for that. It goes by the words that are in both lines, wherever
// they are.
func (self *lineComparer) pairValue(a, b tokenizedLine) (value int, ok bool) {
	if _, ok := excessSimilarity(min(a.length, b.length), a, b); !ok {
		return 0, false
	}

	common := 0
	for i, j := 0, 0; i < len(a.sortedIDs) && j < len(b.sortedIDs); {
		switch idA, idB := a.sortedIDs[i], b.sortedIDs[j]; {
		case idA < idB:
			i++
		case idA > idB:
			j++
		default:
			common += self.lengths[idA]
			i++
			j++
		}
	}

	value, ok = excessSimilarity(common, a, b)
	// Lines that have just enough in common are still worth pairing
	return value + 1, ok
}

// excessSimilarity returns by how much two lines that have the given number of
// characters in common exceed what minSimilarityPercent asks for, in hundredths of a
// character. ok is false if they don't have enough in common.
func excessSimilarity(common int, a, b tokenizedLine) (excess int, ok bool) {
	excess = 100*2*common - minSimilarityPercent*(a.length+b.length)
	return excess, excess >= 0
}

// changedSpans returns the parts of two paired lines that differ. It has none if
// too little is left of the first line, once the order of the words counts.
func (self *lineComparer) changedSpans(a, b tokenizedLine) (inA, inB []span) {
	runs := align(a.ids, b.ids)

	common := 0
	for _, run := range runs {
		if run.equal {
			for _, id := range a.ids[run.aStart:run.aEnd] {
				common += self.lengths[id]
			}
		}
	}
	if _, ok := excessSimilarity(common, a, b); !ok {
		return nil, nil
	}

	changed := func(i int) bool {
		// Whitespace between two changed words doesn't split the change up
		return !runs[i].equal || (i > 0 && i < len(runs)-1 &&
			runs[i-1].aStart < runs[i-1].aEnd && runs[i-1].bStart < runs[i-1].bEnd &&
			!slices.ContainsFunc(a.ids[runs[i].aStart:runs[i].aEnd], func(id int) bool { return self.lengths[id] > 0 }))
	}
	for i, run := range runs {
		if changed(i) {
			inA = appendSpan(inA, a.spanOfTokens(run.aStart, run.aEnd))
			inB = appendSpan(inB, b.spanOfTokens(run.bStart, run.bEnd))
		}
	}
	return inA, inB
}

func (self tokenizedLine) spanOfTokens(start, end int) span {
	offset := func(token int) int {
		if token == 0 {
			return 0
		}
		return self.ends[token-1]
	}
	return span{offset(start), offset(end)}
}

// appendSpan adds a span that starts at or after the end of the last one
func appendSpan(spans []span, s span) []span {
	if s.start == s.end {
		return spans
	}
	if len(spans) > 0 && spans[len(spans)-1].end == s.start {
		spans[len(spans)-1].end = s.end
		return spans
	}
	return append(spans, s)
}
