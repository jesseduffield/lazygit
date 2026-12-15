package mergeconflicts

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// State represents the selection state of the merge conflict context.
type State struct {
	// path of the file with the conflicts
	path string

	// the file's conflict-marker-size gitattribute, or 0 if it doesn't have one
	markerSize int

	// This is a stack of the file content. It is used to undo changes.
	// The last item is the current file content.
	contents []string

	conflicts []*mergeConflict
	// this is the index of the above `conflicts` field which is currently selected
	conflictIndex int

	// this is the index of the selected conflict's available selections slice e.g. [TOP, MIDDLE, BOTTOM]
	// We use this to know which hunk of the conflict is selected.
	selectionIndex int
}

func NewState() *State {
	return &State{
		conflictIndex:  0,
		selectionIndex: 0,
		conflicts:      []*mergeConflict{},
		contents:       []string{},
	}
}

func (s *State) setConflictIndex(index int) {
	if len(s.conflicts) == 0 {
		s.conflictIndex = 0
	} else {
		s.conflictIndex = lo.Clamp(index, 0, len(s.conflicts)-1)
	}
	s.setSelectionIndex(s.selectionIndex)
}

func (s *State) setSelectionIndex(index int) {
	if selections := s.availableSelections(); len(selections) != 0 {
		s.selectionIndex = lo.Clamp(index, 0, len(selections)-1)
	}
}

func (s *State) SelectNextConflictHunk() {
	s.setSelectionIndex(s.selectionIndex + 1)
}

func (s *State) SelectPrevConflictHunk() {
	s.setSelectionIndex(s.selectionIndex - 1)
}

func (s *State) SelectNextConflict() {
	s.setConflictIndex(s.conflictIndex + 1)
}

func (s *State) SelectPrevConflict() {
	s.setConflictIndex(s.conflictIndex - 1)
}

func (s *State) currentConflict() *mergeConflict {
	if len(s.conflicts) == 0 {
		return nil
	}

	return s.conflicts[s.conflictIndex]
}

// this is for starting a new merge conflict session
func (s *State) SetContent(content string, path string, markerSize int) {
	if content == s.GetContent() && path == s.path && markerSize == s.markerSize {
		return
	}

	s.path = path
	s.markerSize = markerSize
	s.contents = []string{}
	s.PushContent(content)
}

// this is for when you've resolved a conflict. This allows you to undo to a previous
// state
func (s *State) PushContent(content string) {
	s.contents = append(s.contents, content)
	s.setConflicts(findConflicts(content, s.markerSize))
}

func (s *State) GetContent() string {
	if len(s.contents) == 0 {
		return ""
	}

	return s.contents[len(s.contents)-1]
}

func (s *State) GetPath() string {
	return s.path
}

func (s *State) GetMarkerSize() int {
	return s.markerSize
}

func (s *State) Undo() bool {
	if len(s.contents) <= 1 {
		return false
	}

	s.contents = s.contents[:len(s.contents)-1]

	newContent := s.GetContent()
	// We could be storing the old conflicts and selected index on a stack too.
	s.setConflicts(findConflicts(newContent, s.markerSize))

	return true
}

func (s *State) setConflicts(conflicts []*mergeConflict) {
	s.conflicts = conflicts
	s.setConflictIndex(s.conflictIndex)
}

func (s *State) NoConflicts() bool {
	return len(s.conflicts) == 0
}

func (s *State) Selection() Selection {
	if selections := s.availableSelections(); len(selections) > 0 {
		return selections[s.selectionIndex]
	}
	return TOP
}

func (s *State) availableSelections() []Selection {
	if conflict := s.currentConflict(); conflict != nil {
		return availableSelections(conflict)
	}
	return nil
}

func (s *State) AllConflictsResolved() bool {
	return len(s.conflicts) == 0
}

func (s *State) Reset() {
	s.contents = []string{}
	s.path = ""
	s.markerSize = 0
}

// we're not resetting selectedIndex here because the user typically would want
// to pick either all top hunks or all bottom hunks so we retain that selection
func (s *State) ResetConflictSelection() {
	s.conflictIndex = 0
}

