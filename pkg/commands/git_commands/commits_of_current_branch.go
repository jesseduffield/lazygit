package git_commands

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// onlyCommitsOfCurrentBranch returns the commits of the current branch among
// commits (see models.CurrentBranchCommits), so that a rebase can start at the
// commit after the ones it changes. It changes the indices that indices point
// to from indices into commits into indices into the result (see
// models.CurrentBranchCommits.IndexOf).
func onlyCommitsOfCurrentBranch(commits []*models.Commit, indices ...*int) []*models.Commit {
	branchCommits := models.NewCurrentBranchCommits(commits)
	for _, index := range indices {
		*index = branchCommits.IndexOf(*index)
	}
	return branchCommits.Commits
}
