package presentation

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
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
	graph graphLayoutCache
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
		})
		// The layouts of the lists that the panel showed before are of no
		// further use
		if len(self.layouts) == 2 {
			self.layouts = self.layouts[1:]
		}
		self.layouts = append(self.layouts, layout)
	}

	return layout.PipeSets(commits, start, end)
}
