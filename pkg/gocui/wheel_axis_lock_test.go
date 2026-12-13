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
			events: []event{{H, 0, wheelHold}, {H, 10, wheelHold}, {H, 20, wheelReleaseHeld}, {V, 30, wheelDrop}, {H, 40, wheelDeliver}, {V, 50, wheelDrop}, {H, 60, wheelDeliver}},
		},
		{
			name:   "a pause starts a new gesture",
			events: []event{{V, 0, wheelDeliver}, {H, 300, wheelHold}, {H, 310, wheelHold}, {H, 320, wheelReleaseHeld}, {V, 330, wheelDrop}},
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
				assert.Equal(t, e.action, lock.accept(e.axis, when, false), "event %d", i)
			}
		})
	}
}

func TestWheelAxisLockHold(t *testing.T) {
	const (
		V = wheelAxisVertical
		H = wheelAxisHorizontal
	)

	type step struct {
		// milliseconds since the first event
		ms int
		// expire checks whether the hold has expired at ms, instead of sending an event
		expire  bool
		axis    wheelAxis
		shifted bool
		// for an event
		action wheelAction
		// for an expiry check
		expired bool
	}

	scenarios := []struct {
		name  string
		steps []step
	}{
		{
			name: "a vertical event drops the held horizontal events",
			steps: []step{
				{ms: 0, axis: H, action: wheelHold},
				{ms: 10, axis: H, action: wheelHold},
				{ms: 20, axis: V, action: wheelDiscardHeld},
				{ms: 30, axis: V, action: wheelDeliver},
				{ms: 40, axis: H, action: wheelDrop},
			},
		},
		{
			name: "the third horizontal event releases the held ones",
			steps: []step{
				{ms: 0, axis: H, action: wheelHold},
				{ms: 10, axis: H, action: wheelHold},
				{ms: 20, axis: H, action: wheelReleaseHeld},
				{ms: 30, axis: V, action: wheelDrop},
			},
		},
		{
			name: "a hold expires after wheelHoldDuration, counted from the first held event",
			steps: []step{
				{ms: 0, axis: H, action: wheelHold},
				{ms: 40, axis: H, action: wheelHold},
				{ms: 59, expire: true, expired: false},
				{ms: 60, expire: true, expired: true},
				{ms: 70, axis: V, action: wheelDrop},
			},
		},
		{
			name: "a vertical event that starts a gesture is never held",
			steps: []step{
				{ms: 0, axis: V, action: wheelDeliver},
				{ms: 10, axis: H, action: wheelDrop},
				{ms: 100, expire: true, expired: false},
			},
		},
		{
			name: "a horizontal event with shift held that starts a gesture isn't held",
			steps: []step{
				{ms: 0, axis: H, shifted: true, action: wheelDeliver},
				{ms: 10, axis: V, action: wheelDrop},
			},
		},
		{
			name: "a horizontal event with shift held releases the held ones",
			steps: []step{
				{ms: 0, axis: H, action: wheelHold},
				{ms: 10, axis: H, shifted: true, action: wheelReleaseHeld},
				{ms: 20, axis: V, action: wheelDrop},
			},
		},
		{
			name: "a horizontal event with shift held switches a vertical gesture right away",
			steps: []step{
				{ms: 0, axis: V, action: wheelDeliver},
				{ms: 10, axis: H, shifted: true, action: wheelDeliver},
				{ms: 20, axis: V, action: wheelDrop},
			},
		},
	}

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			lock := wheelAxisLock{}
			for i, step := range s.steps {
				when := start.Add(time.Duration(step.ms) * time.Millisecond)
				if step.expire {
					assert.Equal(t, step.expired, lock.expireHold(when), "step %d", i)
				} else {
					assert.Equal(t, step.action, lock.accept(step.axis, when, step.shifted), "step %d", i)
				}
			}
		})
	}
}
