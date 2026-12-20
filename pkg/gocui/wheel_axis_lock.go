package gocui

import "time"

// wheelGestureTimeout is the longest pause between two wheel events of the same
// scroll gesture.
const wheelGestureTimeout = 300 * time.Millisecond

// wheelAxisSwitchCount is the number of events in a row on the other axis that make a
// scroll gesture switch to that axis.
const wheelAxisSwitchCount = 3

// wheelHoldDuration is the longest time that the lock holds back the horizontal events
// that start a gesture.
const wheelHoldDuration = 60 * time.Millisecond

// wheelHoldCount is the number of horizontal events in a row that make a gesture
// horizontal while the lock holds them back.
const wheelHoldCount = 3

type wheelAxis int

const (
	wheelAxisVertical wheelAxis = iota
	wheelAxisHorizontal
)

func wheelAxisOfKey(key KeyName) (wheelAxis, bool) {
	switch key {
	case MouseWheelUp, MouseWheelDown:
		return wheelAxisVertical, true
	case MouseWheelLeft, MouseWheelRight:
		return wheelAxisHorizontal, true
	default:
		return 0, false
	}
}

// wheelAxisLock keeps a scroll gesture on the axis that it started on.
//
// When the user swipes vertically on a trackpad, the fingers usually drift sideways a
// little, and the terminal reports the drift as horizontal wheel events mixed in with
// the vertical ones. The same happens the other way round. Terminals don't tell us
// when the fingers touch the trackpad or leave it, so a gesture is a run of wheel
// events with less than wheelGestureTimeout between neighbours. The events that the
// lock drops count too, so a gesture lasts as long as events keep coming.
//
// The first event of a gesture decides its axis, and the lock drops the events on the
// other axis. If wheelAxisSwitchCount events in a row arrive on the other axis, the
// gesture switches to that axis. This repairs a gesture whose first event was drift,
// and lets the user change direction without pausing.
//
// A sloppy vertical swipe can start with a horizontal event, though, and the view
// shouldn't scroll sideways at all then. So the lock holds back the horizontal events
// that start a gesture. A vertical event makes the gesture vertical, and the held
// events are dropped. wheelHoldCount horizontal events in a row, or wheelHoldDuration
// without a vertical event, make the gesture horizontal, and the held events are
// delivered. Vertical events are never held back.
//
// If the user holds shift, a horizontal event can't be drift. On macOS, it comes from
// turning a mouse's vertical wheel with shift held. The lock delivers such an event
// right away, and it switches the gesture to horizontal.
type wheelAxisLock struct {
	axis           wheelAxis
	lastEventTime  time.Time
	otherAxisCount int

	holding   bool
	holdStart time.Time
	heldCount int
}

// wheelAction says what to do with a wheel event.
type wheelAction int

const (
	wheelDeliver wheelAction = iota
	wheelDrop
	// Hold the event back, after any events held before it.
	wheelHold
	// Deliver the held events, and then this one.
	wheelReleaseHeld
	// Drop the held events, and deliver this one.
	wheelDiscardHeld
)

// accept says what to do with a wheel event on the given axis. when is the time at
// which the event was read. shifted means that the user held shift.
func (l *wheelAxisLock) accept(axis wheelAxis, when time.Time, shifted bool) wheelAction {
	startsGesture := l.lastEventTime.IsZero() || when.Sub(l.lastEventTime) >= wheelGestureTimeout
	l.lastEventTime = when

	if l.holding {
		return l.resolveHold(axis, shifted)
	}

	if axis == wheelAxisHorizontal && shifted {
		l.setAxis(axis)
		return wheelDeliver
	}

	if startsGesture && axis == wheelAxisHorizontal {
		l.holding = true
		l.holdStart = when
		l.heldCount = 1
		return wheelHold
	}

	if !startsGesture && axis != l.axis {
		l.otherAxisCount++
		if l.otherAxisCount < wheelAxisSwitchCount {
			return wheelDrop
		}
	}

	l.setAxis(axis)
	return wheelDeliver
}

func (l *wheelAxisLock) resolveHold(axis wheelAxis, shifted bool) wheelAction {
	if axis == wheelAxisVertical {
		l.holding = false
		l.setAxis(axis)
		return wheelDiscardHeld
	}

	l.heldCount++
	if !shifted && l.heldCount < wheelHoldCount {
		return wheelHold
	}
	l.holding = false
	l.setAxis(axis)
	return wheelReleaseHeld
}

// expireHold reports whether a hold has lasted wheelHoldDuration at the given time.
// If it has, the gesture becomes horizontal, and the held events have to be
// delivered.
func (l *wheelAxisLock) expireHold(now time.Time) bool {
	if !l.holding || now.Sub(l.holdStart) < wheelHoldDuration {
		return false
	}
	l.holding = false
	l.setAxis(wheelAxisHorizontal)
	return true
}

// setAxis makes axis the axis of the gesture, and starts counting the events on the
// other axis afresh.
func (l *wheelAxisLock) setAxis(axis wheelAxis) {
	l.axis = axis
	l.otherAxisCount = 0
}

// wheelGate passes wheel events through the axis lock on their way to the bindings.
// It keeps the events that the lock holds back until the lock decides what to do
// with them.
type wheelGate struct {
	lock wheelAxisLock

	held []GocuiEvent
	// holdTask keeps us busy while events are held back.
	holdTask Task
	// holdGeneration tells the timer of a hold whether its hold is still the current
	// one.
	holdGeneration int
}

// pass delivers a wheel event on the given axis, holds it back, or drops it, as the
// axis lock says.
func (w *wheelGate) pass(g *Gui, ev *GocuiEvent, axis wheelAxis) error {
	if w.lock.expireHold(ev.When) {
		if err := w.releaseHeld(g); err != nil {
			return err
		}
	}

	switch w.lock.accept(axis, ev.When, ev.WheelMod&ModShift != 0) {
	case wheelDeliver:
		return g.dispatchMouseEvent(ev)
	case wheelDrop:
		return nil
	case wheelHold:
		w.hold(g, *ev)
		return nil
	case wheelReleaseHeld:
		if err := w.releaseHeld(g); err != nil {
			return err
		}
		return g.dispatchMouseEvent(ev)
	case wheelDiscardHeld:
		w.endHold()
		return g.dispatchMouseEvent(ev)
	}
	return nil
}

// hold holds a wheel event back. At the start of a hold, it keeps us busy until the
// hold ends, and makes sure that the hold ends after wheelHoldDuration if no other
// wheel event ends it first.
func (w *wheelGate) hold(g *Gui, ev GocuiEvent) {
	if len(w.held) == 0 {
		w.holdTask = g.NewTask()
		w.holdGeneration++
		generation := w.holdGeneration
		go safe(func() {
			time.Sleep(wheelHoldDuration)
			g.Update(func(g *Gui) error {
				if w.holdGeneration != generation || !w.lock.expireHold(time.Now()) {
					return nil
				}
				return w.releaseHeld(g)
			})
		})
	}
	w.held = append(w.held, ev)
}

func (w *wheelGate) releaseHeld(g *Gui) error {
	held := w.held
	w.endHold()
	for i := range held {
		if err := g.dispatchMouseEvent(&held[i]); err != nil {
			return err
		}
	}
	return nil
}

func (w *wheelGate) endHold() {
	w.held = nil
	if w.holdTask != nil {
		w.holdTask.Done()
		w.holdTask = nil
	}
}
