package presentation

import (
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// LogTitle returns the title of the main view for a log that the user has
// picked from a list of count logs: the given title, followed by the name of
// the log if it has one, and its position in the list if there are several
func LogTitle(tr *i18n.TranslationSet, title string, name string, index int, count int) string {
	if name == "" && count <= 1 {
		return title
	}

	template := tr.TitleWithLogIndex
	if name != "" {
		template = lo.Ternary(count > 1, tr.TitleWithLogNameAndIndex, tr.TitleWithLogName)
	}

	return utils.ResolvePlaceholderString(template, map[string]string{
		"title":   title,
		"name":    name,
		"current": strconv.Itoa(index + 1),
		"total":   strconv.Itoa(count),
	})
}
