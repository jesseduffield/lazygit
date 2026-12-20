package helpers

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// matchingLineSearch is a search for the lines of a diff that match one of its
// lines (see DiffLineHelper.FindMatchingDiffLine). The user goes through the
// matches one at a time, and then back to the line that the search started
// from.
type matchingLineSearch struct {
	// The render of the pane that the search is about (see
	// ViewBufferManager.GetTaskKey)
	taskKey string
	// The line that the search started from, followed by the lines that match
	// it, best first
	lines []types.DiffLineInfo
	// The index in lines of the line that the search selected last
	current int
}

// FindMatchingDiffLine selects the line of the diff in pane that matches the
// selected line best (see matchingDiffLines): for an added line, a deleted line
// that is similar to it, and for a deleted line, an added one. This finds the
// line that an added line replaces if the diff doesn't show the two next to
// each other, because the line was moved, or because it changed too much.
//
// If the selected line is one that the last search in pane selected, it goes to
// the next match of that search instead, and after the last match, back to the
// line that the search started from. plainDiffLoader hands out the diff behind
// the pane (see types.FocusedMainViewDiffSource). It must be called on the UI
// thread.
func (self *DiffLineHelper) FindMatchingDiffLine(
	pane *context.MainContext, plainDiffLoader func(paths []string) func() string,
) error {
	view := pane.GetView()
	manager := self.c.GetViewBufferManagerForView(view)
	if manager == nil {
		return nil
	}
	rowLines, ok := self.selectedRowLines(view)
	if !ok {
		return nil
	}

	if search := self.matchingLineSearches[pane.GetKey()]; search != nil &&
		search.taskKey == manager.GetTaskKey() && containsDiffLine(rowLines, search.lines[search.current]) {
		search.current = (search.current + 1) % len(search.lines)
		self.selectMatchingLine(pane, search)
		return nil
	}
	delete(self.matchingLineSearches, pane.GetKey())

	line, ok := lineToMatch(rowLines)
	if !ok {
		return nil
	}

	// The matches may be in files below the part of the diff that the view has
	// read so far
	manager.ReadToEnd(func() {
		self.c.OnUIThread(func() error {
			return self.searchMatchingLines(pane, line, plainDiffLoader)
		})
	})
	return nil
}

// searchMatchingLines finds the lines of the diff in pane that match line, on a
// worker, and selects the first of them. If the user moved the selection away
// from line meanwhile, or the pane shows another diff, it does nothing. It must
// be called on the UI thread.
func (self *DiffLineHelper) searchMatchingLines(
	pane *context.MainContext, line types.DiffLineInfo, plainDiffLoader func(paths []string) func() string,
) error {
	view := pane.GetView()
	manager := self.c.GetViewBufferManagerForView(view)
	if manager == nil {
		return nil
	}
	taskKey := manager.GetTaskKey()
	stillWanted := func() bool {
		rowLines, ok := self.selectedRowLines(view)
		return ok && manager.GetTaskKey() == taskKey && containsDiffLine(rowLines, line)
	}
	if !stillWanted() {
		return nil
	}

	worktreePath := self.c.Git().RepoPaths.WorktreePath()
	loadPlainDiff := plainDiffLoader(repoRelativePaths(worktreePath, self.FilesInDiff(view)))
	return self.c.WithWaitingStatus(self.c.Tr.FindingMatchingDiffLineStatus, func(gocui.Task) error {
		matches := matchingDiffLines(loadPlainDiff(), worktreePath, line)

		self.c.OnUIThread(func() error {
			if !stillWanted() {
				return nil
			}
			// A rendering that shows a deletion beside the addition that replaces
			// it shows both on the selected row already
			rowLines, _ := self.selectedRowLines(view)
			matches = lo.Reject(matches, func(match types.DiffLineInfo, _ int) bool {
				return containsDiffLine(rowLines, match)
			})
			if len(matches) == 0 {
				self.c.ErrorToast(self.c.Tr.NoMatchingDiffLine)
				return nil
			}

			search := &matchingLineSearch{
				taskKey: taskKey,
				lines:   append([]types.DiffLineInfo{line}, matches...),
				current: 1,
			}
			self.matchingLineSearches[pane.GetKey()] = search
			self.selectMatchingLine(pane, search)
			return nil
		})
		return nil
	})
}

// selectMatchingLine selects the line of search that it is at in pane, and says
// which one it is. If the pane doesn't show the line, the search is over. It
// must be called on the UI thread.
func (self *DiffLineHelper) selectMatchingLine(pane *context.MainContext, search *matchingLineSearch) {
	view := pane.GetView()
	row, found := self.patchLineRows(diffLineContents(view))[patchLineOf(search.lines[search.current])]
	viewLine, ok := view.ViewLineForBufferLine(row)
	if !found || !ok {
		delete(self.matchingLineSearches, pane.GetKey())
		return
	}

	pane.ResetDiffSelectMode()
	self.ShowSelectionAtLine(view, viewLine, true)

	if search.current == 0 {
		self.c.Toast(self.c.Tr.BackAtLineThatSearchStartedFrom)
		return
	}
	self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.MatchingDiffLineOfCount, map[string]string{
		"index": strconv.Itoa(search.current),
		"count": strconv.Itoa(len(search.lines) - 1),
	}))
}

