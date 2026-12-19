package models

import (
	"sort"

	"github.com/samber/lo"
)

// CurrentBranchCommits are the commits of the current branch in a list of
// commits. This is the whole list, unless the list is the whole git graph,
// which has the commits of other branches too (see Commit.NotOnCurrentBranch).
type CurrentBranchCommits struct {
	// The commits of the current branch, in the order of the list. The commits
	// after a commit are those that a rebase of the current branch has after
	// it.
	Commits []*Commit

	// The index in the list of each of Commits; nil if Commits is the list
	listIndices []int
	listLength  int
}

func NewCurrentBranchCommits(list []*Commit) *CurrentBranchCommits {
	if !lo.SomeBy(list, func(commit *Commit) bool { return commit.NotOnCurrentBranch }) {
		return &CurrentBranchCommits{Commits: list, listLength: len(list)}
	}

	result := &CurrentBranchCommits{listLength: len(list)}
	for i, commit := range list {
		if !commit.NotOnCurrentBranch {
			result.Commits = append(result.Commits, commit)
			result.listIndices = append(result.listIndices, i)
		}
	}
	return result
}

// IndexOf returns the index in Commits of the commit at the given index of the
// list. For a commit of another branch, it returns the index of the next commit
// of the current branch, and for the length of the list, the length of Commits.
func (self *CurrentBranchCommits) IndexOf(listIndex int) int {
	if self.listIndices == nil {
		return listIndex
	}
	return sort.SearchInts(self.listIndices, listIndex)
}

// ListIndex returns the index in the list of the commit at the given index of
// Commits, or the length of the list for the length of Commits
func (self *CurrentBranchCommits) ListIndex(index int) int {
	if self.listIndices == nil {
		return index
	}
	if index >= len(self.listIndices) {
		return self.listLength
	}
	return self.listIndices[index]
}
