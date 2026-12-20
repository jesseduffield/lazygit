package helpers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// addMousePositions adds the positions to the trail as if the mouse entered a
// new cell every 10 ms, starting at start.
func addMousePositions(trail *mouseTrail, start time.Time, positions ...mousePosition) time.Time {
	now := start
	for _, position := range positions {
		trail.add(position.x, position.y, now)
		now = now.Add(10 * time.Millisecond)
	}
	return now
}

func TestMouseTrailIsClearlyNotHeadingRight(t *testing.T) {
	tests := []struct {
		name      string
		positions []mousePosition
		expected  bool
	}{
		{
			name:      "no movement yet",
			positions: []mousePosition{{x: 5, y: 5}},
			expected:  false,
		},
		{
			name:      "a single step down",
			positions: []mousePosition{{x: 5, y: 5}, {x: 5, y: 6}},
			expected:  false,
		},
		{
			name:      "straight down",
			positions: []mousePosition{{x: 5, y: 5}, {x: 5, y: 6}, {x: 5, y: 7}},
			expected:  true,
		},
		{
			name:      "straight to the right",
			positions: []mousePosition{{x: 5, y: 5}, {x: 6, y: 5}, {x: 7, y: 5}},
			expected:  false,
		},
		{
			name:      "to the left",
			positions: []mousePosition{{x: 5, y: 5}, {x: 4, y: 5}, {x: 3, y: 5}},
			expected:  true,
		},
		{
			name:      "one step down and one to the right",
			positions: []mousePosition{{x: 5, y: 5}, {x: 5, y: 6}, {x: 6, y: 6}},
			expected:  false,
		},
		{
			// A cell is about twice as tall as it is wide
			name: "45° with two steps down that have only one step to the right between them",
			positions: []mousePosition{
				{x: 5, y: 2}, {x: 6, y: 2}, {x: 7, y: 2}, {x: 7, y: 3}, {x: 8, y: 3}, {x: 8, y: 4},
			},
			expected: false,
		},
		{
			name: "45° starting with two steps up",
			positions: []mousePosition{
				{x: 5, y: 5}, {x: 5, y: 4}, {x: 6, y: 4}, {x: 7, y: 4}, {x: 7, y: 3},
			},
			expected: false,
		},
		{
			name: "about 63° up",
			positions: []mousePosition{
				{x: 5, y: 5}, {x: 5, y: 4}, {x: 6, y: 4}, {x: 6, y: 3}, {x: 7, y: 3}, {x: 7, y: 2},
			},
			expected: true,
		},
		{
			name: "only the last positions count",
			positions: []mousePosition{
				{x: 5, y: 1},
				{x: 5, y: 2},
				{x: 5, y: 3},
				{x: 5, y: 4},
				{x: 6, y: 4},
				{x: 7, y: 4},
				{x: 8, y: 4},
				{x: 9, y: 4},
				{x: 10, y: 4},
			},
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			trail := mouseTrail{}
			addMousePositions(&trail, time.Now(), test.positions...)
			assert.Equal(t, test.expected, trail.isClearlyNotHeadingRight())
		})
	}
}

func TestMouseTrailReset(t *testing.T) {
	trail := mouseTrail{}
	now := addMousePositions(&trail, time.Now(), mousePosition{x: 5, y: 1}, mousePosition{x: 5, y: 2})
	trail.reset()
	addMousePositions(&trail, now, mousePosition{x: 5, y: 3})
	assert.False(t, trail.isClearlyNotHeadingRight())
}

func TestMouseTrailStartsAfreshAfterAPause(t *testing.T) {
	down := []mousePosition{{x: 5, y: 1}, {x: 5, y: 2}, {x: 5, y: 3}, {x: 5, y: 4}}

	t.Run("without a pause, the movement down still counts", func(t *testing.T) {
		trail := mouseTrail{}
		now := addMousePositions(&trail, time.Now(), down...)
		addMousePositions(&trail, now, mousePosition{x: 6, y: 4}, mousePosition{x: 7, y: 4}, mousePosition{x: 7, y: 5})
		assert.True(t, trail.isClearlyNotHeadingRight())
	})

	t.Run("after a pause, the movement starts where the mouse rested", func(t *testing.T) {
		trail := mouseTrail{}
		now := addMousePositions(&trail, time.Now(), down...)
		addMousePositions(&trail, now.Add(mouseGestureTimeout), mousePosition{x: 6, y: 4}, mousePosition{x: 7, y: 4}, mousePosition{x: 7, y: 5})
		assert.False(t, trail.isClearlyNotHeadingRight())
	})

	t.Run("the first step after a pause doesn't go clearly anywhere", func(t *testing.T) {
		trail := mouseTrail{}
		now := addMousePositions(&trail, time.Now(), down...)
		addMousePositions(&trail, now.Add(mouseGestureTimeout), mousePosition{x: 5, y: 5})
		assert.False(t, trail.isClearlyNotHeadingRight())
	})
}
