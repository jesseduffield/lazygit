package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func TestParseDecorations(t *testing.T) {
	scenarios := []struct {
		name     string
		text     string
		expected []models.Decoration
	}{
		{
			name:     "none",
			text:     "",
			expected: nil,
		},
		{
			name: "HEAD on a branch, and other refs",
			text: "HEAD -> refs/heads/main, tag: refs/tags/v1.0, refs/remotes/origin/main, refs/heads/other",
			expected: []models.Decoration{
				{Kind: models.DecorationHead, Name: "HEAD", Branch: "main"},
				{Kind: models.DecorationTag, Name: "v1.0"},
				{Kind: models.DecorationRemoteBranch, Name: "origin/main"},
				{Kind: models.DecorationLocalBranch, Name: "other"},
			},
		},
		{
			name: "detached HEAD",
			text: "HEAD, refs/heads/main",
			expected: []models.Decoration{
				{Kind: models.DecorationHead, Name: "HEAD"},
				{Kind: models.DecorationLocalBranch, Name: "main"},
			},
		},
		{
			name: "stash and other refs",
			text: "refs/stash, refs/notes/commits, grafted",
			expected: []models.Decoration{
				{Kind: models.DecorationStash, Name: "refs/stash"},
				{Kind: models.DecorationOther, Name: "refs/notes/commits"},
				{Kind: models.DecorationOther, Name: "grafted"},
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			decorations := parseDecorations(s.text)
			assert.Equal(t, s.expected, decorations)
		})
	}
}
