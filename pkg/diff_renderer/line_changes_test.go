package diff_renderer

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// markSpans puts the given parts of the lines in brackets
func markSpans(lines []string, spans [][]span) []string {
	return lo.Map(lines, func(line string, i int) string {
		var result strings.Builder
		pos := 0
		for _, s := range spans[i] {
			result.WriteString(line[pos:s.start] + "[" + line[s.start:s.end] + "]")
			pos = s.end
		}
		return result.String() + line[pos:]
	})
}

func TestCompareLines(t *testing.T) {
	scenarios := []struct {
		name            string
		deleted         []string
		added           []string
		expectedDeleted []string
		expectedAdded   []string
	}{
		{
			name:            "changed word",
			deleted:         []string{"return nil"},
			added:           []string{"return err"},
			expectedDeleted: []string{"return [nil]"},
			expectedAdded:   []string{"return [err]"},
		},
		{
			name:            "added words",
			deleted:         []string{"foo(a)"},
			added:           []string{"foo(a, b)"},
			expectedDeleted: []string{"foo(a)"},
			expectedAdded:   []string{"foo(a[, b])"},
		},
		{
			name:            "whitespace between changed words",
			deleted:         []string{"the quick brown fox jumps over it"},
			added:           []string{"the slow red fox jumps over it"},
			expectedDeleted: []string{"the [quick brown] fox jumps over it"},
			expectedAdded:   []string{"the [slow red] fox jumps over it"},
		},
		{
			name:            "changed indentation",
			deleted:         []string{"\tfoo()"},
			added:           []string{"\t\tfoo()"},
			expectedDeleted: []string{"\tfoo()"},
			expectedAdded:   []string{"\t[\t]foo()"},
		},
		{
			name:            "lines with too little in common",
			deleted:         []string{"a = 1"},
			added:           []string{"b = 2"},
			expectedDeleted: []string{"a = 1"},
			expectedAdded:   []string{"b = 2"},
		},
		{
			name:            "characters that consist of several code points",
			deleted:         []string{"flag: 🇩🇪!"},
			added:           []string{"flag: 🇩🇰!"},
			expectedDeleted: []string{"flag: [🇩🇪]!"},
			expectedAdded:   []string{"flag: [🇩🇰]!"},
		},
		{
			name:            "invalid UTF-8",
			deleted:         []string{"text \xff\xfe one"},
			added:           []string{"text \xff\xfe two"},
			expectedDeleted: []string{"text \xff\xfe [one]"},
			expectedAdded:   []string{"text \xff\xfe [two]"},
		},
		{
			// The first added line is similar enough to both of the deleted ones, but
			// the ones after it are what they were changed to
			name: "best pairs rather than first ones",
			deleted: []string{
				"call(alpha, beta, gamma)",
				"call(alpha, beta, delta)",
			},
			added: []string{
				"other(alpha, beta, delta)",
				"call(alpha, beta, gamma, 1)",
				"call(alpha, beta, delta, 1)",
			},
			expectedDeleted: []string{
				"call(alpha, beta, gamma)",
				"call(alpha, beta, delta)",
			},
			expectedAdded: []string{
				"other(alpha, beta, delta)",
				"call(alpha, beta, gamma[, 1])",
				"call(alpha, beta, delta[, 1])",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := newLineComparer().compare(s.deleted, s.added)
			assert.Equal(t, s.expectedDeleted, markSpans(s.deleted, changes.inDeleted))
			assert.Equal(t, s.expectedAdded, markSpans(s.added, changes.inAdded))
		})
	}
}

func TestCompareLinesOfLongBlocks(t *testing.T) {
	for _, count := range []int{40, 1000, 5000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			line := func(i int, word string) string { return fmt.Sprintf("line %d has %s text in it", i, word) }
			deleted := lo.Times(count, func(i int) string { return line(i, "old") })
			added := lo.Times(count, func(i int) string { return line(i, "new") })

			start := time.Now()
			changes := newLineComparer().compare(deleted, added)
			t.Logf("took %s", time.Since(start))

			assert.Equal(t, lo.Times(count, func(i int) string { return line(i, "[old]") }), markSpans(deleted, changes.inDeleted))
			assert.Equal(t, lo.Times(count, func(i int) string { return line(i, "[new]") }), markSpans(added, changes.inAdded))
		})
	}
}
