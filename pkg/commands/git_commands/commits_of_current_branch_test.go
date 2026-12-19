package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestOnlyCommitsOfCurrentBranch(t *testing.T) {
	hashPool := &utils.StringPool{}
	onBranch := func(hash string) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash})
	}
	onOtherBranch := func(hash string) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash, NotOnCurrentBranch: true})
	}

	t.Run("all commits on the current branch", func(t *testing.T) {
		commits := []*models.Commit{onBranch("a"), onBranch("b"), onBranch("c")}
		start, end := 1, 2
		result := onlyCommitsOfCurrentBranch(commits, &start, &end)
		assert.Equal(t, []string{"a", "b", "c"}, commitHashes(result))
		assert.Equal(t, 1, start)
		assert.Equal(t, 2, end)
	})

	t.Run("commits of other branches in between", func(t *testing.T) {
		commits := []*models.Commit{
			onOtherBranch("x"),
			onBranch("a"),
			onOtherBranch("y"),
			onBranch("b"),
			onOtherBranch("z"),
		}
		a, y, b, z, end := 1, 2, 3, 4, 5
		result := onlyCommitsOfCurrentBranch(commits, &a, &y, &b, &z, &end)
		assert.Equal(t, []string{"a", "b"}, commitHashes(result))
		assert.Equal(t, 0, a)
		// The index of a commit of another branch becomes the index of the
		// next commit of the current branch
		assert.Equal(t, 1, y)
		assert.Equal(t, 1, b)
		assert.Equal(t, 2, z)
		assert.Equal(t, 2, end)
	})
}
