package presentation

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestLogTitle(t *testing.T) {
	tr := i18n.EnglishTranslationSet()

	assert.Equal(t, "Log", LogTitle(tr, "Log", "", 0, 1))
	assert.Equal(t, "Log (1 of 3)", LogTitle(tr, "Log", "", 0, 3))
	assert.Equal(t, "Tag (3 of 3)", LogTitle(tr, "Tag", "", 2, 3))
	assert.Equal(t, "Log (graph)", LogTitle(tr, "Log", "graph", 0, 1))
	assert.Equal(t, "Tag (graph, 2 of 3)", LogTitle(tr, "Tag", "graph", 1, 3))
}
