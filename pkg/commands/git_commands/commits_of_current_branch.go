package git_commands

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/samber/lo"
)

// onlyCommitsOfCurrentBranch returns commits without the commits of other
// branches that the commits panel has when it shows the whole git graph (see
// models.Commit.NotOnCurrentBranch). In the result, the commits after a commit
// are those that a rebase of the current branch has after it, so the rebase can
// start at the commit after the ones it changes.
//
// It changes the indices that indices point to from indices into commits into
// indices into the result. An index of a commit of another branch becomes the
// index of the next commit of the current branch, and the length of commits
// becomes the length of the result.
func onlyCommitsOfCurrentBranch(commits []*models.Commit, indices ...*int) []*models.Commit {
	if !lo.SomeBy(commits, func(commit *models.Commit) bool { return commit.NotOnCurrentBranch }) {
		return commits
	}

	result := make([]*models.Commit, 0, len(commits))
	newIndices := make([]int, len(indices))
	for i, commit := range commits {
		for j, index := range indices {
			if *index == i {
				newIndices[j] = len(result)
			}
		}
		if !commit.NotOnCurrentBranch {
			result = append(result, commit)
		}
	}
	for j, index := range indices {
		if *index >= len(commits) {
			newIndices[j] = len(result)
		}
		*index = newIndices[j]
	}

	return result
}
