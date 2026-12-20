package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/mergeconflicts"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// JumpHistory is the history of the jumps that a list of commits made to the
// origins of lines, for going back and forward through them. It lists the
// places that the jumps went from and to, and points at the one that the user
// went to last.
type JumpHistory struct {
	entries []JumpHistoryEntry
	current int
}

// JumpHistoryEntry is a place that a jump to the origin of a line went from or
// to: commits selected in the list, and a line of their diff, or of the diff
// of the files panel, or a hunk of a conflict in the merge conflicts view
type JumpHistoryEntry struct {
	// The commits from the one with RangeStartHash to the one with
	// SelectedHash. For a single commit, the two hashes are the same.
	SelectedHash   string
	RangeStartHash string
	// Whether these commits are todos. While a revert stops at a conflict,
	// the list has the reverted commit twice: as a todo, and further down as
	// the commit itself.
	SelectedIsTODO   bool
	RangeStartIsTODO bool

	Line types.DiffLineInfo
	Diff JumpDiff
	// For JumpDiffOfMergeConflict, the hunk of a conflict of the file of Line
	Conflict mergeconflicts.Place
}

// JumpDiff names the diff that the line of a JumpHistoryEntry is in
type JumpDiff int

const (
	// The diff of the commits of the entry
	JumpDiffOfCommits JumpDiff = iota
	// The unstaged changes in the files panel, for a jump from there. The
	// commits of the entry are those that the list had selected then.
	JumpDiffOfUnstagedChanges
	// The staged changes in the files panel, likewise
	JumpDiffOfStagedChanges
	// The merge conflicts view of a file with conflicts, for a jump from there.
	// The commits of the entry are those that the list had selected then.
	JumpDiffOfMergeConflict
)

// The most entries that a history keeps; it forgets the oldest ones
const maxJumpHistoryEntries = 100

// Record adds a jump from one place to another. It forgets the places that the
// user went back from, since the jump leads elsewhere. If the jump starts in the
// diff that the user went to last, from replaces that entry: it has the line
// that the jump was made from. Otherwise the user moved elsewhere before
// jumping, and from is a place of its own.
func (self *JumpHistory) Record(from JumpHistoryEntry, to JumpHistoryEntry) {
	if len(self.entries) > 0 {
		self.entries = self.entries[:self.current+1]
		if self.entries[self.current].isInSameDiffAs(from) {
			self.entries = self.entries[:self.current]
		}
	}
	self.entries = append(self.entries, from, to)
	if len(self.entries) > maxJumpHistoryEntries {
		self.entries = self.entries[len(self.entries)-maxJumpHistoryEntries:]
	}
	self.current = len(self.entries) - 1
}

// CanGoBack reports whether there is a place to go back to
func (self *JumpHistory) CanGoBack() bool {
	return self.current > 0
}

// CanGoForward reports whether there is a place to go forward to
func (self *JumpHistory) CanGoForward() bool {
	return self.current < len(self.entries)-1
}

// GoBack returns the place before the one that the user went to last, and
// makes it the one that they went to last
func (self *JumpHistory) GoBack() (JumpHistoryEntry, bool) {
	if !self.CanGoBack() {
		return JumpHistoryEntry{}, false
	}
	self.current--
	return self.entries[self.current], true
}

// GoForward returns the place after the one that the user went to last, and
// makes it the one that they went to last
func (self *JumpHistory) GoForward() (JumpHistoryEntry, bool) {
	if !self.CanGoForward() {
		return JumpHistoryEntry{}, false
	}
	self.current++
	return self.entries[self.current], true
}

// Clear forgets all places
func (self *JumpHistory) Clear() {
	*self = JumpHistory{}
}

func (self JumpHistoryEntry) isInSameDiffAs(other JumpHistoryEntry) bool {
	if self.Diff != other.Diff {
		return false
	}
	if self.Diff == JumpDiffOfMergeConflict && self.Line.Path != other.Line.Path {
		return false
	}
	return self.SelectedHash == other.SelectedHash && self.SelectedIsTODO == other.SelectedIsTODO &&
		self.RangeStartHash == other.RangeStartHash && self.RangeStartIsTODO == other.RangeStartIsTODO ||
		self.SelectedHash == other.RangeStartHash && self.SelectedIsTODO == other.RangeStartIsTODO &&
			self.RangeStartHash == other.SelectedHash && self.RangeStartIsTODO == other.SelectedIsTODO
}
