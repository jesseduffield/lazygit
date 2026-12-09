package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// CommitJumpHelper jumps to commits of a list of commits: the commits panel or
// the sub-commits panel. It selects them in the list, and a line of their diff
// in the focused main view on top of the list.
type CommitJumpHelper struct {
	c *HelperCommon

	refreshHelper  *RefreshHelper
	diffLineHelper *DiffLineHelper
}

func NewCommitJumpHelper(
	c *HelperCommon,
	refreshHelper *RefreshHelper,
	diffLineHelper *DiffLineHelper,
) *CommitJumpHelper {
	return &CommitJumpHelper{
		c:              c,
		refreshHelper:  refreshHelper,
		diffLineHelper: diffLineHelper,
	}
}

// commitJump is a selection of commits that the user asked for. It may have
// to wait for the list to load the commits.
type commitJump struct {
	// isWanted reports whether the user still wants the commits to be
	// selected. They may have moved on while the commits were loading.
	isWanted func() bool
	// onSelected runs right after the commits are selected, before their list
	// renders
	onSelected func()
	// onMissing runs if the list has all its commits, and the commits aren't
	// among them
	onMissing func()
	// onDropped, unless nil, runs if the commits won't be selected for another
	// reason than that they are missing: the user moved on, or the list got
	// another selection
	onDropped func()
}

// JumpTo selects the commits of place in list, which is the commits panel or
// the sub-commits panel, and the line of place in their diff. The diff is in
// the focused main view on top of the list; if the user is elsewhere, the focus
// moves there. Then it calls onShown, unless that is nil. If the list doesn't
// have the commits yet, it does this once they arrive, unless the user moves on
// before. If they don't arrive, it calls onMissing. It must be called on the UI
// thread.
func (self *CommitJumpHelper) JumpTo(
	list types.Context, place context.JumpHistoryEntry, onMissing func(), onShown func(),
) {
	pane := self.c.Contexts().Normal
	startedIn := self.c.Context().Current()

	self.selectCommitsWhenLoaded(list, place.SelectedHash, place.RangeStartHash, &commitJump{
		isWanted: func() bool {
			return self.c.Context().Current() == startedIn
		},
		onSelected: func() {
			self.focusDiffOf(list, pane)
			self.diffLineHelper.RevealDiffLineOnNextRender(pane, place.Line)
			if onShown != nil {
				onShown()
			}
		},
		onMissing: onMissing,
	})
}

// PlaceOfSelection returns the place in the jump history of list, which is the
// commits panel or the sub-commits panel, that the commits that list has
// selected and line are. It must be called on the UI thread.
func (self *CommitJumpHelper) PlaceOfSelection(list types.Context, line types.DiffLineInfo) context.JumpHistoryEntry {
	commitList := self.refreshHelper.commitListFor(list)
	selectedIdx, rangeStartIdx, mode := commitList.panel.context().GetSelectionRangeAndMode()
	if mode == traits.RangeSelectModeNone {
		rangeStartIdx = selectedIdx
	}
	place := context.JumpHistoryEntry{Line: line}
	if selection := captureLocalCommitSelectionRange(commitList.panel.commits(), selectedIdx, rangeStartIdx, mode); selection != nil {
		place.SelectedHash, place.RangeStartHash = selection.selectedHash, selection.rangeStartHash
	}
	return place
}

// JumpHistoryOf returns the jump history of list, which is the commits panel or
// the sub-commits panel. It must be called on the UI thread.
func (self *CommitJumpHelper) JumpHistoryOf(list types.Context) *context.JumpHistory {
	return self.refreshHelper.commitListFor(list).panel.context().JumpHistory()
}

// GoBackInJumpHistory goes to the place before the one in the jump history of
// list that the user went to last. It must be called on the UI thread.
func (self *CommitJumpHelper) GoBackInJumpHistory(list types.Context) {
	if place, ok := self.JumpHistoryOf(list).GoBack(); ok {
		self.goToPlaceOfJumpHistory(list, place)
	}
}

// GoForwardInJumpHistory goes to the place after the one in the jump history of
// list that the user went to last. It must be called on the UI thread.
func (self *CommitJumpHelper) GoForwardInJumpHistory(list types.Context) {
	if place, ok := self.JumpHistoryOf(list).GoForward(); ok {
		self.goToPlaceOfJumpHistory(list, place)
	}
}

