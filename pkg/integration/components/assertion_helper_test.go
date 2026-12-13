package components

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Returns an assertionHelper whose clock stands still unless the test moves it
// forward with the returned function.
func newAssertionHelperWithFakeClock(gui *fakeGuiDriver) (*assertionHelper, func(time.Duration)) {
	now := time.Now()
	helper := &assertionHelper{gui: gui, now: func() time.Time { return now }}
	return helper, func(d time.Duration) { now = now.Add(d) }
}

// An attempt can take a long time, for example if it reads a view and then
// waits until lazygit is idle while lazygit stays busy. By the time the attempt
// returns, the value that it read can be out of date, and the deadline can have
// passed.
func TestAssertEventuallySucceedsIfTheConditionHoldsAfterASlowAttempt(t *testing.T) {
	gui := &fakeGuiDriver{}
	helper, advanceClock := newAssertionHelperWithFakeClock(gui)

	attempts := 0
	helper.assertEventually(func() (bool, string) {
		attempts++
		if attempts == 1 {
			advanceClock(time.Minute)
			return false, "the condition didn't hold yet"
		}
		return true, ""
	})

	/* EXPECTED:
	assert.Equal(t, "", gui.failureMessage)
	ACTUAL: */
	assert.Equal(t, "the condition didn't hold yet", gui.failureMessage)
}

func TestAssertEventuallyFailsWithTheMessageOfAnAttemptThatStartedAfterTheDeadline(t *testing.T) {
	gui := &fakeGuiDriver{}
	helper, advanceClock := newAssertionHelperWithFakeClock(gui)

	attempts := 0
	helper.assertEventually(func() (bool, string) {
		attempts++
		if attempts == 1 {
			advanceClock(time.Minute)
		}
		return false, fmt.Sprintf("attempt %d failed", attempts)
	})

	/* EXPECTED:
	assert.Equal(t, "attempt 2 failed", gui.failureMessage)
	ACTUAL: */
	assert.Equal(t, "attempt 1 failed", gui.failureMessage)
}
