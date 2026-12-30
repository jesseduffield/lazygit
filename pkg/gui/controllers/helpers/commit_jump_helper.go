package helpers

import (
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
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

	refreshHelper        *RefreshHelper
	diffLineHelper       *DiffLineHelper
	appStatusHelper      *AppStatusHelper
	mergeConflictsHelper *MergeConflictsHelper

	// The jump that waits in the diff pane of its list, if there is one
	waiting *waitingJump
}

func NewCommitJumpHelper(
	c *HelperCommon,
	refreshHelper *RefreshHelper,
	diffLineHelper *DiffLineHelper,
	appStatusHelper *AppStatusHelper,
	mergeConflictsHelper *MergeConflictsHelper,
) *CommitJumpHelper {
	return &CommitJumpHelper{
		c:                    c,
		refreshHelper:        refreshHelper,
		diffLineHelper:       diffLineHelper,
		appStatusHelper:      appStatusHelper,
		mergeConflictsHelper: mergeConflictsHelper,
	}
}

// waitingJump is a jump to a place in a list of commits that waits for the
// list to load the commits of the place. Meanwhile, the diff pane of the list
// has the focus, and the status bar says that commits are loading. The pane is
// blank at first, and shows message once the jump has waited for
// waitingMessageDelay. If the user leaves the pane, the jump is given up.
type waitingJump struct {
	list    types.Context
	message string
	// Set once the pane shows message
	showsMessage bool
	messageTimer *time.Timer
	hideStatus   func()
}

// waitingMessageDelay is how long a jump waits before its diff pane says what
// it waits for. In a repo of the usual size, the commit arrives before then,
// and the message would only flash.
const waitingMessageDelay = 500 * time.Millisecond

// end hides the status of the jump, and cancels showing its message
func (self *waitingJump) end() {
	self.hideStatus()
	if self.messageTimer != nil {
		self.messageTimer.Stop()
	}
}

// commitJump is a selection of commits that the user asked for. It may have
// to wait for the list to load the commits. It may be one of several
// selections, of which the list gets the one whose commits come first in it.
type commitJump struct {
	// isWanted reports whether the user still wants the commits to be
	// selected. They may have moved on while the commits were loading.
	isWanted func() bool
	// onSelected runs right after the commits are selected, before their list
	// renders. idx is the index of the selection among those of the jump.
	onSelected func(idx int)
	// onMissing runs if the list has all its commits, and the commits aren't
	// among them
	onMissing func()
	// onDropped, unless nil, runs if the commits won't be selected for another
	// reason than that they are missing: the user moved on, or the list got
	// another selection
	onDropped func()
}

// JumpTo selects the commits of a place in list, which is the commits panel or
// the sub-commits panel, and the line of the place in their diff. Of places, it
// goes to the one whose commits come first in list. The diff is in the focused
// main view on top of the list; if the user is elsewhere, the focus moves
// there. Then it calls onShown with the place, unless onShown is nil. If the
// list doesn't have the commits of any of places yet, the focus moves there at
// once, and the diff pane shows waitMessage until some arrive (see waitIn). If
// none arrive, it calls onMissing. It must be called on the UI thread.
func (self *CommitJumpHelper) JumpTo(
	list types.Context,
	places []context.JumpHistoryEntry,
	waitMessage string,
	onMissing func(),
	onShown func(place context.JumpHistoryEntry),
) {
	pane := self.c.Contexts().Normal
	// Set while the jump waits for the commits. A jump that waits in the diff
	// pane of list already, for git blame to find place, goes on waiting there.
	waiting := self.waitingIn(list)

	jump := &commitJump{
		isWanted: func() bool {
			return self.waiting == waiting
		},
		onSelected: func(idx int) {
			self.endWaiting(waiting)
			self.focusDiffOf(list, pane)
			self.diffLineHelper.RevealDiffLineOnNextRender(pane, places[idx].Line)
			if onShown != nil {
				onShown(places[idx])
			}
		},
		onMissing: func() {
			if self.endWaiting(waiting) {
				list.HandleRenderToMain()
			}
			onMissing()
		},
		onDropped: func() { self.endWaiting(waiting) },
	}
	selections := lo.Map(places, func(place context.JumpHistoryEntry, _ int) *localCommitSelectionRange {
		return selectionOfPlace(place)
	})
	if self.selectCommitsWhenLoaded(list, selections, jump) {
		waiting = self.waitIn(list, waitMessage)
	}
}

