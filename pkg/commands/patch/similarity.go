package patch

import (
	"strings"
	"unicode/utf8"
)

// MinSimilarity is how similar two lines have to be for one of them to count as
// a changed version of the other (see Similarity)
const MinSimilarity = 0.6

// maxSimilarityLength is the number of characters at the start of a line that
// Similarity compares. Its time grows with the product of the lengths of the
// two lines.
const maxSimilarityLength = 500

// mostSimilarLine returns the index of the line of candidates that is most
// similar to line, if it is at least MinSimilarity similar to it. Of several
// that are equally similar, it returns the first.
func mostSimilarLine(line string, candidates []string) (int, bool) {
	bestIdx, bestSimilarity := -1, 0.0
	for idx, candidate := range candidates {
		if s := Similarity(line, candidate); s > bestSimilarity {
			bestIdx, bestSimilarity = idx, s
		}
	}
	return bestIdx, bestSimilarity >= MinSimilarity
}

// SimilarEnough returns how similar two lines are (see Similarity), and whether
// they are at least MinSimilarity similar. If they aren't, it returns 0, since
// lines whose lengths differ too much can't be, and it doesn't compare them.
func SimilarEnough(a string, b string) (float64, bool) {
	lengthA, lengthB := similarityLength(a), similarityLength(b)
	// Two lines have at most as many characters in common as the shorter one has
	if lengthA+lengthB > 0 && 2*float64(min(lengthA, lengthB))/float64(lengthA+lengthB) < MinSimilarity {
		return 0, false
	}
	similarity := Similarity(a, b)
	if similarity < MinSimilarity {
		return 0, false
	}
	return similarity, true
}

// similarityLength returns the number of characters of line that Similarity
// compares
func similarityLength(line string) int {
	return min(utf8.RuneCountInString(strings.TrimSpace(line)), maxSimilarityLength)
}

// Similarity returns how similar two lines are, from 0 for lines that have no
// character in common, to 1 for lines that are the same. It is twice the
// length of the longest common subsequence of their characters, divided by the
// sum of their lengths. Whitespace at the start and the end of the lines
// doesn't count, so that a line that is indented differently is still the
// same.
func Similarity(a string, b string) float64 {
	runesA := []rune(strings.TrimSpace(a))
	runesB := []rune(strings.TrimSpace(b))
	runesA = runesA[:min(len(runesA), maxSimilarityLength)]
	runesB = runesB[:min(len(runesB), maxSimilarityLength)]
	if len(runesA)+len(runesB) == 0 {
		return 1
	}

	// The lengths of the longest common subsequences of runesA and the
	// prefixes of runesB, for the prefix of runesA up to the previous rune and
	// up to the current one
	previous := make([]int, len(runesB)+1)
	current := make([]int, len(runesB)+1)
	for _, runeA := range runesA {
		for j, runeB := range runesB {
			if runeA == runeB {
				current[j+1] = previous[j] + 1
			} else {
				current[j+1] = max(previous[j+1], current[j])
			}
		}
		previous, current = current, previous
	}
	return 2 * float64(previous[len(runesB)]) / float64(len(runesA)+len(runesB))
}
