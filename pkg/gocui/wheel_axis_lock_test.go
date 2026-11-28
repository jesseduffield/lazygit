package gocui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWheelAxisLock(t *testing.T) {
	const (
		V = wheelAxisVertical
		H = wheelAxisHorizontal
	)

	type event struct {
		axis wheelAxis
		// milliseconds since the first event
		ms     int
		action wheelAction
	}

	scenarios := []struct {
		name   string
		events []event
	}{
		{
			name:   "drift during a vertical gesture is dropped",
			events: []event{{V, 0, wheelDeliver}, {H, 10, wheelDrop}, {V, 20, wheelDeliver}, {H, 30, wheelDrop}, {V, 40, wheelDeliver}},
		},
		{
			name:   "drift during a horizontal gesture is dropped",
			events: []event{{H, 0, wheelDeliver}, {V, 10, wheelDrop}, {H, 20, wheelDeliver}, {V, 30, wheelDrop}, {H, 40, wheelDeliver}},
		},
		{
			name:   "a pause starts a new gesture",
			events: []event{{V, 0, wheelDeliver}, {H, 300, wheelDeliver}, {V, 310, wheelDrop}},
		},
		{
			name:   "dropped events keep the gesture going",
			events: []event{{V, 0, wheelDeliver}, {H, 250, wheelDrop}, {H, 500, wheelDrop}},
		},
		{
			name:   "a run of events on the other axis switches the gesture to that axis",
			events: []event{{V, 0, wheelDeliver}, {H, 10, wheelDrop}, {H, 20, wheelDrop}, {H, 30, wheelDeliver}, {V, 40, wheelDrop}, {H, 50, wheelDeliver}},
		},
		{
			name:   "an event on the gesture's axis interrupts the run",
			events: []event{{V, 0, wheelDeliver}, {H, 10, wheelDrop}, {H, 20, wheelDrop}, {V, 30, wheelDeliver}, {H, 40, wheelDrop}, {H, 50, wheelDrop}, {H, 60, wheelDeliver}},
		},
	}

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			lock := wheelAxisLock{}
			for i, e := range s.events {
				when := start.Add(time.Duration(e.ms) * time.Millisecond)
				assert.Equal(t, e.action, lock.accept(e.axis, when), "event %d", i)
			}
		})
	}
}
