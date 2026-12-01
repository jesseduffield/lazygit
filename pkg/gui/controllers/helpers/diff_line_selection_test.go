package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOriginShowingChangeBlock(t *testing.T) {
	const height = 10

	scenarios := []struct {
		name     string
		origin   int
		numLines int
		top      int
		start    int
		end      int
		expected int
	}{
		{
			name:     "a block on screen leaves the view where it is",
			origin:   20,
			numLines: 100,
			top:      22,
			start:    22,
			end:      25,
			expected: 20,
		},
		{
			name:     "a block cut off at the bottom scrolls until the line below it is on screen",
			origin:   20,
			numLines: 100,
			top:      27,
			start:    27,
			end:      31,
			expected: 23,
		},
		{
			name:     "a block that fills the view leaves out the line below it",
			origin:   20,
			numLines: 100,
			top:      27,
			start:    27,
			end:      36,
			expected: 27,
		},
		{
			name:     "a block taller than the view scrolls until its first line is at the top",
			origin:   20,
			numLines: 100,
			top:      27,
			start:    27,
			end:      45,
			expected: 27,
		},
		{
			name:     "a block below the view goes to the middle",
			origin:   20,
			numLines: 100,
			top:      50,
			start:    50,
			end:      52,
			expected: 45,
		},
		{
			name:     "a block below the view and taller than half of it goes to the middle and scrolls on",
			origin:   20,
			numLines: 100,
			top:      50,
			start:    50,
			end:      56,
			expected: 48,
		},
		{
			name:     "a block above the view and taller than half of it goes to the middle and scrolls on",
			origin:   50,
			numLines: 100,
			top:      30,
			start:    30,
			end:      37,
			expected: 29,
		},
		{
			name:     "a block near the end of the diff scrolls no further than the last screenful",
			origin:   0,
			numLines: 100,
			top:      97,
			start:    97,
			end:      99,
			expected: 90,
		},
		{
			name:     "a block at the end of the diff scrolls until its last line is on screen",
			origin:   85,
			numLines: 100,
			top:      92,
			start:    92,
			end:      99,
			expected: 90,
		},
		{
			name:     "a block near the start of the diff scrolls no further than the first line",
			origin:   50,
			numLines: 100,
			top:      2,
			start:    2,
			end:      3,
			expected: 0,
		},
		{
			name:     "a diff shorter than the view is shown from its first line",
			origin:   3,
			numLines: 8,
			top:      5,
			start:    5,
			end:      7,
			expected: 0,
		},
		{
			name:     "a line before the block stays on screen",
			origin:   20,
			numLines: 100,
			top:      23,
			start:    27,
			end:      45,
			expected: 23,
		},
		{
			name:     "a line before the block doesn't hold back a block that fits below it",
			origin:   20,
			numLines: 100,
			top:      23,
			start:    25,
			end:      30,
			expected: 22,
		},
		{
			name:     "a line before the block stays on screen after the block went to the middle",
			origin:   0,
			numLines: 100,
			top:      14,
			start:    17,
			end:      30,
			expected: 14,
		},
		{
			name:     "a line before the block doesn't hold the view back once it is above the view",
			origin:   0,
			numLines: 100,
			top:      15,
			start:    22,
			end:      40,
			expected: 22,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected,
				originShowingChangeBlock(s.origin, height, s.numLines, s.top, s.start, s.end))
		})
	}
}
