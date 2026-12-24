package diff_renderer

// maxAlignmentCells is the largest table that align fills. Its time and memory
// grow with the product of the lengths of the two sequences, which gets out of
// hand for the very long lines of a minified file, for example.
const maxAlignmentCells = 1_000_000

// alignedRun is a run of consecutive items of two sequences that align matched
// up. In an equal run, both sequences have the same items; in the others, the
// items of a (from aStart to aEnd) were replaced with those of b. Either side of
// a run that isn't equal can be empty.
type alignedRun struct {
	equal        bool
	aStart, aEnd int
	bStart, bEnd int
}

// align finds out which items were removed from a, and which ones were added, to
// get b. The result covers both sequences in full, and no two runs of the same
// kind follow each other.
//
// Of the ways to get from a to b, it takes one that changes the fewest items,
// where starting another run of changes costs half as much as changing an item.
// This keeps it from splitting a change up around items that happen to be the
// same on both sides.
func align(a, b []int) []alignedRun {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	var runs []alignedRun
	add := func(equal bool, aLen, bLen int) {
		if aLen == 0 && bLen == 0 {
			return
		}
		if len(runs) == 0 || runs[len(runs)-1].equal != equal {
			next := alignedRun{equal: equal}
			if len(runs) > 0 {
				last := runs[len(runs)-1]
				next.aStart, next.aEnd = last.aEnd, last.aEnd
				next.bStart, next.bEnd = last.bEnd, last.bEnd
			}
			runs = append(runs, next)
		}
		runs[len(runs)-1].aEnd += aLen
		runs[len(runs)-1].bEnd += bLen
	}

	add(true, prefix, prefix)
	alignMiddle(a[prefix:len(a)-suffix], b[prefix:len(b)-suffix], add)
	add(true, suffix, suffix)
	return runs
}

type alignmentStep byte

const (
	stepKeep alignmentStep = iota
	stepRemove
	stepAdd
)

const (
	costOfChange = 2
	costOfRun    = 1
)

// alignMiddle aligns what is left of two sequences without the items that they
// have in common at the start and at the end. It passes the lengths of the runs
// to add, in order.
func alignMiddle(a, b []int, add func(equal bool, aLen, bLen int)) {
	if len(a) == 0 || len(b) == 0 || len(a)*len(b) > maxAlignmentCells {
		add(false, len(a), len(b))
		return
	}

	// steps holds, for each prefix of a and each prefix of b, the last step of the
	// cheapest way to get from one to the other
	columns := len(b) + 1
	steps := make([]alignmentStep, (len(a)+1)*columns)
	previous := make([]int, columns)
	current := make([]int, columns)
	costOfNext := func(cost int, lastStep alignmentStep) int {
		if lastStep == stepKeep {
			return cost + costOfChange + costOfRun
		}
		return cost + costOfChange
	}

	for j := 1; j < columns; j++ {
		steps[j] = stepAdd
		previous[j] = costOfNext(previous[j-1], steps[j-1])
	}
	for i := 1; i <= len(a); i++ {
		row, rowAbove := steps[i*columns:(i+1)*columns], steps[(i-1)*columns:i*columns]
		row[0] = stepRemove
		current[0] = costOfNext(previous[0], rowAbove[0])
		for j := 1; j < columns; j++ {
			cost, step := costOfNext(current[j-1], row[j-1]), stepAdd
			if c := costOfNext(previous[j], rowAbove[j]); c < cost {
				cost, step = c, stepRemove
			}
			if a[i-1] == b[j-1] && previous[j-1] < cost {
				cost, step = previous[j-1], stepKeep
			}
			current[j], row[j] = cost, step
		}
		previous, current = current, previous
	}

	path := make([]alignmentStep, 0, len(a)+len(b))
	for i, j := len(a), len(b); i > 0 || j > 0; {
		step := steps[i*columns+j]
		path = append(path, step)
		if step != stepAdd {
			i--
		}
		if step != stepRemove {
			j--
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		switch path[i] {
		case stepKeep:
			add(true, 1, 1)
		case stepRemove:
			add(false, 1, 0)
		case stepAdd:
			add(false, 0, 1)
		}
	}
}
