package gui

import (
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

const (
	// If the width of the main view changes after it has stayed the same for
	// this long, the change is taken to happen in one go, as when a side bar of
	// the window that the terminal is in is shown or hidden. The main view is
	// then rendered again right away.
	widthChangeQuietPeriod = time.Second

	// If width changes follow each other more closely, they are taken to be the
	// steps of one gesture, as when the terminal window is resized with the
	// mouse. Rendering the main view again for each step would be expensive,
	// so it is rendered again once the width has stayed the same for this long.
	widthChangeSettleDelay = 200 * time.Millisecond
)

// mainViewWidths holds the widths of the main views that have changed since the
// command output in them was rendered; 0 for a view whose width hasn't changed.
type mainViewWidths struct {
	main      int
	secondary int
}

// mainViewWidthWatcher decides when to render the main views again after their
// width has changed. Git lays out the diffstat to the width of the view, and so
// do diff renderers with decorations of their own, such as delta's rulers.
type mainViewWidthWatcher struct {
	now func() time.Time
	// startTimer calls fire on the UI thread once d has passed, unless the
	// returned function is called first to stop the timer.
	startTimer func(d time.Duration, fire func()) (stop func())

	// The widths as of the previous layout
	seen mainViewWidths
	// When the widths last changed to ones that need a render
	lastChange time.Time
	// Stops the timer that waits for the width to settle; nil while there is
	// none
	stopTimer func()
	// Counts the timers started, so that a timer that fired just before it was
	// stopped can tell that it is no longer wanted
	timerGeneration int
	// Set when the width has settled
	settled bool
}

func newMainViewWidthWatcher(
	now func() time.Time,
	startTimer func(d time.Duration, fire func()) (stop func()),
) *mainViewWidthWatcher {
	return &mainViewWidthWatcher{now: now, startTimer: startTimer}
}

// afterLayout is called after each layout with the widths of the main views that
// have changed since the command output in them was rendered, and with whether
// the user is dragging the boundary between the side panels and the main view.
// It reports whether to render the main views again now.
func (self *mainViewWidthWatcher) afterLayout(changed mainViewWidths, dragging bool) bool {
	if dragging {
		// The drag says when the gesture ends, so there is nothing to guess.
		// Forget the widths, so that the layout after the drag takes the
		// width it leaves for a change.
		self.seen = mainViewWidths{}
		self.cancelTimer()
		return false
	}

	if changed != self.seen {
		self.seen = changed
		self.cancelTimer()
		if changed == (mainViewWidths{}) {
			return false
		}

		now := self.now()
		quiet := now.Sub(self.lastChange) >= widthChangeQuietPeriod
		self.lastChange = now
		if quiet {
			return true
		}
		self.startSettleTimer()
		return false
	}

	if self.settled {
		self.settled = false
		return true
	}
	return false
}

func (self *mainViewWidthWatcher) startSettleTimer() {
	self.timerGeneration++
	generation := self.timerGeneration
	self.stopTimer = self.startTimer(widthChangeSettleDelay, func() {
		if generation == self.timerGeneration {
			self.stopTimer = nil
			self.settled = true
		}
	})
}

func (self *mainViewWidthWatcher) cancelTimer() {
	self.timerGeneration++
	self.settled = false
	if self.stopTimer != nil {
		self.stopTimer()
		self.stopTimer = nil
	}
}

// changedMainViewWidths returns the widths of the visible main views that have
// changed since the command output in them was rendered.
func (gui *Gui) changedMainViewWidths() mainViewWidths {
	return mainViewWidths{
		main:      gui.changedWidth(gui.Views.Main),
		secondary: gui.changedWidth(gui.Views.Secondary),
	}
}

func (gui *Gui) changedWidth(view *gocui.View) int {
	widthAtRender, ok := gui.widthsAtRender[view.Name()]
	if !ok || !view.Visible {
		return 0
	}
	if width := view.InnerWidth(); width != widthAtRender {
		return width
	}
	return 0
}

// startWidthSettleTimer is the startTimer of the mainViewWidthWatcher. While the
// timer runs, lazygit doesn't count as idle, so that integration tests wait for
// it.
func (gui *Gui) startWidthSettleTimer(d time.Duration, fire func()) func() {
	task := gui.g.NewBackgroundTask()
	timer := time.AfterFunc(d, utils.SafeFunc(func() {
		gui.c.OnUIThreadBackground(func() error {
			fire()
			return nil
		})
		task.Done()
	}))
	return func() {
		if timer.Stop() {
			task.Done()
		}
	}
}

// renderMainViewsForNewWidth renders the main views again, if the
// mainViewWidthWatcher says so after a layout.
func (gui *Gui) renderMainViewsForNewWidth() {
	if !gui.mainViewWidthWatcher.afterLayout(gui.changedMainViewWidths(), gui.helpers.SidePanelResize.IsDragging()) {
		return
	}

	// A render creates its task after the next layout (see newRenderTask), so
	// render in an event of its own; a layout follows each event.
	gui.c.OnUIThreadBackground(func() error {
		gui.helpers.Diff.RenderToMainAgain()
		return nil
	})
}
