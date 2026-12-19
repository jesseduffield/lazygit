package models

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestCurrentBranchCommits(t *testing.T) {
	hashes := func(commits []*Commit) []string {
		return lo.Map(commits, func(commit *Commit, _ int) string { return commit.Hash() })
	}

	t.Run("all commits on the current branch", func(t *testing.T) {
		list := makeTestCommits("a", "b", "c")
		branchCommits := NewCurrentBranchCommits(list)
		assert.Equal(t, []string{"a", "b", "c"}, hashes(branchCommits.Commits))
		assert.Equal(t, []int{0, 1, 2, 3}, lo.Map([]int{0, 1, 2, 3}, func(i int, _ int) int { return branchCommits.IndexOf(i) }))
		assert.Equal(t, []int{0, 1, 2, 3}, lo.Map([]int{0, 1, 2, 3}, func(i int, _ int) int { return branchCommits.ListIndex(i) }))
	})

	t.Run("commits of other branches in between", func(t *testing.T) {
		list := []*Commit{
			makeTestCommitOfOtherBranch("x"),
			makeTestCommit("a"),
			makeTestCommitOfOtherBranch("y"),
			makeTestCommit("b"),
			makeTestCommitOfOtherBranch("z"),
		}
		branchCommits := NewCurrentBranchCommits(list)
		assert.Equal(t, []string{"a", "b"}, hashes(branchCommits.Commits))
		// The index of a commit of another branch becomes the index of the
		// next commit of the current branch
		assert.Equal(t, []int{0, 0, 1, 1, 2, 2}, lo.Map([]int{0, 1, 2, 3, 4, 5}, func(i int, _ int) int { return branchCommits.IndexOf(i) }))
		assert.Equal(t, []int{1, 3, 5}, lo.Map([]int{0, 1, 2}, func(i int, _ int) int { return branchCommits.ListIndex(i) }))
	})
}