// goToPlaceOfJumpHistory selects the commits of place in list, and its line.
// For a jump from the files panel, the line is in the diff of the files panel,
// so that's where the focus goes; the commits are those that were selected in
// list then, which is likely the head commit. It must be called on the UI
// thread.
func (self *CommitJumpHelper) goToPlaceOfJumpHistory(list types.Context, place context.JumpHistoryEntry) {
	if place.Diff == context.JumpDiffOfCommits {
		self.JumpTo(list, place,
			func() {
				self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.JumpHistoryCommitNotInList,
					map[string]string{"commit": utils.ShortHash(place.SelectedHash)}))
			},
			nil)
		return
	}

	startedIn := self.c.Context().Current()
	self.selectCommitsWhenLoaded(list, place.SelectedHash, place.RangeStartHash, &commitJump{
		isWanted: func() bool {
			return self.c.Context().Current() == startedIn
		},
		onSelected: func() { self.showLineInFilesPanel(place) },
		// The commits don't matter much; the line does
		onMissing: func() { self.showLineInFilesPanel(place) },
	})
}

// showLineInFilesPanel focuses the diff of the files panel, with the file of
// place selected, and the line of place selected in its unstaged or staged
// changes. If the file has no changes on that side any more, it focuses the
// other side. If the file isn't in the panel any more, it focuses the panel. It
// must be called on the UI thread.
func (self *CommitJumpHelper) showLineInFilesPanel(place context.JumpHistoryEntry) {
	files := self.c.Contexts().Files
	path := repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), place.Line.Path)
	file := files.FileTreeViewModel.GetFile(path)
	if file == nil {
		self.c.Context().Push(files, types.OnFocusOpts{})
		return
	}

	internalPath := filetree.InternalTreePathForFilePath(path, self.c.UserConfig().Gui.ShowRootItemInFileTree)
	files.FileTreeViewModel.ExpandToPath(internalPath)
	if idx, found := files.FileTreeViewModel.GetIndexForPath(internalPath); found {
		files.FileTreeViewModel.SetSelection(idx)
	}

	staged := place.Diff == context.JumpDiffOfStagedChanges
	if staged && !file.HasStagedChanges || !staged && !file.HasUnstagedChanges {
		staged = !staged
	}
	// The staged changes are in the lower pane, whether or not the upper one
	// shows anything
	pane := self.c.Contexts().Normal
	if staged {
		pane = self.c.Contexts().NormalSecondary
	}

	self.c.Context().Push(files, types.OnFocusOpts{})
	pane.ClearSearchString()
	self.c.Context().Push(pane, types.OnFocusOpts{})
	self.diffLineHelper.RevealDiffLineOnNextRender(pane, place.Line)
	files.HandleRenderToMain()
}

// selectCommitsWhenLoaded selects the commits from the one with rangeStartHash
// to the one with selectedHash in list, which is the commits panel or the
// sub-commits panel, and renders the list. For a single commit, the two hashes
// are the same. If the list doesn't have the commits yet, it does this once
// they arrive, unless the user moves on before. It must run on the UI thread.
func (self *CommitJumpHelper) selectCommitsWhenLoaded(
	list types.Context, selectedHash string, rangeStartHash string, jump *commitJump,
) {
	commitList := self.refreshHelper.commitListFor(list)
	context := commitList.panel.context()
	selection := &localCommitSelectionRange{
		selectedHash:   selectedHash,
		rangeStartHash: rangeStartHash,
		mode:           lo.Ternary(selectedHash == rangeStartHash, traits.RangeSelectModeNone, traits.RangeSelectModeNonSticky),
	}
	if selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commitList.panel.commits(), selection); found {
		commitList.pendingSelection.drop()
		context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selection.mode)
		jump.onSelected()
		self.c.PostRefreshUpdate(context)
		return
	}

	if log := commitList.panel.log(); !commitList.hasLoadedCommits() || log != nil && log.HasMoreToLoad() {
		commitList.pendingSelection.set(context, selection, jump)
		return
	}

	jump.onMissing()
}

// focusDiffOf moves the focus to pane, showing the diff of list, unless it is
// there already. It must be called on the UI thread.
func (self *CommitJumpHelper) focusDiffOf(list types.Context, pane *context.MainContext) {
	current := self.c.Context().Current()
	if current == pane && self.c.Context().NextInStack(current) == list {
		return
	}

	self.c.Context().Push(list, types.OnFocusOpts{})
	pane.ClearSearchString()
	self.c.Context().Push(pane, types.OnFocusOpts{})
}
