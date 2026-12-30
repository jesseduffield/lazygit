package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeContinuation struct {
	stopped bool
}

func (self *fakeContinuation) Stop() {
	self.stopped = true
}

func isStopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func TestBackgroundCommitLoad(t *testing.T) {
	load := backgroundCommitLoad{}

	first := &fakeContinuation{}
	firstStop, _, ok := load.start(1, first)
	assert.True(t, ok)

	// A later load replaces the one that goes on
	second := &fakeContinuation{}
	secondStop, _, ok := load.start(3, second)
	assert.True(t, ok)
	assert.True(t, isStopped(firstStop))
	assert.False(t, isStopped(secondStop))

	// An earlier load doesn't replace it. Its continuation is stopped, so that
	// its git log doesn't wait for a reader forever.
	stale := &fakeContinuation{}
	_, _, ok = load.start(2, stale)
	assert.False(t, ok)
	assert.True(t, stale.stopped)
	assert.False(t, isStopped(secondStop))

	// Neither does it cancel it
	load.cancel(2)
	assert.False(t, isStopped(secondStop))

	load.cancel(4)
	assert.True(t, isStopped(secondStop))
	assert.False(t, second.stopped, "the continuation stops itself once its stop channel is closed")
}
