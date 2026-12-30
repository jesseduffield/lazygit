package gui

import (
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazygit/pkg/ipc"
	"github.com/sasha-s/go-deadlock"
)

// requestGate runs the requests that other processes send to lazygit on the UI
// thread, unless the UI thread is blocked. It is blocked while lazygit runs a
// program in its terminal: it waits for the program to exit, and doesn't run
// what is queued for it meanwhile. The sender of a request would have to wait
// for the user to quit the program, so the gate rejects the request.
type requestGate struct {
	mutex deadlock.Mutex
	// Set while the UI thread is blocked
	blocked bool
	// Why the UI thread was blocked last. It stays set after the UI thread is
	// unblocked, for a request whose wait ended when it got blocked.
	reason error
	// Closed when the UI thread gets blocked next
	blocking chan struct{}
}

func newRequestGate() *requestGate {
	return &requestGate{blocking: make(chan struct{})}
}

// block rejects requests with reason until unblock is called. It must be
// called on the UI thread, before it gets blocked.
func (self *requestGate) block(reason error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.blocked = true
	self.reason = reason
	close(self.blocking)
}

// unblock lets requests run again after block. It must be called on the UI
// thread.
func (self *requestGate) unblock() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.blocked = false
	self.blocking = make(chan struct{})
}

// run runs handle with onUIThread, waits for it, and returns its error. If the
// UI thread is blocked, or gets blocked before handle has run, handle doesn't
// run, and run returns the reason that block was given. If stopped is closed
// before handle has run, because lazygit is quitting, it returns
// ipc.ErrQuitting. If deadline passes before handle has run, it returns
// ipc.ErrTimedOut; a zero deadline never passes. It must not be called on the
// UI thread.
func (self *requestGate) run(
	onUIThread func(func()), stopped <-chan struct{}, deadline time.Time, handle func() error,
) error {
	self.mutex.Lock()
	blocked, reason, blocking := self.blocked, self.reason, self.blocking
	self.mutex.Unlock()
	if blocked {
		return reason
	}

	var expired <-chan time.Time
	if !deadline.IsZero() {
		timer := time.NewTimer(time.Until(deadline))
		defer timer.Stop()
		expired = timer.C
	}

	// Set by whichever comes first: the UI thread, which runs handle then, or
	// the end of the wait, which rejects the request
	var claimed atomic.Bool
	done := make(chan error, 1)
	onUIThread(func() {
		if claimed.CompareAndSwap(false, true) {
			done <- handle()
		}
	})

	select {
	case err := <-done:
		return err
	case <-blocking:
		if claimed.CompareAndSwap(false, true) {
			self.mutex.Lock()
			defer self.mutex.Unlock()
			return self.reason
		}
	case <-stopped:
		if claimed.CompareAndSwap(false, true) {
			return ipc.ErrQuitting
		}
	case <-expired:
		if claimed.CompareAndSwap(false, true) {
			return ipc.ErrTimedOut
		}
	}
	// The UI thread claimed the request first, so handle has run, or is running
	return <-done
}