// selectionOfPlace returns the selection of the commits of place
func selectionOfPlace(place context.JumpHistoryEntry) *localCommitSelectionRange {
	isSingleCommit := place.SelectedHash == place.RangeStartHash && place.SelectedIsTODO == place.RangeStartIsTODO
	return &localCommitSelectionRange{
		selectedHash:     place.SelectedHash,
		selectedIsTODO:   place.SelectedIsTODO,
		rangeStartHash:   place.RangeStartHash,
		rangeStartIsTODO: place.RangeStartIsTODO,
		mode:             lo.Ternary(isSingleCommit, traits.RangeSelectModeNone, traits.RangeSelectModeNonSticky),
	}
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
		place.SelectedIsTODO, place.RangeStartIsTODO = selection.selectedIsTODO, selection.rangeStartIsTODO
	}
	return place
}

// PlaceOfHeadCommit returns the place in the jump history of list, which is the
// commits panel or the sub-commits panel, that the head commit of list and line
// are. If list has no commits, the place has none either. It must be called on
// the UI thread.
func (self *CommitJumpHelper) PlaceOfHeadCommit(list types.Context, line types.DiffLineInfo) context.JumpHistoryEntry {
	place := context.JumpHistoryEntry{Line: line}
	commits := self.refreshHelper.commitListFor(list).panel.commits()
	if idx := models.HeadCommitIdx(commits); idx >= 0 {
		place.SelectedHash, place.RangeStartHash = commits[idx].Hash(), commits[idx].Hash()
	}
	return place
}

// RecordJump records a jump from one place to another in the jump history of
// list, which is the commits panel or the sub-commits panel. After a jump from
// the working tree, the merge conflicts view goes back and forward through this
// history: for a file with conflicts, going back leads there, no matter whether
// the jump came from there or from a diff. It must be called on the UI thread.
func (self *CommitJumpHelper) RecordJump(list types.Context, from context.JumpHistoryEntry, to context.JumpHistoryEntry) {
	if from.Diff != context.JumpDiffOfCommits {
		self.c.Contexts().MergeConflicts.SetLastJumpList(list)
	}
	self.JumpHistoryOf(list).Record(from, to)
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
// list then, which is likely the head commit. The same goes for a jump from a
// hunk in the merge conflicts view. It must be called on the UI thread.
func (self *CommitJumpHelper) goToPlaceOfJumpHistory(list types.Context, place context.JumpHistoryEntry) {
	if place.Diff == context.JumpDiffOfCommits {
		waitMessage := utils.ResolvePlaceholderString(self.c.Tr.WaitingForCommitToLoad,
			map[string]string{"commit": utils.ShortHash(place.SelectedHash)})
		self.JumpTo(list, []context.JumpHistoryEntry{place}, waitMessage,
			func() {
				self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.JumpHistoryCommitNotInList,
					map[string]string{"commit": utils.ShortHash(place.SelectedHash)}))
			},
			nil)
		return
	}

	show := func() { self.showLineInFilesPanel(place) }
	if place.Diff == context.JumpDiffOfMergeConflict {
		show = func() { self.showMergeConflict(place) }
	}
	startedIn := self.c.Context().Current()
	self.selectCommitsWhenLoaded(list, []*localCommitSelectionRange{selectionOfPlace(place)}, &commitJump{
		isWanted: func() bool {
			return self.c.Context().Current() == startedIn
		},
		onSelected: func(int) { show() },
		// The commits don't matter much; the line does
		onMissing: show,
	})
}

// showMergeConflict focuses the merge conflicts view of the file of place,
// with the hunk of place selected, and the file selected in the files panel. If
// the file has no conflicts any more, it focuses the files panel. If the file
// doesn't have the conflict of the hunk any more, the view selects its first
// conflict. It must be called on the UI thread.
func (self *CommitJumpHelper) showMergeConflict(place context.JumpHistoryEntry) {
	file := self.fileInFilesPanel(place.Line.Path)
	if file != nil {
		self.selectFileInFilesPanel(file, sideToShow(file, false))
	}
	self.c.Context().Push(self.c.Contexts().Files, types.OnFocusOpts{})
	if file != nil && self.focusMergeConflicts(file) {
		self.mergeConflictsHelper.SelectPlace(place.Conflict)
	}
}

