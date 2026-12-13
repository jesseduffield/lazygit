package components

import (
	"time"

	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
)

const eventuallyTimeout = 2 * time.Second

type assertionHelper struct {
	gui integrationTypes.GuiDriver
	// Unit tests replace the clock, so that they can let time pass while an
	// assertion runs without waiting for it
	now func() time.Time
}

func newAssertionHelper(gui integrationTypes.GuiDriver) *assertionHelper {
	return &assertionHelper{gui: gui, now: time.Now}
}

func (self *assertionHelper) matchString(matcher *TextMatcher, context string, getValue func() string) {
	self.assertWithRetries(func() (bool, string) {
		value := getValue()
		return matcher.context(context).test(value)
	})
}

// We no longer assert with retries now that lazygit tells us when it's no longer
// busy. But I'm keeping the function in case we want to re-introduce it later.
func (self *assertionHelper) assertWithRetries(test func() (bool, string)) {
	ok, message := test()
	if !ok {
		self.fail(message)
	}
}

func (self *assertionHelper) assertEventually(test func() (bool, string)) {
	deadline := self.now().Add(eventuallyTimeout)
	for {
		// An attempt can take a long time, for example if it reads a view and
		// then waits until lazygit is idle while lazygit stays busy. What it read
		// can be out of date when it returns. So fail only if an attempt that
		// started after the deadline fails.
		pastDeadline := self.now().After(deadline)
		ok, message := test()
		if ok {
			return
		}
		if pastDeadline {
			self.fail(message)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (self *assertionHelper) fail(message string) {
	self.gui.Fail(message)
}
