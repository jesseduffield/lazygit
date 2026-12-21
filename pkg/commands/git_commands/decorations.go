package git_commands

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// parseDecorations parses the decorations of a commit as git log outputs them
// with --decorate=full, e.g. "HEAD -> refs/heads/main, tag: refs/tags/v1.0".
// The names in the result are copies, not parts of text.
func parseDecorations(text string) []models.Decoration {
	if text == "" {
		return nil
	}

	var decorations []models.Decoration
	for item := range strings.SplitSeq(text, ", ") {
		decorations = append(decorations, parseDecoration(strings.Clone(item)))
	}
	return decorations
}

func parseDecoration(item string) models.Decoration {
	if branch, ok := strings.CutPrefix(item, "HEAD -> "); ok {
		return models.Decoration{
			Kind:   models.DecorationHead,
			Name:   "HEAD",
			Branch: strings.TrimPrefix(branch, "refs/heads/"),
		}
	}
	if item == "HEAD" {
		return models.Decoration{Kind: models.DecorationHead, Name: item}
	}
	if tag, ok := strings.CutPrefix(item, "tag: "); ok {
		return models.Decoration{Kind: models.DecorationTag, Name: strings.TrimPrefix(tag, "refs/tags/")}
	}
	if branch, ok := strings.CutPrefix(item, "refs/heads/"); ok {
		return models.Decoration{Kind: models.DecorationLocalBranch, Name: branch}
	}
	if branch, ok := strings.CutPrefix(item, "refs/remotes/"); ok {
		return models.Decoration{Kind: models.DecorationRemoteBranch, Name: branch}
	}
	if item == "refs/stash" {
		return models.Decoration{Kind: models.DecorationStash, Name: item}
	}
	return models.Decoration{Kind: models.DecorationOther, Name: item}
}
