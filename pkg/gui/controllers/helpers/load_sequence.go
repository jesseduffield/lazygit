package helpers

import "sync/atomic"

// loadSequence keeps a list from going back to the result of an earlier load
// when the loads that refresh it finish out of order. Each load takes a number
// when it starts, and its result is dropped if a load that started later has
// applied its result already.
type loadSequence struct {
	// The number of the load that started last. Loads can start on any
	// goroutine.
	started atomic.Int64
	// The number of the load whose result was applied last. Only the UI thread
	// reads and writes it.
	applied int64
}

// start returns the number of a load that starts now
func (self *loadSequence) start() int64 {
	return self.started.Add(1)
}

// apply reports whether the result of the load with the given number may be
// applied, because no load that started later has applied its result yet. If
// so, it records that the load applied its result, so that the results of
// earlier loads are dropped from now on. A load may apply its result in
// several steps. It must be called on the UI thread.
func (self *loadSequence) apply(load int64) bool {
	if load < self.applied {
		return false
	}
	self.applied = load
	return true
}

// dropStartedLoads drops the results of the loads that have started so far,
// for example because the list was loaded outside of them. It must be called
// on the UI thread.
func (self *loadSequence) dropStartedLoads() {
	self.applied = self.start()
}
