package presentation

import (
	"slices"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/branchstack"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/samber/lo"
)

// CommitListCache keeps what a panel that shows commits computes from its
// lists of commits, so that it doesn't have to compute it again for every
// render.
//
// Lists of commits are never modified, only replaced, or replaced by a longer
// list that starts with the same commits when more commits arrive. So a list
// that is still the same slice hasn't changed.
//
// A CommitListCache must only be used on the UI thread, which is where lists
// are rendered.
type CommitListCache struct {
	graph         graphLayoutCache
	widths        columnWidthsCache
	merged        mergedCommitsCache
	otherBranches otherBranchesCache
}

func NewCommitListCache() *CommitListCache {
	return &CommitListCache{
		graph: graphLayoutCache{authorColorsVersion: authors.ColorsVersion()},
	}
}

// graphLayoutCache keeps the layouts of the commit graphs that a panel shows:
// one, or two in a divergence view
type graphLayoutCache struct {
	layouts []*graph.Layout

	// The pipes have the colors of the authors of the commits they start at,
	// so they are only good for as long as these colors don't change
	authorColorsVersion int
}

// pipeSets returns the pipes of the rows from start to end (exclusive) of the
// graph of commits
func (self *graphLayoutCache) pipeSets(commits []*models.Commit, start int, end int) [][]graph.Pipe {
	if self.authorColorsVersion != authors.ColorsVersion() {
		self.layouts = nil
		self.authorColorsVersion = authors.ColorsVersion()
	}

	layoutIdx := slices.IndexFunc(self.layouts, func(layout *graph.Layout) bool {
		return layout.Matches(commits)
	})
	var layout *graph.Layout
	if layoutIdx >= 0 {
		layout = self.layouts[layoutIdx]
	} else {
		layout = graph.NewLayout(func(commit *models.Commit) *style.TextStyle {
			return authors.AuthorStyle(commit.AuthorName)
		}, false)
		// The layouts of the lists that the panel showed before are of no
		// further use
		if len(self.layouts) == 2 {
			self.layouts = self.layouts[1:]
		}
		self.layouts = append(self.layouts, layout)
	}

	return layout.PipeSets(commits, start, end)
}

// columnWidthsCache keeps the widths of the hash, bisect and action columns of
// the list that a panel shows
type columnWidthsCache struct {
	widths reservedColumnWidths

	// The commits that widths were measured for, and the settings that they
	// were measured with
	commits    []*models.Commit
	hashLength int
	bisectInfo *git_commands.BisectInfo
}

// get returns the widths of the hash, bisect and action columns for commits.
// If commits starts with the commits that it measured last time, it measures
// only the ones after them.
func (self *columnWidthsCache) get(
	commits []*models.Commit,
	hashLength int,
	bisectInfo *git_commands.BisectInfo,
) reservedColumnWidths {
	measured := self.commits
	if !extendsList(commits, measured) || hashLength != self.hashLength || bisectInfo != self.bisectInfo {
		self.widths = reservedColumnWidths{}
		measured = nil
	}

	self.widths.widen(commits[len(measured):], hashLength, bisectInfo)
	self.commits = commits
	self.hashLength = hashLength
	self.bisectInfo = bisectInfo
	return self.widths
}

// otherBranchesCache keeps whether the list that a panel shows has commits of
// other branches (see models.Commit.NotOnCurrentBranch)
type otherBranchesCache struct {
	found bool

	// The commits that were looked at
	commits []*models.Commit
}

// get returns whether commits has commits of other branches. If commits
// starts with the commits that it looked at last time, it looks only at the
// ones after them.
func (self *otherBranchesCache) get(commits []*models.Commit) bool {
	checked := self.commits
	if !extendsList(commits, checked) {
		self.found = false
		checked = nil
	}

	if !self.found {
		self.found = lo.SomeBy(commits[len(checked):], func(commit *models.Commit) bool { return commit.NotOnCurrentBranch })
	}
	self.commits = commits
	return self.found
}

// mergedCommitsCache keeps which commits of the list that a panel shows a
// local main branch contains, although their status doesn't say that they are
// merged
type mergedCommitsCache struct {
	merged *set.Set[string]

	// What merged was computed from
	commits      []*models.Commit
	branches     []*models.Branch
	mainBranches []string
}

// get returns the result of branchstack.CommitsMergedIntoLocalMainBranch,
// computing it only when one of its inputs changed. Lists of branches are
// never modified either, only replaced.
func (self *mergedCommitsCache) get(
	commits []*models.Commit,
	branches []*models.Branch,
	mainBranches []string,
) *set.Set[string] {
	if self.merged == nil || !sameList(commits, self.commits) ||
		!sameList(branches, self.branches) || !slices.Equal(mainBranches, self.mainBranches) {
		self.merged = branchstack.CommitsMergedIntoLocalMainBranch(commits, branches, mainBranches)
		self.commits = commits
		self.branches = branches
		self.mainBranches = slices.Clone(mainBranches)
	}

	return self.merged
}

// sameList reports whether a and b are the same slice
func sameList[T any](a []T, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// extendsList reports whether list starts with the elements of prefix because
// it is prefix with more elements appended to it, as when more commits arrive.
// It is false if prefix is empty.
func extendsList[T any](list []T, prefix []T) bool {
	return len(prefix) > 0 && len(list) >= len(prefix) && &list[0] == &prefix[0]
}
