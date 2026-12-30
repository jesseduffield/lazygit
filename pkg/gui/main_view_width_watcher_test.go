package gui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// fakeWidthClock is the clock and the timers of a mainViewWidthWatcher in a test.
type fakeWidthClock struct {
	now    time.Time
	timers []*fakeWidthTimer
}

type fakeWidthTimer struct {
	due     time.Time
	fire    func()
	stopped bool
	fired   bool
}

func newTestMainViewWidthWatcher() (*mainViewWidthWatcher, *fakeWidthClock) {
	clock := &fakeWidthClock{now: time.Unix(1000, 0)}
	watcher := newMainViewWidthWatcher(
		func() time.Time { return clock.now },
		func(d time.Duration, fire func()) func() {
			timer := &fakeWidthTimer{due: clock.now.Add(d), fire: fire}
			clock.timers = append(clock.timers, timer)
			return func() { timer.stopped = true }
		},
	)
	return watcher, clock
}

// advance moves the clock on by d, and fires the timers that are due by then.
func (self *fakeWidthClock) advance(d time.Duration) {
	self.now = self.now.Add(d)
	for _, timer := range self.timers {
		if !timer.stopped && !timer.fired && !timer.due.After(self.now) {
			timer.fired = true
			timer.fire()
		}
	}
}

func (self *fakeWidthClock) runningTimers() int {
	count := 0
	for _, timer := range self.timers {
		if !timer.stopped && !timer.fired {
			count++
		}
	}
	return count
}

func TestMainViewWidthWatcherRendersAChangeInOneGoRightAway(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	// The render lays the content out to the new width
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))

	clock.advance(widthChangeQuietPeriod)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 80, secondary: 80}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))

	clock.advance(widthChangeQuietPeriod)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))

	assert.Equal(t, 0, clock.runningTimers())
}

func TestMainViewWidthWatcherRendersAGestureOnceTheWidthHasSettled(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	// The first step can't be told from a change in one go
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))

	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
	clock.advance(widthChangeSettleDelay - time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 102}, false))
	clock.advance(widthChangeSettleDelay - time.Millisecond)
	// A layout for some other reason
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 102}, false))

	clock.advance(time.Millisecond)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 102}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))

	assert.Equal(t, 0, clock.runningTimers())
}

func TestMainViewWidthWatcherRendersAChangeRightAwayAfterAGesture(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
	clock.advance(widthChangeSettleDelay)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))

	clock.advance(widthChangeQuietPeriod)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 80}, false))
}

func TestMainViewWidthWatcherDoesNothingIfTheContentFitsBeforeTheWidthSettles(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))

	// Something else renders the main view at its new width
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	assert.Equal(t, 0, clock.runningTimers())

	clock.advance(widthChangeSettleDelay)
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
}

func TestMainViewWidthWatcherIgnoresATimerThatFiredAsItWasStopped(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
	firstTimer := clock.timers[0]
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 102}, false))

	firstTimer.fire()
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 102}, false))

	clock.advance(widthChangeSettleDelay)
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 102}, false))
}

func TestMainViewWidthWatcherRendersRightAfterADrag(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	// A drag that starts while the width of an earlier change settles
	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
	clock.advance(20 * time.Millisecond)

	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, true))
	assert.Equal(t, 0, clock.runningTimers())
	clock.advance(widthChangeQuietPeriod)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 110}, true))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 111}, true))

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 111}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
}

func TestMainViewWidthWatcherRendersAfterADragThatEndsAtTheWidthItStartedAt(t *testing.T) {
	watcher, clock := newTestMainViewWidthWatcher()

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 100}, false))
	assert.False(t, watcher.afterLayout(mainViewWidths{}, false))
	clock.advance(20 * time.Millisecond)
	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, false))

	assert.False(t, watcher.afterLayout(mainViewWidths{main: 101}, true))
	clock.advance(widthChangeQuietPeriod)

	assert.True(t, watcher.afterLayout(mainViewWidths{main: 101}, false))
}
