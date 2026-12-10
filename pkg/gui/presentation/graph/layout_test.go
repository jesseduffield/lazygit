package graph

import (
	"math/rand"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func layoutTestStyle(commit *models.Commit) *style.TextStyle {
	return authors.AuthorStyle(commit.AuthorName)
}

// The pipes of each row, computed from the top without skipping any row
func allPipeSets(commits []*models.Commit) [][]Pipe {
	pipes := startPipes(commits)
	result := make([][]Pipe, 0, len(commits))
	for _, commit := range commits {
		pipes = getNextPipes(pipes, commit, layoutTestStyle)
		result = append(result, pipes)
	}
	return result
}

func TestLayoutPipeSetsOfRandomWindows(t *testing.T) {
	hashPool := &utils.StringPool{}
	commits := generateCommits(hashPool, 500)
	expected := allPipeSets(commits)

	layout := newLayoutWithCheckpointInterval(layoutTestStyle, 16)
	rnd := rand.New(rand.NewSource(1))
	for range 300 {
		start := rnd.Intn(len(commits))
		end := start + rnd.Intn(min(40, len(commits)-start)+1)
		assert.Equal(t, expected[start:end], layout.PipeSets(commits, start, end), "rows %d to %d", start, end)
	}
}

func TestLayoutPipeSetsOfGrowingList(t *testing.T) {
	hashPool := &utils.StringPool{}
	allCommits := generateCommits(hashPool, 300)
	expected := allPipeSets(allCommits)

	layout := newLayoutWithCheckpointInterval(layoutTestStyle, 16)
	layout.PipeSets(allCommits[:5], 0, 5)
	for _, length := range []int{10, 50, 51, 200, 300} {
		// The list gets longer the way a list of commits does that is loaded
		// in batches: as a new list that shares its backing array with the
		// previous one
		commits := allCommits[:length]
		assert.True(t, layout.Matches(commits))
		assert.Equal(t, expected[length-10:length], layout.PipeSets(commits, length-10, length))
	}

	// A copy of the same commits still matches
	copied := append([]*models.Commit{}, allCommits...)
	assert.True(t, layout.Matches(copied))
	assert.Equal(t, expected[100:120], layout.PipeSets(copied, 100, 120))
}

func TestLayoutMatches(t *testing.T) {
	hashPool := &utils.StringPool{}
	commits := generateCommits(hashPool, 100)

	layout := NewLayout(layoutTestStyle)
	assert.False(t, layout.Matches(commits), "a new layout has no commits yet")

	layout.PipeSets(commits, 0, 50)
	assert.True(t, layout.Matches(commits))
	assert.True(t, layout.Matches(commits[:60]), "a shorter list that contains all computed rows")
	assert.False(t, layout.Matches(commits[:40]), "a list that doesn't contain all computed rows")
	assert.False(t, layout.Matches(commits[1:]), "a different list")
	assert.False(t, layout.Matches(nil))

	otherCommits := generateCommits(&utils.StringPool{}, 100)
	assert.False(t, layout.Matches(otherCommits), "other commit objects, even if they have the same hashes")
}