func (s *State) Active() bool {
	return s.path != ""
}

func (s *State) GetConflictMiddle() int {
	currentConflict := s.currentConflict()

	if currentConflict == nil {
		return 0
	}

	return currentConflict.target
}

func (s *State) ContentAfterConflictResolve(selection Selection) (bool, string, error) {
	conflict := s.currentConflict()
	if conflict == nil {
		return false, "", nil
	}

	content := ""
	err := utils.ForEachLineInFile(s.path, func(line string, i int) {
		if selection.isIndexToKeep(conflict, i) {
			content += line
		}
	})
	if err != nil {
		return false, "", err
	}

	return true, content, nil
}

func (s *State) GetSelectedLine() int {
	conflict := s.currentConflict()
	if conflict == nil {
		// TODO: see why this is 1 and not 0
		return 1
	}
	selection := s.Selection()
	startIndex, _ := selection.bounds(conflict)
	return startIndex + 1
}

func (s *State) GetSelectedRange() (int, int) {
	conflict := s.currentConflict()
	if conflict == nil {
		return 0, 0
	}
	selection := s.Selection()
	startIndex, endIndex := selection.bounds(conflict)
	return startIndex, endIndex
}

func (s *State) PlainRenderSelected() string {
	startIndex, endIndex := s.GetSelectedRange()

	content := s.GetContent()

	contentLines := utils.SplitLines(content)

	return strings.Join(contentLines[startIndex:endIndex+1], "\n")
}

// SelectedLines returns the numbers (one-based) of the lines of the file in the
// selected hunk, without the markers around them. It returns nil if there is no
// conflict, and an empty slice for a hunk without lines.
func (s *State) SelectedLines() []int {
	conflict := s.currentConflict()
	if conflict == nil {
		return nil
	}
	start, end := s.Selection().bounds(conflict)
	// The bounds are the zero-based indices of the markers
	return lo.RangeFrom(start+2, end-start-1)
}

// SelectedConflictLines returns the numbers (one-based) of the first and the
// last line of the selected conflict, which are its start and end markers. ok
// is false if there is no conflict.
func (s *State) SelectedConflictLines() (first int, last int, ok bool) {
	conflict := s.currentConflict()
	if conflict == nil {
		return 0, 0, false
	}
	return conflict.start + 1, conflict.end + 1, true
}

// Place identifies a hunk of a conflict, so that it can be selected again
// later, even if other conflicts of the file were resolved in the meantime: the
// conflict by its text, from its start marker to its end marker, and by its
// index among the conflicts of the file, for a text that several of them have;
// and the hunk by what it is.
type Place struct {
	ConflictText  string
	ConflictIndex int
	Selection     Selection
}

// SelectedPlace returns the place of the selected hunk
func (s *State) SelectedPlace() Place {
	conflict := s.currentConflict()
	if conflict == nil {
		return Place{}
	}
	return Place{
		ConflictText:  s.conflictText(conflict),
		ConflictIndex: s.conflictIndex,
		Selection:     s.Selection(),
	}
}

// SelectPlace selects the hunk of place, and returns whether the file still has
// its conflict. Of the conflicts that have the text of place, it selects the
// one whose index is nearest to that of place.
func (s *State) SelectPlace(place Place) bool {
	indices := lo.Filter(lo.Range(len(s.conflicts)), func(idx int, _ int) bool {
		return s.conflictText(s.conflicts[idx]) == place.ConflictText
	})
	if len(indices) == 0 {
		return false
	}
	nearest := lo.MinBy(indices, func(a int, b int) bool {
		return abs(a-place.ConflictIndex) < abs(b-place.ConflictIndex)
	})
	s.setConflictIndex(nearest)
	if idx := lo.IndexOf(s.availableSelections(), place.Selection); idx >= 0 {
		s.setSelectionIndex(idx)
	}
	return true
}

func (s *State) conflictText(conflict *mergeConflict) string {
	lines := utils.SplitLines(s.GetContent())
	return strings.Join(lines[conflict.start:conflict.end+1], "\n")
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
