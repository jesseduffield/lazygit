package graph

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
)

// Of the rows that a Layout has computed, it keeps the pipes of every
// checkpointInterval-th row.
const defaultCheckpointInterval = 256

// Layout computes the pipes of the rows of a commit graph when they are needed.
// The pipes of a row follow from those of the row above it, so the pipes of a
// row can only be computed after those of all rows above it. In a repository
// with a million commits and hundreds of lines in each row, keeping the pipes
// of all rows would take gigabytes, so a Layout keeps only those of every
// checkpointInterval-th row and computes the rows in between again from there.
// It also keeps the pipes of the rows that it returned last, because they are
// usually the ones that are asked for next.
//
// What a row looks like also depends on the commits up to lookahead rows below
// it, which may not be loaded yet. The layout keeps only rows whose commits
// below are all there.
//
// A Layout isn't safe for concurrent use.
type Layout struct {
	getStyle func(c *models.Commit) *style.TextStyle
	// Whether a merge commit has a line only to its first parent, as in the
	// graph of git log --first-parent
	firstParentOnly    bool
	checkpointInterval int

	// The commits that the rows computed so far are for
	commits []*models.Commit

	// The state after the rows 0, checkpointInterval, 2*checkpointInterval,
	// and so on, as far as the layout has computed them. Their cut lines are
	// never modified.
	checkpoints []layoutState
	// How many rows the layout has computed, and the state after the last of
	// them. Its cut lines are modified as the layout computes more rows.
	computedRows int
	last         layoutState

	// The rows that PipeSets returned last, and the number of commits in the
	// list that they were computed for
	windowStart      int
	windowListLength int
	window           [][]Pipe
}

// The state of a graph after a row: the pipes of the row, and the lines that
// were cut above it and are still to come back
type layoutState struct {
	pipes []Pipe
	cut   cutLines
}

func NewLayout(getStyle func(c *models.Commit) *style.TextStyle, firstParentOnly bool) *Layout {
	return newLayoutWithCheckpointInterval(getStyle, firstParentOnly, defaultCheckpointInterval)
}

func newLayoutWithCheckpointInterval(getStyle func(c *models.Commit) *style.TextStyle, firstParentOnly bool, checkpointInterval int) *Layout {
	return &Layout{
		getStyle:           getStyle,
		firstParentOnly:    firstParentOnly,
		checkpointInterval: checkpointInterval,
	}
}

// Matches reports whether the rows that the layout has computed so far are
// also the first rows of the graph of commits. This is the case if commits
// starts with the commits that the layout computed the rows for; for example,
// if more commits were appended to them. Lists of commits are never modified,
// only replaced or appended to, so if commits shares its first element with
// the commits of the layout, they are the same list or an extension of it.
func (self *Layout) Matches(commits []*models.Commit) bool {
	// The commits that the rows computed so far depend on
	dependedOn := 0
	if self.computedRows > 0 {
		dependedOn = min(len(self.commits), self.computedRows+lookahead)
	}
	if len(commits) == 0 || len(self.commits) == 0 || len(commits) < dependedOn {
		return false
	}

	if &commits[0] == &self.commits[0] {
		return true
	}

	// The commits might have been copied to a new list
	if self.computedRows == 0 {
		return false
	}
	for i := range dependedOn {
		if commits[i] != self.commits[i] {
			return false
		}
	}
	return true
}

// PipeSets returns the pipes of the rows from start to end (exclusive) of the
// graph of commits. Unless the layout is new, Matches must be true for commits.
func (self *Layout) PipeSets(commits []*models.Commit, start int, end int) [][]Pipe {
	self.commits = commits

	if len(commits) == self.windowListLength && start >= self.windowStart && end <= self.windowStart+len(self.window) {
		return self.window[start-self.windowStart : end-self.windowStart]
	}

	// Start from the last row above start whose state we have
	row, state, isLast := self.lastKnownStateBefore(start)
	if row == -1 && end > 0 {
		state = layoutState{pipes: startPipes(commits), cut: cutLines{}}
	}

	result := make([][]Pipe, 0, end-start)
	if row >= start {
		result = append(result, state.pipes)
	}
	for row+1 < end {
		row++
		keep := row == self.computedRows && row+lookahead < len(commits)
		if isLast && !keep {
			// From here on, we compute rows that we don't keep, so the state
			// after the last row that we kept mustn't change
			state.cut = state.cut.clone()
			isLast = false
		}
		state.pipes = getNextPipes(state.pipes, commits, row, state.cut, self.getStyle, self.firstParentOnly)
		if keep {
			if row%self.checkpointInterval == 0 {
				self.checkpoints = append(self.checkpoints, layoutState{pipes: state.pipes, cut: state.cut.clone()})
			}
			self.computedRows++
			self.last = state
			isLast = true
		}
		if row >= start {
			result = append(result, state.pipes)
		}
	}

	self.windowStart = start
	self.windowListLength = len(commits)
	self.window = result
	return result
}

// lastKnownStateBefore returns the last row above row whose state the layout
// kept, and its state. It returns -1 if there is no such row. isLast says
// whether the state is the one after the last row that the layout computed,
// which changes as it computes more rows; otherwise, the caller may change it.
func (self *Layout) lastKnownStateBefore(row int) (int, layoutState, bool) {
	switch {
	case row == 0 || self.computedRows == 0:
		return -1, layoutState{}, false
	case row-1 < self.computedRows:
		checkpointIdx := (row - 1) / self.checkpointInterval
		checkpoint := self.checkpoints[checkpointIdx]
		return checkpointIdx * self.checkpointInterval, layoutState{pipes: checkpoint.pipes, cut: checkpoint.cut.clone()}, false
	default:
		return self.computedRows - 1, self.last, true
	}
}

// The pipes above the first row: a single pipe that leads to the first commit
func startPipes(commits []*models.Commit) []Pipe {
	return []Pipe{{fromPos: 0, toPos: 0, fromHash: &StartCommitHash, toHash: commits[0].HashPtr(), kind: STARTS, style: &style.FgDefault}}
}
