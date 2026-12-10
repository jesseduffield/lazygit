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
// A Layout isn't safe for concurrent use.
type Layout struct {
	getStyle           func(c *models.Commit) *style.TextStyle
	checkpointInterval int

	// The commits that the rows computed so far are for
	commits []*models.Commit

	// The pipes of the rows 0, checkpointInterval, 2*checkpointInterval, and
	// so on, as far as the layout has computed them
	checkpoints [][]Pipe
	// How many rows the layout has computed, and the pipes of the last of them
	computedRows int
	lastPipes    []Pipe

	// The rows that PipeSets returned last
	windowStart int
	window      [][]Pipe
}

func NewLayout(getStyle func(c *models.Commit) *style.TextStyle) *Layout {
	return newLayoutWithCheckpointInterval(getStyle, defaultCheckpointInterval)
}

func newLayoutWithCheckpointInterval(getStyle func(c *models.Commit) *style.TextStyle, checkpointInterval int) *Layout {
	return &Layout{
		getStyle:           getStyle,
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
	if len(commits) == 0 || len(self.commits) == 0 || len(commits) < self.computedRows {
		return false
	}

	if &commits[0] == &self.commits[0] {
		return true
	}

	// The commits might have been copied to a new list
	if self.computedRows == 0 {
		return false
	}
	for i := range self.computedRows {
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

	if start >= self.windowStart && end <= self.windowStart+len(self.window) {
		return self.window[start-self.windowStart : end-self.windowStart]
	}

	// Start from the last row above start whose pipes we have
	row, pipes := self.lastKnownRowBefore(start)
	if row == -1 && end > 0 {
		pipes = startPipes(commits)
	}

	result := make([][]Pipe, 0, end-start)
	if row >= start {
		result = append(result, pipes)
	}
	for row+1 < end {
		row++
		pipes = getNextPipes(pipes, commits[row], self.getStyle)
		if row == self.computedRows {
			if row%self.checkpointInterval == 0 {
				self.checkpoints = append(self.checkpoints, pipes)
			}
			self.computedRows++
			self.lastPipes = pipes
		}
		if row >= start {
			result = append(result, pipes)
		}
	}

	self.windowStart = start
	self.window = result
	return result
}

// lastKnownRowBefore returns the last row above row whose pipes the layout
// kept, and its pipes. It returns -1 if there is no such row.
func (self *Layout) lastKnownRowBefore(row int) (int, []Pipe) {
	switch {
	case row == 0 || self.computedRows == 0:
		return -1, nil
	case row-1 < self.computedRows:
		checkpoint := (row - 1) / self.checkpointInterval
		return checkpoint * self.checkpointInterval, self.checkpoints[checkpoint]
	default:
		return self.computedRows - 1, self.lastPipes
	}
}

// The pipes above the first row: a single pipe that leads to the first commit
func startPipes(commits []*models.Commit) []Pipe {
	return []Pipe{{fromPos: 0, toPos: 0, fromHash: &StartCommitHash, toHash: commits[0].HashPtr(), kind: STARTS, style: &style.FgDefault}}
}
