package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffOptionsManagerLeavesTheUserConfigAlone(t *testing.T) {
	userConfig := GetDefaultConfig()
	manager := NewDiffOptionsManager(userConfig)

	manager.IncreaseContextSize()
	manager.IncreaseRenameSimilarityThreshold()
	manager.ToggleIgnoreWhitespace()

	assert.Equal(t, uint64(4), manager.ContextSize())
	assert.Equal(t, 55, manager.RenameSimilarityThreshold())
	assert.True(t, manager.IgnoresWhitespace())

	assert.Equal(t, uint64(3), userConfig.Git.DiffContextSize)
	assert.Equal(t, 50, userConfig.Git.RenameSimilarityThreshold)
	assert.False(t, userConfig.Git.IgnoreWhitespaceInDiffView)
}

func TestDiffOptionsManagerResetToConfig(t *testing.T) {
	manager := NewDiffOptionsManager(GetDefaultConfig())
	manager.IncreaseContextSize()
	manager.IncreaseRenameSimilarityThreshold()
	manager.ToggleIgnoreWhitespace()
	manager.ToggleWholeFile()

	reloaded := GetDefaultConfig()
	reloaded.Git.DiffContextSize = 7
	reloaded.Git.RenameSimilarityThreshold = 30
	manager.ResetToConfig(reloaded)

	assert.Equal(t, 30, manager.RenameSimilarityThreshold())
	assert.False(t, manager.IgnoresWhitespace())

	// Whether whole files are shown isn't part of the user config, so it stays.
	assert.True(t, manager.ShowsWholeFile())
	manager.ToggleWholeFile()
	assert.Equal(t, uint64(7), manager.ContextSize())
}
