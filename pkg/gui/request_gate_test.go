package gui

import (
	"errors"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/ipc"
	"github.com/stretchr/testify/assert"
)

// fakeUIThread queues what is to run on the UI thread until the test runs it
type fakeUIThread struct {
	queue chan func()
}

func newFakeUIThread() *fakeUIThread {
	return &fakeUIThread{queue: make(chan func(), 10)}
}

func (self *fakeUIThread) enqueue(f func()) {
	self.queue <- f
}

// runNext runs what was queued first
func (self *fakeUIThread) runNext() {
	(<-self.queue)()
}

var errProgramRuns = errors.New("lazygit runs a program")

// runInBackground runs a request through gate, and returns a channel that gets
// its result. The request's handle reports that it ran to handled.
func runInBackground(gate *requestGate, uiThread *fakeUIThread, stopped chan struct{}, handled chan<- struct{}, err error) <-chan error {
	return runWithDeadlineInBackground(gate, uiThread, stopped, time.Time{}, handled, err)
}

// runWithDeadlineInBackground is runInBackground for a request with a deadline
func runWithDeadlineInBackground(
	gate *requestGate, uiThread *fakeUIThread, stopped chan struct{}, deadline time.Time, handled chan<- struct{}, err error,
) <-chan error {
	result := make(chan error, 1)
	go func() {
		result <- gate.run(uiThread.enqueue, stopped, deadline, func() error {
			handled <- struct{}{}
			return err
		})
	}()
	return result
}

func TestRequestGateRunsRequestOnUIThread(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)
	handleErr := errors.New("a popup is open")

	result := runInBackground(gate, uiThread, make(chan struct{}), handled, handleErr)
	uiThread.runNext()

	assert.Equal(t, handleErr, <-result)
	assert.Len(t, handled, 1)
}

func TestRequestGateRejectsRequestWhileBlocked(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)
	gate.block(errProgramRuns)

	result := runInBackground(gate, uiThread, make(chan struct{}), handled, nil)

	assert.Equal(t, errProgramRuns, <-result)
	assert.Empty(t, uiThread.queue)
	assert.Empty(t, handled)
}

func TestRequestGateRejectsRequestWhenUIThreadGetsBlocked(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)

	result := runInBackground(gate, uiThread, make(chan struct{}), handled, nil)
	// Wait for the request to be queued, as the UI thread starts a program
	queued := <-uiThread.queue
	gate.block(errProgramRuns)

	assert.Equal(t, errProgramRuns, <-result)

	// Once the program has exited, the UI thread gets to what was queued
	gate.unblock()
	queued()
	assert.Empty(t, handled)
}

func TestRequestGateRunsRequestAfterUnblock(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)
	gate.block(errProgramRuns)
	gate.unblock()

	result := runInBackground(gate, uiThread, make(chan struct{}), handled, nil)
	uiThread.runNext()

	assert.NoError(t, <-result)
	assert.Len(t, handled, 1)
}

func TestRequestGateRejectsRequestWhenLazygitQuits(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)
	stopped := make(chan struct{})

	result := runInBackground(gate, uiThread, stopped, handled, nil)
	queued := <-uiThread.queue
	close(stopped)

	assert.ErrorIs(t, <-result, ipc.ErrQuitting)
	queued()
	assert.Empty(t, handled)
}

func TestRequestGateRejectsRequestWhenDeadlinePasses(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)

	result := runWithDeadlineInBackground(gate, uiThread, make(chan struct{}), time.Now().Add(10*time.Millisecond), handled, nil)

	assert.ErrorIs(t, <-result, ipc.ErrTimedOut)
	uiThread.runNext()
	assert.Empty(t, handled)
}

func TestRequestGateRunsRequestBeforeDeadline(t *testing.T) {
	gate := newRequestGate()
	uiThread := newFakeUIThread()
	handled := make(chan struct{}, 1)

	result := runWithDeadlineInBackground(gate, uiThread, make(chan struct{}), time.Now().Add(time.Hour), handled, nil)
	uiThread.runNext()

	assert.NoError(t, <-result)
	assert.Len(t, handled, 1)
}
