package presentation

import (
	"fmt"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/samber/lo"
)

func GetRepoListDisplayStrings(repos []*models.Repo, currentPath string) [][]string {
	return lo.Map(repos, func(repo *models.Repo, _ int) []string {
		current := ""
		if IsCurrentRepo(repo, currentPath) {
			current = "  *"
		}
		branch := style.FgCyan.Sprint(repo.Branch)
		if repo.Dirty {
			branch += style.FgYellow.Sprint("*")
		}
		// The arrows come before the name, because a long name pushes the
		// columns after it out of a narrow panel
		return []string{
			style.FgGreen.Sprint(current),
			style.FgYellow.Sprint(repoUpstreamStatus(repo)),
			theme.DefaultTextColor.Sprint(repo.Name),
			branch,
		}
	})
}

func repoUpstreamStatus(repo *models.Repo) string {
	result := ""
	if repo.Behind > 0 {
		result += fmt.Sprintf("↓%d", repo.Behind)
	}
	if repo.Ahead > 0 {
		result += fmt.Sprintf("↑%d", repo.Ahead)
	}
	return result
}

// IsCurrentRepo reports whether repo is the repo at currentPath. currentPath
// comes from git, which writes forward slashes on Windows too.
func IsCurrentRepo(repo *models.Repo, currentPath string) bool {
	return repo.Path == filepath.Clean(filepath.FromSlash(currentPath))
}
