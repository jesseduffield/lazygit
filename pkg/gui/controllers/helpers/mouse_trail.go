package helpers

import "time"

// The pause after which a movement of the mouse is a new gesture: the same as
// the pause that ends a scroll gesture of the mouse wheel.
const mouseGestureTimeout = 300 * time.Millisecond

// The number of positions of the mouse that tell where it is heading. A
// terminal reports the mouse once for every cell that it enters, so a movement
// to the right that drifts down arrives as steps to the right, with a step
// straight down wherever the pointer crosses into the next row. These steps come
// unevenly, so a few of them don't tell where the mouse is going.
const mouseHeadingPositions = 6

// mouseTrail remembers the last few positions of the mouse in its current
// gesture, to tell where it is heading.
type mouseTrail struct {
	// The oldest first. Unless the gesture has gone on for longer than this
	// keeps, the first is where the mouse rested before the gesture.
	positions []mousePosition
}

type mousePosition struct {
	x, y int
	time time.Time
}

// add records the position of the mouse at the given time. If the mouse hasn't
// moved for mouseGestureTimeout, a new gesture begins where it rested. Otherwise,
// the movement that brought the mouse to a commit would make the first steps of
// the next movement look as if they went the same way.
func (self *mouseTrail) add(x, y int, now time.Time) {
	if n := len(self.positions); n > 0 && now.Sub(self.positions[n-1].time) > mouseGestureTimeout {
		self.positions = self.positions[n-1:]
	}
	positions := append(self.positions, mousePosition{x: x, y: y, time: now})
	self.positions = positions[max(0, len(positions)-mouseHeadingPositions):]
}

func (self *mouseTrail) reset() {
	self.positions = nil
}

// isClearlyNotHeadingRight reports whether the mouse clearly goes another way
// than to the right in its current gesture: to the left, or up or down at more
// than about 53° on screen, where a cell is about twice as tall as it is wide.
//
// The steps up or down of a movement at a smaller angle come unevenly, so it may
// have one step up or down more than its angle implies; it still doesn't go
// clearly up or down then. For the same reason, a single step doesn't go
// clearly anywhere, so neither does the first step of a gesture.
func (self *mouseTrail) isClearlyNotHeadingRight() bool {
	if len(self.positions) < 3 {
		return false
	}

	from := self.positions[0]
	to := self.positions[len(self.positions)-1]
	dx, dy := to.x-from.x, to.y-from.y
	return dx < 0 || 3*(max(dy, -dy)-1) > 2*dx
}