// selectedRowLines returns the diff lines that the selected row of view shows,
// if one row is selected
func (self *DiffLineHelper) selectedRowLines(view *gocui.View) ([]types.DiffLineInfo, bool) {
	first, last, ok := view.SelectedBufferLineRange()
	if !ok || first != last {
		return nil, false
	}
	return self.DiffLinesInBufferRange(view, first, last), true
}

// SelectedLineToMatch returns the line of the selected row of view that
// FindMatchingDiffLine looks for matches of, if one row is selected and it shows
// an added or a deleted line
func (self *DiffLineHelper) SelectedLineToMatch(view *gocui.View) (types.DiffLineInfo, bool) {
	rowLines, ok := self.selectedRowLines(view)
	if !ok {
		return types.DiffLineInfo{}, false
	}
	return lineToMatch(rowLines)
}

// lineToMatch returns the line of rowLines, the lines that a row of a diff
// shows, that FindMatchingDiffLine looks for matches of. A row that shows a
// deletion beside the addition that replaces it is one that a jump to the
// origin of a line selects as the addition, so the addition is the one.
func lineToMatch(rowLines []types.DiffLineInfo) (types.DiffLineInfo, bool) {
	if line, ok := lo.Find(rowLines, func(line types.DiffLineInfo) bool { return line.Type == types.DiffLineAdded }); ok {
		return line, true
	}
	return lo.Find(rowLines, func(line types.DiffLineInfo) bool { return line.Type == types.DiffLineDeleted })
}

// containsDiffLine reports whether lines has line
func containsDiffLine(lines []types.DiffLineInfo, line types.DiffLineInfo) bool {
	return slices.ContainsFunc(lines, func(other types.DiffLineInfo) bool {
		return other.Type == line.Type && patchLineOf(other) == patchLineOf(line)
	})
}

// matchingDiffLines returns the lines of diff, a plain diff as git writes it,
// that match line: the lines on the other side of the diff that are at least
// patch.MinSimilarity similar to it (see patch.Similarity). For an added line,
// these are deleted lines, and for a deleted line, added lines. The most
// similar line comes first. Of lines that are equally similar, the one whose
// neighbors are more similar to those of line comes first. This matches a line
// of a block that was moved with the line where the block came from, even if
// the line is a common one, such as a closing brace. Lines that are similar in
// both ways stay in the order of the diff. The paths of the lines are absolute,
// for the repo at worktreePath.
func matchingDiffLines(diff string, worktreePath string, line types.DiffLineInfo) []types.DiffLineInfo {
	if !line.IsChange() {
		return nil
	}

	diffLines := strings.Split(strings.TrimSuffix(diff, "\n"), "\n")
	toDiffLineInfo := diffLineInfoConverterIn(worktreePath)
	parses := parseAllDiffLinesFromBuffer(diffLines)
	infos := make([]types.DiffLineInfo, len(diffLines))
	lineIdx := -1
	for i, parsed := range parses {
		if !parsed.ok {
			continue
		}
		infos[i] = toDiffLineInfo(parsed.parsed)
		if infos[i].Type == line.Type && patchLineOf(infos[i]) == patchLineOf(line) {
			lineIdx = i
		}
	}
	if lineIdx == -1 {
		return nil
	}

	otherSide := lo.Ternary(line.Type == types.DiffLineAdded, types.DiffLineDeleted, types.DiffLineAdded)
	text := func(i int) string { return diffLines[i][1:] }
	// The text of the line next to line i on its side of the diff, in the
	// direction of step, or "" if line i is the first or the last of its hunk
	neighbor := func(i int, step int) string {
		for j := i + step; j >= 0 && j < len(infos) && parses[j].ok; j += step {
			switch infos[j].Type {
			case infos[i].Type, types.DiffLineContext:
				return text(j)
			case types.DiffLineAdded, types.DiffLineDeleted, types.DiffLineOther:
				// A line of the other side, or a "\ No newline at end of file"
				continue
			default:
				return ""
			}
		}
		return ""
	}

	type match struct {
		idx                int
		similarity         float64
		neighborSimilarity float64
	}
	lineText := text(lineIdx)
	above, below := neighbor(lineIdx, -1), neighbor(lineIdx, 1)
	matches := []match{}
	for i, info := range infos {
		if !parses[i].ok || info.Type != otherSide {
			continue
		}
		similarity, ok := patch.SimilarEnough(lineText, text(i))
		if !ok {
			continue
		}
		matches = append(matches, match{
			idx:                i,
			similarity:         similarity,
			neighborSimilarity: patch.Similarity(above, neighbor(i, -1)) + patch.Similarity(below, neighbor(i, 1)),
		})
	}
	slices.SortStableFunc(matches, func(a match, b match) int {
		return cmp.Or(cmp.Compare(b.similarity, a.similarity), cmp.Compare(b.neighborSimilarity, a.neighborSimilarity))
	})
	return lo.Map(matches, func(match match, _ int) types.DiffLineInfo { return infos[match.idx] })
}
