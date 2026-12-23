package graph

import (
	"cmp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type PipeKind uint8

const (
	TERMINATES PipeKind = iota
	STARTS
	CONTINUES
	// Comes from above, and ends in a down arrow: the line is cut, because
	// the commit that it leads to is far below
	ARROW_DOWN
	// Starts with an up arrow, and goes on down: a line that was cut comes
	// back shortly above the commit that it leads to
	ARROW_UP
)

// A line that leads to a commit at least this many rows below the commit it
// comes from is cut: it ends in an arrow arrowLength rows below its commit,
// and comes back with an arrow arrowLength rows above the other one. Lines that
// span hundreds of rows would otherwise run side by side in repositories with
// a busy history, and make the graph hundreds of columns wide. If another line
// would run through an arrow, the arrow is one row closer to its commit.
const (
	cutLineLength = 105
	arrowLength   = 5
)

// The number of rows below a row whose commits decide what the row looks like
const lookahead = cutLineLength - arrowLength

// FinalRowCount returns how many rows of the graph of numCommits commits look
// the same however many commits are appended to them: those that have all the
// commits below them that decide what they look like
func FinalRowCount(numCommits int) int {
	return max(0, numCommits-lookahead)
}

// The lines that were cut and are still to come back, by the commit they lead
// to
type cutLines map[*string][]cutLine

type cutLine struct {
	fromHash *string
	style    *style.TextStyle
}

func (self cutLines) clone() cutLines {
	result := make(cutLines, len(self))
	for hash, lines := range self {
		result[hash] = lines
	}
	return result
}

// A line that was cut and comes back in a row
type returningLine struct {
	toHash *string
	cutLine
}

// returningTo returns the single line that comes back for the cut lines that
// lead to commits[row], if any lines that lead there were cut
func (self cutLines) returningTo(commits []*models.Commit, row int) []returningLine {
	if row >= len(commits) {
		return nil
	}
	target := commits[row].HashPtr()
	lines := self[target]
	if len(lines) == 0 {
		return nil
	}
	return []returningLine{{toHash: target, cutLine: lines[0]}}
}

type Pipe struct {
	fromHash *string
	toHash   *string
	style    *style.TextStyle
	fromPos  int16
	toPos    int16
	kind     PipeKind
}

var (
	highlightStyle      = style.FgLightWhite.SetBold()
	EmptyTreeCommitHash = models.EmptyTreeCommitHash
	StartCommitHash     = "START"
)

func (self Pipe) left() int16 {
	return min(self.fromPos, self.toPos)
}

func (self Pipe) right() int16 {
	return max(self.fromPos, self.toPos)
}

func RenderCommitGraph(commits []*models.Commit, selectedCommitHashPtr *string, getStyle func(c *models.Commit) *style.TextStyle, symbolSet SymbolSet) []string {
	pipeSets := GetPipeSets(commits, getStyle)
	if len(pipeSets) == 0 {
		return nil
	}

	lines := RenderAux(pipeSets, commits, selectedCommitHashPtr, symbolSet)

	return lines
}

func GetPipeSets(commits []*models.Commit, getStyle func(c *models.Commit) *style.TextStyle) [][]Pipe {
	if len(commits) == 0 {
		return nil
	}

	return NewLayout(getStyle, false).PipeSets(commits, 0, len(commits))
}

func RenderAux(pipeSets [][]Pipe, commits []*models.Commit, selectedCommitHashPtr *string, symbolSet SymbolSet) []string {
	maxProcs := runtime.GOMAXPROCS(0)

	// splitting up the rendering of the graph into multiple goroutines allows us to render the graph in parallel
	chunks := make([][]string, maxProcs)
	perProc := len(pipeSets) / maxProcs

	wg := sync.WaitGroup{}
	wg.Add(maxProcs)

	for i := range maxProcs {
		go utils.Safe(func() {
			from := i * perProc
			to := (i + 1) * perProc
			if i == maxProcs-1 {
				to = len(pipeSets)
			}
			innerLines := make([]string, 0, to-from)
			for j, pipeSet := range pipeSets[from:to] {
				k := from + j
				var prevCommit *models.Commit
				if k > 0 {
					prevCommit = commits[k-1]
				}
				line := renderPipeSet(pipeSet, selectedCommitHashPtr, prevCommit, commits[k].IsMerge(), symbolSet)
				innerLines = append(innerLines, line)
			}
			chunks[i] = innerLines
			wg.Done()
		})
	}

	wg.Wait()

	return lo.Flatten(chunks)
}

// getNextPipes returns the pipes of the row of commits[row], given those of the
// row above it. It cuts the lines that lead to commits far below, and lets them
// come back shortly above those commits; cut holds the lines that it cut and
// that are still to come back, and getNextPipes updates it. If firstParentOnly
// is true, a merge commit has a line only to its first parent, as in the graph
// of git log --first-parent.
//
// An arrow is hard to see if another line runs through its cell. So if that
// would happen to a down arrow in the next row, getNextPipes ends the line in
// this row instead; if it would happen to an up arrow in this row, the line
// comes back in the next row instead. It does so only if no other line runs
// through the arrow in the row that it moves to.
func getNextPipes(
	prevPipes []Pipe,
	commits []*models.Commit,
	row int,
	cut cutLines,
	getStyle func(c *models.Commit) *style.TextStyle,
	firstParentOnly bool,
) []Pipe {
	// If lines that lead to the commit arrowLength-1 rows below are still to
	// come back, the row above postponed them
	postponed := cut.returningTo(commits, row+arrowLength-1)
	due := cut.returningTo(commits, row+arrowLength)
	pipes := layoutRow(prevPipes, commits, row, nil, slices.Concat(postponed, due), getStyle, firstParentOnly)

	var cutEarly []Pipe
	if slices.ContainsFunc(pipes, func(pipe Pipe) bool { return isCutIn(commits, row+1, pipe) }) {
		next := layoutRow(pipes, commits, row+1, nil, cut.returningTo(commits, row+1+arrowLength), getStyle, firstParentOnly)
		cutEarly = lo.Filter(next, func(pipe Pipe, _ int) bool {
			return pipe.kind == ARROW_DOWN && isRunThrough(next, pipe)
		})
	}
	postpone := len(due) > 0 && isRunThrough(pipes, findPipe(pipes, ARROW_UP, due[0].fromHash, due[0].toHash))

	// Move the arrows, and leave those in place that another line would run
	// through after the move
	for len(cutEarly) > 0 || postpone {
		returning := postponed
		if !postpone {
			returning = slices.Concat(postponed, due)
		}
		moved := layoutRow(prevPipes, commits, row, cutEarly, returning, getStyle, firstParentOnly)

		cutEarlyStill := lo.Filter(cutEarly, func(pipe Pipe, _ int) bool {
			return !isRunThrough(moved, findPipe(moved, ARROW_DOWN, pipe.fromHash, pipe.toHash))
		})
		postponeStill := false
		if postpone {
			next := layoutRow(moved, commits, row+1, nil,
				slices.Concat(due, cut.returningTo(commits, row+1+arrowLength)), getStyle, firstParentOnly)
			postponeStill = !isRunThrough(next, findPipe(next, ARROW_UP, due[0].fromHash, due[0].toHash))
		}

		if len(cutEarlyStill) == len(cutEarly) && postponeStill == postpone {
			pipes = moved
			break
		}
		cutEarly, postpone = cutEarlyStill, postponeStill
	}

	for _, pipe := range pipes {
		switch pipe.kind {
		case ARROW_DOWN:
			cut[pipe.toHash] = append(cut[pipe.toHash], cutLine{fromHash: pipe.fromHash, style: pipe.style})
		case ARROW_UP:
			delete(cut, pipe.toHash)
		case TERMINATES, STARTS, CONTINUES:
		}
	}

	return pipes
}

// isCutIn says whether a line ends in a down arrow in the given row, because
// it comes from the commit arrowLength rows above and leads to a commit far
// below. Near the end of the list, we don't know how far below the commit is,
// so the line goes on.
func isCutIn(commits []*models.Commit, row int, pipe Pipe) bool {
	start := row - arrowLength
	return start >= 0 && start+cutLineLength <= len(commits) &&
		equalHashes(pipe.fromHash, commits[start].HashPtr()) &&
		!equalHashes(pipe.toHash, commits[row].HashPtr()) &&
		!slices.ContainsFunc(commits[start+1:start+cutLineLength],
			func(c *models.Commit) bool { return equalHashes(c.HashPtr(), pipe.toHash) })
}

// The pipe of the given kind for the line from one commit to another
func findPipe(pipes []Pipe, kind PipeKind, fromHash *string, toHash *string) Pipe {
	index := slices.IndexFunc(pipes, func(pipe Pipe) bool {
		return pipe.kind == kind && equalHashes(pipe.fromHash, fromHash) && equalHashes(pipe.toHash, toHash)
	})
	return pipes[index]
}

// Whether another pipe of a row draws in the cell of the given arrow
func isRunThrough(pipes []Pipe, arrow Pipe) bool {
	return slices.ContainsFunc(pipes, func(pipe Pipe) bool {
		return pipe != arrow && pipe.left() <= arrow.toPos && arrow.toPos <= pipe.right()
	})
}

// layoutRow returns the pipes of the row of commits[row], given those of the
// row above it. Besides the lines that isCutIn says, it cuts those of cutEarly;
// the returning lines come back in this row. For firstParentOnly, see
// getNextPipes.
func layoutRow(
	prevPipes []Pipe,
	commits []*models.Commit,
	row int,
	cutEarly []Pipe,
	returning []returningLine,
	getStyle func(c *models.Commit) *style.TextStyle,
	firstParentOnly bool,
) []Pipe {
	commit := commits[row]

	// a pipe that terminated in the previous line has no bearing on the current line
	// so we'll filter those out. The same goes for a pipe that ended in an arrow,
	// and for the pipe from a root commit to the empty tree, because no commit
	// comes after a root commit.
	currentPipes := lo.Filter(prevPipes, func(pipe Pipe, _ int) bool {
		return pipe.kind != TERMINATES && pipe.kind != ARROW_DOWN && !equalHashes(pipe.toHash, &EmptyTreeCommitHash)
	})

	isCutHere := func(pipe Pipe) bool {
		return isCutIn(commits, row, pipe) || slices.ContainsFunc(cutEarly, func(early Pipe) bool {
			return equalHashes(early.fromHash, pipe.fromHash) && equalHashes(early.toHash, pipe.toHash)
		})
	}

	maxPos := int16(-1)
	for _, pipe := range currentPipes {
		maxPos = max(maxPos, pipe.toPos)
	}

	newPipes := make([]Pipe, 0, len(currentPipes)+len(commit.ParentPtrs()))
	// start by assuming that we've got a brand new commit not related to any preceding commit.
	// (this only happens when we're doing `git log --all`). These will be tacked onto the far end.
	pos := maxPos + 1
	for _, pipe := range currentPipes {
		if equalHashes(pipe.toHash, commit.HashPtr()) {
			// turns out this commit does have a descendant so we'll place it right under the first instance
			pos = pipe.toPos
			break
		}
	}

	// a taken spot is one where a current pipe is ending on
	takenSpots := columnSet{}
	// a traversed spot is one where a current pipe is starting on, ending on, or passing through
	traversedSpots := columnSet{}

	var toHash *string
	if commit.IsFirstCommit() {
		toHash = &EmptyTreeCommitHash
	} else {
		toHash = commit.ParentPtrs()[0]
	}
	newPipes = append(newPipes, Pipe{
		fromPos:  pos,
		toPos:    pos,
		fromHash: commit.HashPtr(),
		toHash:   toHash,
		kind:     STARTS,
		style:    getStyle(commit),
	})

	traversedSpotsForContinuingPipes := columnSet{}
	for _, pipe := range currentPipes {
		if !equalHashes(pipe.toHash, commit.HashPtr()) {
			traversedSpotsForContinuingPipes.add(pipe.toPos)
		}
	}

	// Spots only ever get added to these sets, so the first spot that is
	// available can only move to the right. Searching on from the last one
	// we found saves us from scanning all spots to its left again for
	// every pipe.
	nextAvailablePosForContinuingPipe := int16(0)
	getNextAvailablePosForContinuingPipe := func() int16 {
		for traversedSpots.includes(nextAvailablePosForContinuingPipe) {
			nextAvailablePosForContinuingPipe++
		}
		return nextAvailablePosForContinuingPipe
	}

	nextAvailablePosForNewPipe := int16(0)
	getNextAvailablePosForNewPipe := func() int16 {
		// a newly created pipe is not allowed to end on a spot that's already taken,
		// nor on a spot that's been traversed by a continuing pipe.
		for takenSpots.includes(nextAvailablePosForNewPipe) ||
			traversedSpotsForContinuingPipes.includes(nextAvailablePosForNewPipe) {
			nextAvailablePosForNewPipe++
		}
		return nextAvailablePosForNewPipe
	}

	traverse := func(from, to int16) {
		left, right := from, to
		if left > right {
			left, right = right, left
		}
		for i := left; i <= right; i++ {
			traversedSpots.add(i)
		}
		takenSpots.add(to)
	}

	for _, pipe := range currentPipes {
		if equalHashes(pipe.toHash, commit.HashPtr()) {
			// terminating here
			newPipes = append(newPipes, Pipe{
				fromPos:  pipe.toPos,
				toPos:    pos,
				fromHash: pipe.fromHash,
				toHash:   pipe.toHash,
				kind:     TERMINATES,
				style:    pipe.style,
			})
			traverse(pipe.toPos, pos)
		} else if isCutHere(pipe) {
			newPipes = append(newPipes, Pipe{
				fromPos:  pipe.toPos,
				toPos:    pipe.toPos,
				fromHash: pipe.fromHash,
				toHash:   pipe.toHash,
				kind:     ARROW_DOWN,
				style:    pipe.style,
			})
			traverse(pipe.toPos, pipe.toPos)
		} else if pipe.toPos < pos {
			// continuing here
			availablePos := getNextAvailablePosForContinuingPipe()
			newPipes = append(newPipes, Pipe{
				fromPos:  pipe.toPos,
				toPos:    availablePos,
				fromHash: pipe.fromHash,
				toHash:   pipe.toHash,
				kind:     CONTINUES,
				style:    pipe.style,
			})
			traverse(pipe.toPos, availablePos)
		}
	}

	if commit.IsMerge() && !firstParentOnly {
		for _, parent := range commit.ParentPtrs()[1:] {
			availablePos := getNextAvailablePosForNewPipe()
			// need to act as if continuing pipes are going to continue on the same line.
			newPipes = append(newPipes, Pipe{
				fromPos:  pos,
				toPos:    availablePos,
				fromHash: commit.HashPtr(),
				toHash:   parent,
				kind:     STARTS,
				style:    getStyle(commit),
			})

			takenSpots.add(availablePos)
		}
	}

	for _, line := range returning {
		availablePos := getNextAvailablePosForNewPipe()
		newPipes = append(newPipes, Pipe{
			fromPos:  availablePos,
			toPos:    availablePos,
			fromHash: line.fromHash,
			toHash:   line.toHash,
			kind:     ARROW_UP,
			style:    line.style,
		})
		takenSpots.add(availablePos)
	}

	for _, pipe := range currentPipes {
		if !equalHashes(pipe.toHash, commit.HashPtr()) && pipe.toPos > pos && !isCutHere(pipe) {
			// continuing on, potentially moving left to fill in a blank spot
			last := pipe.toPos
			for i := pipe.toPos; i > pos; i-- {
				if takenSpots.includes(i) || traversedSpots.includes(i) {
					break
				}
				last = i
			}
			newPipes = append(newPipes, Pipe{
				fromPos:  pipe.toPos,
				toPos:    last,
				fromHash: pipe.fromHash,
				toHash:   pipe.toHash,
				kind:     CONTINUES,
				style:    pipe.style,
			})
			traverse(pipe.toPos, last)
		}
	}

	// not efficient but doing it for now: sorting my pipes by toPos, then by kind
	slices.SortFunc(newPipes, func(a, b Pipe) int {
		if a.toPos == b.toPos {
			return cmp.Compare(a.kind, b.kind)
		}
		return cmp.Compare(a.toPos, b.toPos)
	})

	return newPipes
}

// A set of columns of the graph
type columnSet struct {
	words []uint64
}

func (self *columnSet) add(column int16) {
	word := int(column) / 64
	if word >= len(self.words) {
		self.words = append(self.words, make([]uint64, word+1-len(self.words))...)
	}
	self.words[word] |= 1 << (column % 64)
}

func (self *columnSet) includes(column int16) bool {
	word := int(column) / 64
	return word < len(self.words) && self.words[word]&(1<<(column%64)) != 0
}

func renderPipeSet(
	pipes []Pipe,
	selectedCommitHashPtr *string,
	prevCommit *models.Commit,
	isMerge bool,
	symbolSet SymbolSet,
) string {
	maxPos := int16(0)
	commitPos := int16(0)
	for _, pipe := range pipes {
		if pipe.kind == STARTS {
			commitPos = pipe.fromPos
		} else if pipe.kind == TERMINATES {
			commitPos = pipe.toPos
		}

		if pipe.right() > maxPos {
			maxPos = pipe.right()
		}
	}

	cells := lo.Map(lo.Range(int(maxPos)+1), func(i int, _ int) *Cell {
		return &Cell{cellType: CONNECTION, style: &style.FgDefault}
	})

	renderPipe := func(pipe *Pipe, style *style.TextStyle, overrideRightStyle bool) {
		left := pipe.left()
		right := pipe.right()

		if left != right {
			for i := left + 1; i < right; i++ {
				cells[i].setHorizontal(style, overrideRightStyle)
			}
			cells[left].setRight(style, overrideRightStyle)
			cells[right].setLeft(style)
		}

		if pipe.kind == STARTS || pipe.kind == CONTINUES {
			cells[pipe.toPos].setDown(style, lineTowards(pipe.toPos, pipe.fromPos))
		}
		if pipe.kind == TERMINATES || pipe.kind == CONTINUES {
			cells[pipe.fromPos].setUp(style, lineTowards(pipe.fromPos, pipe.toPos))
		}
		switch pipe.kind {
		case ARROW_DOWN:
			cells[pipe.toPos].setUp(style, straightLine).setType(DOWN_ARROW)
		case ARROW_UP:
			cells[pipe.toPos].setDown(style, straightLine).setType(UP_ARROW)
		case TERMINATES, STARTS, CONTINUES:
		}
	}

	// we don't want to highlight two commits if they're contiguous. We only want
	// to highlight multiple things if there's an actual visible pipe involved.
	highlight := true
	if prevCommit != nil && equalHashes(prevCommit.HashPtr(), selectedCommitHashPtr) {
		highlight = false
		for _, pipe := range pipes {
			if equalHashes(pipe.fromHash, selectedCommitHashPtr) && (pipe.kind != TERMINATES || pipe.fromPos != pipe.toPos) {
				highlight = true
			}
		}
	}

	// so we have our commit pos again, now it's time to build the cells.
	// we'll handle the one that's sourced from our selected commit last so that it can override the other cells.
	selectedPipes, nonSelectedPipes := utils.Partition(pipes, func(pipe Pipe) bool {
		return highlight && equalHashes(pipe.fromHash, selectedCommitHashPtr)
	})

	for _, pipe := range nonSelectedPipes {
		if pipe.kind == STARTS {
			renderPipe(&pipe, pipe.style, true)
		}
	}

	for _, pipe := range nonSelectedPipes {
		if pipe.kind == STARTS {
			continue
		}
		if pipe.kind == TERMINATES && pipe.fromPos == commitPos && pipe.toPos == commitPos {
			// Record this line without drawing it, so that the commit symbol
			// keeps the style of the commit itself. The branch drawing commit
			// symbols connect to it. The pipe from above the first commit
			// doesn't come from a commit, so it has no line.
			if !equalHashes(pipe.fromHash, &StartCommitHash) {
				cells[commitPos].up = straightLine
			}
			continue
		}
		renderPipe(&pipe, pipe.style, false)
	}

	// Box drawing characters can't show every combination of lines in a cell,
	// so the cells that the selected commit's lines run through horizontally
	// show only those lines. A cell that such a line only runs through
	// vertically keeps the other lines, because they combine with a vertical
	// line, and so does the cell of the commit, whose symbol replaces the
	// lines in it. The branch drawing symbols can show every combination, so
	// they keep the other lines everywhere.
	if symbolSet == BoxDrawingSymbols {
		for _, pipe := range selectedPipes {
			if pipe.left() == pipe.right() {
				continue
			}
			for i := pipe.left(); i <= pipe.right(); i++ {
				if i != commitPos {
					cells[i].reset()
				}
			}
		}
	}
	for _, pipe := range selectedPipes {
		renderPipe(&pipe, &highlightStyle, true)
		if pipe.toPos == commitPos {
			cells[pipe.toPos].setStyle(&highlightStyle)
		}
	}

	// The pipe from a root commit to the empty tree gives the commit symbol the
	// style of the commit, but there is no line below a root commit
	for _, pipe := range pipes {
		if pipe.kind == STARTS && equalHashes(pipe.toHash, &EmptyTreeCommitHash) {
			cells[pipe.toPos].down = noLine
		}
	}

	// Where a line of the selected commit crosses the vertical line of another
	// commit, draw it over that line, so that it reads as one line. The
	// vertical line visibly continues above and below. A vertical line in a
	// cell that doesn't have the highlight style belongs to another commit.
	if symbolSet == BranchDrawingSymbols {
		for _, pipe := range selectedPipes {
			for i := pipe.left() + 1; i < pipe.right(); i++ {
				cell := cells[i]
				if cell.up == straightLine && cell.down == straightLine && cell.style != &highlightStyle {
					cell.horizontalOnTop = true
					cell.style = &highlightStyle
				}
			}
		}
	}

	cType := COMMIT
	if isMerge {
		cType = MERGE
	}

	cells[commitPos].setType(cType)

	// using a string builder here for the sake of performance
	writer := &strings.Builder{}
	writer.Grow(len(cells) * 2)
	for _, cell := range cells {
		cell.render(writer, symbolSet)
	}
	return writer.String()
}

// The course of a line through the top or bottom edge of the cell at pos,
// given the column of the pipe's other end
func lineTowards(pos, otherPos int16) verticalLine {
	switch {
	case otherPos < pos:
		return lineToLeft
	case otherPos > pos:
		return lineToRight
	default:
		return straightLine
	}
}

func equalHashes(a, b *string) bool {
	// if our selectedCommitHashPtr is nil, there is no selected commit
	if a == nil || b == nil {
		return false
	}

	// We know that all hashes are stored in the pool, so we can compare their addresses
	return a == b
}
