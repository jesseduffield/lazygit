package presentation

import (
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// LogTitle returns the title of the main view for a log that the user has
// picked from a list of count logs: the given title, followed by the position
// of the log in the list if there are several
func LogTitle(tr *i18n.TranslationSet, title string, index int, count int) string {
	if count <= 1 {
		return title
	}

	return utils.ResolvePlaceholderString(tr.TitleWithLogIndex, map[string]string{
		"title":   title,
		"current": strconv.Itoa(index + 1),
		"total":   strconv.Itoa(count),
	})
}