// focusMergeConflicts focuses the merge conflicts view of file, which is
// selected in the files panel, and returns whether it did. It doesn't if the
// file has no conflicts, or none that the view can show. It must be called on
// the UI thread.
func (self *CommitJumpHelper) focusMergeConflicts(file *models.File) bool {
	if !file.HasInlineMergeConflicts {
		return false
	}

	if err := self.mergeConflictsHelper.SwitchToMerge(file); err != nil {
		self.c.ErrorToast(err.Error())
		return false
	}
	return self.c.Context().IsCurrent(self.c.Contexts().MergeConflicts)
}

// showLineInFilesPanel focuses the diff of the files panel, with the file of
// place selected, and the line of place selected in its unstaged or staged
// changes. If the file has no changes on that side any more, it focuses the
// other side. If the file has merge conflicts, the panel shows these instead of
// a diff, so it focuses their view. If the file isn't in the panel any more, it
// focuses the panel. It must be called on the UI thread.
func (self *CommitJumpHelper) showLineInFilesPanel(place context.JumpHistoryEntry) {
	files := self.c.Contexts().Files
	file := self.fileInFilesPanel(place.Line.Path)
	if file == nil {
		self.c.Context().Push(files, types.OnFocusOpts{})
		return
	}

	staged := sideToShow(file, place.Diff == context.JumpDiffOfStagedChanges)
	self.selectFileInFilesPanel(file, staged)
	// The staged changes are in the lower pane, whether or not the upper one
	// shows anything
	pane := self.c.Contexts().Normal
	if staged {
		pane = self.c.Contexts().NormalSecondary
	}

	self.c.Context().Push(files, types.OnFocusOpts{})
	if self.focusMergeConflicts(file) {
		return
	}
	pane.ClearSearchString()
	self.c.Context().Push(pane, types.OnFocusOpts{})
	self.diffLineHelper.RevealDiffLineOnNextRender(pane, place.Line)
	files.HandleRenderToMain()
}

// sideToShow returns whether to show the staged changes of file rather than
// its unstaged ones, given whether the staged ones are wanted: if the file has
// no changes on the wanted side any more, the other side is shown.
func sideToShow(file *models.File, staged bool) bool {
	if staged && !file.HasStagedChanges || !staged && !file.HasUnstagedChanges {
		return !staged
	}
	return staged
}

// fileInFilesPanel returns the file at absolutePath, or nil if the files panel
// doesn't have it. It must be called on the UI thread.
func (self *CommitJumpHelper) fileInFilesPanel(absolutePath string) *models.File {
	path := repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), absolutePath)
	return self.c.Contexts().Files.FileTreeViewModel.GetFile(path)
}

// selectFileInFilesPanel selects file in the files panel. With sections, it
// selects the file's row in the section of its staged changes if staged is
// true, or else in the section of its unstaged changes. It must be called on
// the UI thread.
func (self *CommitJumpHelper) selectFileInFilesPanel(file *models.File, staged bool) {
	files := self.c.Contexts().Files
	section := files.SectionOfSide(staged)
	internalPath := filetree.InternalTreePathForFilePath(file.Path, self.c.UserConfig().Gui.ShowRootItemInFileTree)
	files.FileTreeViewModel.ExpandToPath(internalPath, section)
	if idx, found := files.FileTreeViewModel.GetIndexForPath(internalPath, section); found {
		files.FileTreeViewModel.SetSelection(idx)
	}
}

// selectCommitsWhenLoaded selects the commits of the one of selections whose
// commits come first in list, which is the commits panel or the sub-commits
// panel, and renders the list. If the list doesn't have the commits of any of
// them yet, it does this once some arrive, unless the user moves on before, and
// returns true. It must run on the UI thread.
func (self *CommitJumpHelper) selectCommitsWhenLoaded(
	list types.Context, selections []*localCommitSelectionRange, jump *commitJump,
) bool {
	commitList := self.refreshHelper.commitListFor(list)
	context := commitList.panel.context()
	if idx, selectedIdx, rangeStartIdx, found := findFirstLocalCommitSelectionRange(commitList.panel.commits(), selections); found {
		commitList.pendingSelection.drop()
		context.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selections[idx].mode)
		jump.onSelected(idx)
		self.c.PostRefreshUpdate(context)
		return false
	}

	if commitList.hasMoreToLoad() {
		commitList.pendingSelection.set(context, selections, jump)
		return true
	}

	jump.onMissing()
	return false
}

