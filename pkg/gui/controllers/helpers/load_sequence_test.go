package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadSequence(t *testing.T) {
	var loads loadSequence
	first := loads.start()
	second := loads.start()

	assert.True(t, loads.apply(second))
	assert.False(t, loads.apply(first), "an earlier load's result is dropped")
	assert.True(t, loads.apply(second), "a load may apply its result in several steps")

	third := loads.start()
	assert.True(t, loads.apply(third))
	assert.False(t, loads.apply(second))
}

func TestLoadSequenceInOrder(t *testing.T) {
	var loads loadSequence
	first := loads.start()
	second := loads.start()

	assert.True(t, loads.apply(first))
	assert.True(t, loads.apply(second))
}

func TestLoadSequenceDropStartedLoads(t *testing.T) {
	var loads loadSequence
	started := loads.start()

	loads.dropStartedLoads()
	assert.False(t, loads.apply(started))

	assert.True(t, loads.apply(loads.start()))
}
