package patch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimilarity(t *testing.T) {
	scenarios := []struct {
		a        string
		b        string
		expected float64
	}{
		{a: "", b: "", expected: 1},
		{a: "abc", b: "", expected: 0},
		{a: "abc", b: "abc", expected: 1},
		{a: "\t\tabc", b: "abc  ", expected: 1},
		{a: "abc", b: "xyz", expected: 0},
		{a: "abcd", b: "abxd", expected: 0.75},
		{a: "ab", b: "ba", expected: 0.5},
		{a: "ä€c", b: "ä€x", expected: 2.0 / 3},
	}

	for _, s := range scenarios {
		t.Run(s.a+" | "+s.b, func(t *testing.T) {
			assert.InDelta(t, s.expected, Similarity(s.a, s.b), 1e-9)
			assert.InDelta(t, s.expected, Similarity(s.b, s.a), 1e-9)
		})
	}
}

func TestMostSimilarLine(t *testing.T) {
	scenarios := []struct {
		name        string
		line        string
		candidates  []string
		expectedIdx int
		expectedOk  bool
	}{
		{
			name:        "most similar of several",
			line:        "blockInputCount     int",
			candidates:  []string{"bufferedKeyEvents []GocuiEvent", "blockInputCount   int", "replayPending     bool"},
			expectedIdx: 1,
			expectedOk:  true,
		},
		{
			name:        "first of equally similar ones",
			line:        "},",
			candidates:  []string{"x", "},", "},"},
			expectedIdx: 1,
			expectedOk:  true,
		},
		{
			name:       "none similar enough",
			line:       "return self.switchToOtherRepo(entry.path)",
			candidates: []string{"// if we were in a submodule, we want to forget about that stack of repos", "self.c.State().GetRepoPathStack().Clear()"},
			expectedOk: false,
		},
		{
			name:       "no candidates",
			line:       "abc",
			candidates: []string{},
			expectedOk: false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			idx, ok := mostSimilarLine(s.line, s.candidates)
			assert.Equal(t, s.expectedOk, ok)
			if s.expectedOk {
				assert.Equal(t, s.expectedIdx, idx)
			}
		})
	}
}

func TestSimilarEnough(t *testing.T) {
	similarity, ok := SimilarEnough("\tabcd", "abxd")
	assert.True(t, ok)
	assert.InDelta(t, 0.75, similarity, 1e-9)

	_, ok = SimilarEnough("abcd", "wxyz")
	assert.False(t, ok)

	// Too different in length to be compared
	_, ok = SimilarEnough("ab", "abcdefgh")
	assert.False(t, ok)

	similarity, ok = SimilarEnough("", "")
	assert.True(t, ok)
	assert.InDelta(t, 1, similarity, 1e-9)
}
