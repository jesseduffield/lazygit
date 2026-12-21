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
	cut := cutLines{}
	result := make([][]Pipe, 0, len(commits))
	for row := range commits {
		pipes = getNextPipes(pipes, commits, row, cut, layoutTestStyle, false)
		result = append(result, pipes)
	}
	return result
}

// Lists of commits for the tests of the layout. In the second one, many lines
// are cut, and other lines run through many of their arrows.
func layoutTestCommits() [][]*models.Commit {
	return [][]*models.Commit{
		generateCommits(&utils.StringPool{}, 600),
		generateCommitsWithManyLines(&utils.StringPool{}, 120, 5),
	}
}

func TestLayoutPipeSetsOfRandomWindows(t *testing.T) {
	for _, commits := range layoutTestCommits() {
		commits = commits[:500]
		expected := allPipeSets(commits)

		layout := newLayoutWithCheckpointInterval(layoutTestStyle, false, 16)
		rnd := rand.New(rand.NewSource(1))
		for range 300 {
			start := rnd.Intn(len(commits))
			end := start + rnd.Intn(min(40, len(commits)-start)+1)
			assert.Equal(t, expected[start:end], layout.PipeSets(commits, start, end), "rows %d to %d", start, end)
		}
	}
}

func TestLayoutPipeSetsOfGrowingList(t *testing.T) {
	for _, allCommits := range layoutTestCommits() {
		allCommits = allCommits[:600]

		layout := newLayoutWithCheckpointInterval(layoutTestStyle, false, 16)
		layout.PipeSets(allCommits[:5], 0, 5)
		for _, length := range []int{10, 50, 51, 200, 300, 450, 600} {
			// The list gets longer the way a list of commits does that is loaded
			// in batches: as a new list that shares its backing array with the
			// previous one. The rows near the end of a list can change when more
			// commits arrive, because lines that lead to commits far below are cut.
			commits := allCommits[:length]
			assert.True(t, layout.Matches(commits))
			assert.Equal(t, allPipeSets(commits)[length-10:length], layout.PipeSets(commits, length-10, length))
			middle := length / 2
			assert.Equal(t, allPipeSets(commits)[middle:middle+5], layout.PipeSets(commits, middle, middle+5))
		}

		// A copy of the same commits still matches
		copied := append([]*models.Commit{}, allCommits...)
		assert.True(t, layout.Matches(copied))
		assert.Equal(t, allPipeSets(allCommits)[100:120], layout.PipeSets(copied, 100, 120))
	}
}

func TestLayoutMatches(t *testing.T) {
	hashPool := &utils.StringPool{}
	commits := generateCommits(hashPool, 300)

	layout := NewLayout(layoutTestStyle, false)
	assert.False(t, layout.Matches(commits), "a new layout has no commits yet")

	// It keeps the first 50 rows, which depend on the commits up to 100 rows
	// below them
	layout.PipeSets(commits, 0, 50)
	assert.True(t, layout.Matches(commits))
	assert.True(t, layout.Matches(commits[:160]), "a shorter list that contains all commits that the kept rows depend on")
	assert.False(t, layout.Matches(commits[:140]), "a list that doesn't contain all commits that the kept rows depend on")
	assert.False(t, layout.Matches(commits[1:]), "a different list")
	assert.False(t, layout.Matches(nil))

	otherCommits := generateCommits(&utils.StringPool{}, 300)
	assert.False(t, layout.Matches(otherCommits), "other commit objects, even if they have the same hashes")
}
