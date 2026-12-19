package presentation

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/samber/lo"
)

// The colors that git log shows decorations in by default
var (
	decorationPunctuationStyle  = style.FgYellow
	decorationHeadStyle         = style.FgCyan.SetBold()
	decorationLocalBranchStyle  = style.FgGreen.SetBold()
	decorationRemoteBranchStyle = style.FgRed.SetBold()
	decorationTagStyle          = style.FgYellow.SetBold()
	decorationStashStyle        = style.FgMagenta.SetBold()
)

// decorationsString returns the decorations of a commit in the colors of git
// log, e.g. "(HEAD -> main, origin/main, tag: v1.0)"
func decorationsString(decorations []models.Decoration) string {
	return decorationPunctuationStyle.Sprint("(") +
		strings.Join(
			lo.Map(decorations, func(decoration models.Decoration, _ int) string {
				return decorationString(decoration)
			}),
			decorationPunctuationStyle.Sprint(", "),
		) +
		decorationPunctuationStyle.Sprint(")")
}

func decorationString(decoration models.Decoration) string {
	switch decoration.Kind {
	case models.DecorationHead:
		head := decorationHeadStyle.Sprint(decoration.Name)
		if decoration.Branch == "" {
			return head
		}
		return head + decorationPunctuationStyle.Sprint(" -> ") + decorationLocalBranchStyle.Sprint(decoration.Branch)
	case models.DecorationLocalBranch:
		return decorationLocalBranchStyle.Sprint(decoration.Name)
	case models.DecorationRemoteBranch:
		return decorationRemoteBranchStyle.Sprint(decoration.Name)
	case models.DecorationTag:
		return decorationTagStyle.Sprint(decoration.Text())
	case models.DecorationStash:
		return decorationStashStyle.Sprint(decoration.Name)
	case models.DecorationOther:
		return theme.DefaultTextColor.Sprint(decoration.Name)
	}
	return decoration.Name
}

// branchNamesString returns the names of the local and remote branches among
// decorations, in the colors of git log, e.g. "main origin/main", or "" if
// there are none. It leaves out the branch that HEAD is on, which is part of
// the decoration of HEAD, and the HEAD of each remote, which only says which
// of its branches is the default one.
func branchNamesString(decorations []models.Decoration) string {
	return strings.Join(lo.FilterMap(decorations, func(decoration models.Decoration, _ int) (string, bool) {
		switch decoration.Kind {
		case models.DecorationLocalBranch:
			return decorationLocalBranchStyle.Sprint(decoration.Name), true
		case models.DecorationRemoteBranch:
			return decorationRemoteBranchStyle.Sprint(decoration.Name), !strings.HasSuffix(decoration.Name, "/HEAD")
		case models.DecorationHead, models.DecorationTag, models.DecorationStash, models.DecorationOther:
		}
		return "", false
	}), " ")
}
