package diff_renderer

import (
	"strings"

	"github.com/samber/lo"
)

// conflict is a conflict that wasn't resolved yet, as it appears in the combined
// diff of the file. It is collected from its first marker to its last one, because
// each of the two sides is shown as a diff against their common ancestor.
type conflict struct {
	// All lines, including the markers
	lines []contentLine
	// The section that the next line belongs to
	section *conflictSection

	ours, ancestor, theirs conflictSection
}

type conflictSection struct {
	// Whether the conflict has this section at all. The ancestor is only there with
	// merge.conflictStyle set to diff3 or zdiff3.
	exists bool
	// What the marker of the section says about where it comes from
	label string
	lines []contentLine
}

// addConflictLine adds a line to the current conflict, or starts a new one if the
// line is the first marker of a conflict. It returns false if the line isn't part of
// a conflict.
func (self *renderer) addConflictLine(line contentLine) bool {
	label, marker := "", byte(0)
	// The markers of a conflict are in none of the parents
	if len(line.signs) > 1 && strings.Trim(line.signs, "+") == "" {
		label, marker = parseConflictMarker(line.text)
	}

	if self.conflict == nil {
		if marker != '<' {
			return false
		}
		self.finishBlock()
		self.conflict = &conflict{}
	}

	conflict := self.conflict
	conflict.lines = append(conflict.lines, line)
	startSection := func(section *conflictSection) {
		section.exists = true
		section.label = label
		conflict.section = section
	}
	switch marker {
	case '<':
		startSection(&conflict.ours)
	case '|':
		startSection(&conflict.ancestor)
	case '=':
		startSection(&conflict.theirs)
	case '>':
		conflict.theirs.label = label
		self.conflict = nil
		self.writeConflict(conflict)
	default:
		conflict.section.lines = append(conflict.section.lines, line)
	}
	return true
}

// parseConflictMarker returns the character that a conflict marker consists of, and
// the label after it. The character is 0 if the line isn't a conflict marker.
func parseConflictMarker(text string) (label string, marker byte) {
	const markerLength = 7
	if len(text) < markerLength || !strings.Contains("<|=>", text[:1]) ||
		text[:markerLength] != strings.Repeat(text[:1], markerLength) {
		return "", 0
	}
	// Longer markers belong to a conflict within the common ancestor, which has
	// conflicts itself if it is the result of merging several ancestors
	if len(text) > markerLength && text[markerLength] != ' ' {
		return "", 0
	}
	return strings.TrimSpace(text[markerLength:]), text[0]
}

// finishConflict shows the lines of a conflict that we haven't seen the end of like
// those of any other combined diff
func (self *renderer) finishConflict() {
	if self.conflict == nil {
		return
	}
	lines := self.conflict.lines
	self.conflict = nil
	for _, line := range lines {
		self.addContentLine(line)
	}
}

func (self *renderer) writeConflict(conflict *conflict) {
	writeSide := func(title string, side conflictSection) {
		self.writeConflictHeader(title, side.label)
		if conflict.ancestor.exists {
			self.writeDiffWithAncestor(conflict.ancestor.lines, side.lines)
		} else {
			self.writeContentLines(self.shownAs(side.lines, addedLine), nil)
		}
	}
	writeSide(self.options.Tr.MergeConflictCurrentDiff, conflict.ours)
	writeSide(self.options.Tr.MergeConflictIncomingDiff, conflict.theirs)
	self.writeRow(styled(strings.Repeat("─", self.options.Width), self.palette.conflictEnd), false)
}

func (self *renderer) writeConflictHeader(title string, label string) {
	bar := self.palette.conflictHeader
	row := styled(" "+title, bar)
	if label != "" {
		row += styled(" "+label, self.palette.conflictHeaderNote)
	}
	self.writeRow(row+fillStyle(bar), false)
}

// writeDiffWithAncestor shows what one side of a conflict changed. All of the lines
// are in the file with the conflict, the ones of the ancestor as well, so each row
// stands for an added line of the combined diff.
func (self *renderer) writeDiffWithAncestor(ancestor, side []contentLine) {
	ids := map[string]int{}
	idsOfLines := func(lines []contentLine) []int {
		result := make([]int, len(lines))
		for i, line := range lines {
			id, ok := ids[line.text]
			if !ok {
				id = len(ids)
				ids[line.text] = id
			}
			result[i] = id
		}
		return result
	}

	for _, run := range align(idsOfLines(ancestor), idsOfLines(side)) {
		if run.equal {
			self.writeContentLines(self.shownAs(side[run.bStart:run.bEnd], contextLine), nil)
			continue
		}
		deleted := self.shownAs(ancestor[run.aStart:run.aEnd], deletedLine)
		added := self.shownAs(side[run.bStart:run.bEnd], addedLine)
		inDeleted, inAdded := compareLines(deleted, added)
		self.writeContentLines(deleted, inDeleted)
		self.writeContentLines(added, inAdded)
	}
}

// shownAs returns copies of the given lines that are shown as the given kind of
// line. Their + and - signs don't go with that, so they are replaced.
func (self *renderer) shownAs(lines []contentLine, kind lineKind) []contentLine {
	sign := lo.Ternary(self.palette.showSigns, signOfKind[kind], " ")
	return lo.Map(lines, func(line contentLine, _ int) contentLine {
		line.shownAs = kind
		line.signs = sign + strings.Repeat(" ", len(line.signs)-1)
		return line
	})
}