// waitIn lets a jump wait in list for its commits to load. It moves the focus
// to the diff pane of list, unless it is there already, and blanks the pane.
// If the jump still waits after waitingMessageDelay, the pane shows message,
// unless that is empty. The status bar says that commits are loading. A jump
// that waits already is given up. It must be called on the UI thread.
func (self *CommitJumpHelper) waitIn(list types.Context, message string) *waitingJump {
	// If another jump waits in a pane that loses the focus now, it is given up
	self.focusDiffOf(list, self.c.Contexts().Normal)

	previous := self.waiting
	jump := &waitingJump{
		list:       list,
		message:    message,
		hideStatus: self.appStatusHelper.ShowWaitingStatus(self.c.Tr.LoadingCommits),
	}
	self.waiting = jump
	// Only now, so that the status bar doesn't go blank in between
	if previous != nil {
		previous.end()
	}

	if message != "" {
		jump.messageTimer = time.AfterFunc(waitingMessageDelay, utils.SafeFunc(func() {
			self.c.OnUIThreadBackground(func() error {
				if self.waiting == jump {
					jump.showsMessage = true
					list.HandleRenderToMain()
				}
				return nil
			})
		}))
	}

	list.HandleRenderToMain()
	return jump
}

// endWaiting ends the wait of jump, unless jump is nil or its wait ended
// already, and returns whether it did. The diff pane is left as it is. It must
// be called on the UI thread.
func (self *CommitJumpHelper) endWaiting(jump *waitingJump) bool {
	if jump == nil || self.waiting != jump {
		return false
	}
	jump.end()
	self.waiting = nil
	return true
}

// isWaiting returns whether jump still waits, as opposed to having been given up
// or ended. It must be called on the UI thread.
func (self *CommitJumpHelper) isWaiting(jump *waitingJump) bool {
	return self.waiting == jump
}

// waitingIn returns the jump that waits in the diff pane of list, or nil if
// none does. It must be called on the UI thread.
func (self *CommitJumpHelper) waitingIn(list types.Context) *waitingJump {
	if self.waiting == nil || self.waiting.list.GetKey() != list.GetKey() {
		return nil
	}
	return self.waiting
}

// WaitingMessage returns what the diff pane of list shows while a jump waits
// there, and whether one does. It must be called on the UI thread.
func (self *CommitJumpHelper) WaitingMessage(list types.Context) (string, bool) {
	jump := self.waitingIn(list)
	if jump == nil {
		return "", false
	}
	if !jump.showsMessage {
		return "", true
	}
	return jump.message, true
}

// DiffPaneLostFocus gives up a jump that waits in pane, which lost the focus to
// the context that opts names. It must be called on the UI thread.
func (self *CommitJumpHelper) DiffPaneLostFocus(pane types.Context, opts types.OnFocusLostOpts) {
	jump := self.waiting
	if jump == nil || pane.GetKey() != self.c.Contexts().Normal.GetKey() {
		return
	}
	self.endWaiting(jump)

	// The list renders its diff when it gets the focus. If the other pane of
	// the list gets it, the diff pane would go on showing the message.
	if opts.NewContextKey != jump.list.GetKey() && self.c.Context().IsInStack(jump.list) {
		jump.list.HandleRenderToMain()
	}
}

// EndWaitingJump ends the wait of a jump that waits, if there is one. It is for
// leaving the repo, in which the commits that the jump waits for won't arrive
// any more. It must be called on the UI thread.
func (self *CommitJumpHelper) EndWaitingJump() {
	self.endWaiting(self.waiting)
}

// focusDiffOf moves the focus to pane, on top of list, unless it is there
// already, maybe under a popup. It leaves rendering the diff of list to the
// caller. It must be called on the UI thread.
func (self *CommitJumpHelper) focusDiffOf(list types.Context, pane *context.MainContext) {
	current := self.c.Context().CurrentStatic()
	if current == pane && self.c.Context().NextInStack(current) == list {
		return
	}

	self.c.Context().Push(list, types.OnFocusOpts{SkipMainViewUpdate: true})
	pane.ClearSearchString()
	self.c.Context().Push(pane, types.OnFocusOpts{})
}
