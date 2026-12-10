package utils

import (
	"strings"
	"unicode/utf8"

	"github.com/sahilm/fuzzy"
	"github.com/samber/lo"
)

func FilterStrings(needle string, haystack []string, useFuzzySearch bool) []string {
	if needle == "" {
		return []string{}
	}

	matches := Find(needle, haystack, useFuzzySearch)

	return lo.Map(matches, func(match fuzzy.Match, _ int) string {
		return match.Str
	})
}

// Duplicated from the fuzzy package because it's private there
type stringSource []string

func (ss stringSource) String(i int) string {
	return ss[i]
}

func (ss stringSource) Len() int { return len(ss) }

// Drop-in replacement for fuzzy.Find (except that it doesn't fill out
// MatchedIndexes or Score, but we are not using these)
func FindSubstrings(pattern string, data []string) fuzzy.Matches {
	return FindSubstringsFrom(pattern, stringSource(data))
}

// Drop-in replacement for fuzzy.FindFrom (except that it doesn't fill out
// MatchedIndexes or Score, but we are not using these)
func FindSubstringsFrom(pattern string, data fuzzy.Source) fuzzy.Matches {
	substrings := strings.Fields(pattern)
	result := fuzzy.Matches{}

outer:
	for i := range data.Len() {
		s := data.String(i)
		for _, sub := range substrings {
			if !CaseAwareContains(s, sub) {
				continue outer
			}
		}
		result = append(result, fuzzy.Match{Str: s, Index: i})
	}

	return result
}

func Find(pattern string, data []string, useFuzzySearch bool) fuzzy.Matches {
	if useFuzzySearch {
		return fuzzy.Find(pattern, data)
	}
	return FindSubstrings(pattern, data)
}

func FindFrom(pattern string, data fuzzy.Source, useFuzzySearch bool) fuzzy.Matches {
	if useFuzzySearch {
		return fuzzy.FindFrom(pattern, data)
	}
	return FindSubstringsFrom(pattern, data)
}

func CaseAwareContains(haystack, needle string) bool {
	// if needle contains an uppercase letter, we'll do a case sensitive search
	if ContainsUppercase(needle) {
		return strings.Contains(haystack, needle)
	}

	return CaseInsensitiveContains(haystack, needle)
}

func ContainsUppercase(s string) bool {
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			return true
		}
	}

	return false
}

func CaseInsensitiveContains(haystack, needle string) bool {
	return strings.Contains(
		strings.ToLower(haystack),
		strings.ToLower(needle),
	)
}

// LowercaseContains is strings.Contains(strings.ToLower(haystack), needle),
// for a needle that is lowercase already. Unless the haystack has characters
// outside of ASCII, it doesn't allocate, so it is fast enough to search all
// commits of a large repository.
func LowercaseContains(haystack string, needle string) bool {
	for i := range len(haystack) {
		if haystack[i] >= utf8.RuneSelf {
			return strings.Contains(strings.ToLower(haystack), needle)
		}
	}

	if needle == "" {
		return true
	}

	// Only these positions can start a match
	candidates := haystack[:max(len(haystack)-len(needle)+1, 0)]
	for start := 0; start < len(candidates); start++ {
		next := indexOfLowercaseByte(candidates[start:], needle[0])
		if next < 0 {
			return false
		}
		start += next
		if lowercaseHasPrefix(haystack[start:], needle) {
			return true
		}
	}
	return false
}

// indexOfLowercaseByte returns the index of the first byte in s, which has only
// ASCII characters, that is b once it is made lowercase
func indexOfLowercaseByte(s string, b byte) int {
	index := strings.IndexByte(s, b)
	if b < 'a' || b > 'z' {
		return index
	}

	// Only look as far as the lowercase byte that we found
	if index >= 0 {
		s = s[:index]
	}
	if upperIndex := strings.IndexByte(s, b-('a'-'A')); upperIndex >= 0 {
		return upperIndex
	}
	return index
}

// lowercaseHasPrefix reports whether the lowercase version of s, which has
// only ASCII characters, starts with prefix
func lowercaseHasPrefix(s string, prefix string) bool {
	for i := range len(prefix) {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != prefix[i] {
			return false
		}
	}
	return true
}
