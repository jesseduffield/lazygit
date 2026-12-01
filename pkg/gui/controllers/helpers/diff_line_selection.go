package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Putting a selection in the focused main view: where it starts out, where a jump
// leaves it, and how it is widened to a whole change block. All three are answered
// from what the view is showing, as recovered by the queries next door.

// EstablishSelection turns on the focused main view's selection once the view has
// been focused. clickedViewLine is the view line a click pointed at, or -1 for
// keyboard focus, which points at no particular line and so starts at the first
// change line on screen.
//
// Focusing never moves the view: you focus the diff you are reading in order to point
// at something in it, so the selection goes where you are looking rather than the
// view going where the selection would like to be. With no change line on screen at
// all — a long stretch of context — it lands on the middle visible line, the likeliest
// one to be the one being read.
//
// With hunk mode configured as the default the selection widens to the whole change
// block: keyboard focus lands on the first block on screen, and a click on a change
// line selects that line's block, ready to act on. A click on context still selects
// just that line — the click points at it precisely, so it stays editable.
func (self *DiffLineHelper) EstablishSelection(mainContext *context.MainContext, clickedViewLine int) {
	mainContext.ResetDiffSelectMode()
	view := mainContext.GetView()

	// The pane may hold nothing to act on: a diff of a binary file or an empty commit,
	// or content that is no diff of the panel's at all. Rendering it worked that out,
	// so the pane is already showing no selection and there is nowhere to put one.
	if !mainContext.HasSelectableContent() {
		return
	}

	if clickedViewLine >= 0 {
		// Remember where the click landed so that a drag that follows anchors its range
		// there, even when this click selects a whole hunk.
		mainContext.SetDragAnchorViewLine(clickedViewLine)
		if self.hunkModeApplies(view, clickedViewLine) && self.IsChangeLine(view, clickedViewLine) {
			mainContext.DiffSelectState().Mode = types.DiffSelectModeHunk
			self.SelectChangeBlock(mainContext, clickedViewLine, false)
			return
		}
		self.ShowSelectionAtLine(view, clickedViewLine, false)
		return
	}

	target, ok := self.changeToSelectOnScreen(view)
	if !ok {
		self.ShowSelectionAtLine(view, view.MiddleVisibleLineIdx(), false)
		return
	}
	if self.hunkModeApplies(view, target) {
		mainContext.DiffSelectState().Mode = types.DiffSelectModeHunk
		self.SelectChangeBlock(mainContext, target, false)
		return
	}
	self.ShowSelectionAtLine(view, target, false)
}

// PlaceNavigationTarget moves the pane's selection to the row a jump found, bringing
// it on screen if it isn't already. With no selection to move — a pane that isn't
// focused, or one showing a diff with nothing selectable in it — all a jump can do is
// scroll the row to the top of the view, or as close to the top as the end of the diff
// allows.
//
// alignTop asks for the target to become the view's top line, so that everything that
// begins there is on screen. It only applies to a target the view has to scroll to: a
// jump to something already on screen leaves the view alone, there being nothing to
// gain from moving what the user is looking at. In hunk mode what ends up selected is
// the first change block at or below the target. The view scrolls to show more of the
// block if it is cut off at the bottom, but keeps the target on screen, so a target
// at the top stays there. A large context size can put the block further down than a
// screenful; the selection is then scrolled into view as any other jump's is, and the
// alignment gives way to that.
//
// A jump that aligns its target to the top also scrolls the view back to the left
// edge, whether or not the target is on screen already. Such a jump goes to a file, and
// the user goes there to read the file from its start.
func (self *DiffLineHelper) PlaceNavigationTarget(
	pane types.DiffPaneContext, target int, alignTop bool,
) {
	view := pane.GetView()
	if !view.Highlight {
		view.SetOrigin(0, originYWithTargetAtTop(pane, target))
		return
	}
	if alignTop {
		view.SetOriginX(0)
		self.scrollTargetToTop(pane, target)
	}
	// Jumping to another block or file moves the cursor without shift held, so a
	// range that grows only while shift is held collapses rather than stretching all
	// the way to the target. A sticky range stretches instead; this is the point of
	// being sticky.
	self.CollapseNonStickyRange(pane)
	if pane.DiffSelectState().Mode == types.DiffSelectModeHunk {
		self.SelectChangeBlock(pane, target, true)
		return
	}
	// Line mode leaves a single-line selection at the target; an active range extends
	// to it, the anchor being untouched.
	self.ShowSelectionAtLine(view, target, true)
}

// scrollTargetToTop scrolls the given row of the diff to the top of the view, leaving
// the view where it is when that row is on screen already.
func (self *DiffLineHelper) scrollTargetToTop(pane types.DiffPaneContext, target int) {
	originY, height := pane.GetViewTrait().ViewPortYBounds()
	if target >= originY && target < originY+height {
		return
	}
	pane.GetView().SetOriginY(originYWithTargetAtTop(pane, target))
}

// originYWithTargetAtTop returns the origin that puts the given row of the diff at the
// top of the view. The last screenful of the diff is as far as it goes, so that the
// view doesn't scroll past the end of what it is showing.
func originYWithTargetAtTop(pane types.DiffPaneContext, target int) int {
	_, height := pane.GetViewTrait().ViewPortYBounds()
	return min(target, max(0, pane.GetView().ViewLinesHeight()-height))
}

// CollapseNonStickyRange drops a range that only grows while shift is held back to a
// single line at the cursor.
func (self *DiffLineHelper) CollapseNonStickyRange(pane types.DiffPaneContext) {
	sel := pane.DiffSelectState()
	if sel.Mode == types.DiffSelectModeRange && !sel.RangeIsSticky {
		sel.Mode = types.DiffSelectModeLine
		pane.GetView().CancelRangeSelect()
	}
}

// changeToSelectOnScreen returns the change line keyboard focus establishes the
// selection on. In hunk mode that is the first block that begins on screen, so that
// the block being offered up is one the user can see the extent of, falling back to a
// block that reaches into the view from above — a change longer than the screen, where
// there is nothing else to offer. Line by line it is simply the first change line on
// screen. ok is false when the viewport shows no change at all.
func (self *DiffLineHelper) changeToSelectOnScreen(view *gocui.View) (int, bool) {
	if self.c.UserConfig().Gui.UseHunkModeInDiffView {
		return self.FirstChangeBlockInView(view)
	}
	return self.FirstChangeLineInView(view)
}

// hunkModeApplies reports whether an established selection should start out as the
// whole change block around the given change line. That's what the config asks for,
// except over a file shown as one solid block of changes, where it would select the
// whole file — see IsSingleHunkForWholeFile.
func (self *DiffLineHelper) hunkModeApplies(view *gocui.View, changeViewLine int) bool {
	return self.c.UserConfig().Gui.UseHunkModeInDiffView &&
		!self.IsSingleHunkForWholeFile(view, changeViewLine)
}

// ShowSelectionAtLine moves the focused main view's selection to the given view line,
// clamped to the content. scrollIntoView scrolls the line into view when it's
// off-screen, for navigating to it; a click leaves it false, the clicked line being on
// screen already.
func (self *DiffLineHelper) ShowSelectionAtLine(view *gocui.View, lineIdx int, scrollIntoView bool) {
	view.FocusPoint(0, lo.Clamp(lineIdx, 0, max(0, view.ViewLinesHeight()-1)), scrollIntoView)

	// A search carries on from where the selection now is, so that stepping to the
	// next match goes to the one after it rather than the one after the match the
	// user last stepped to.
	view.SetNearestSearchPosition()
}

// SelectChangeBlock selects the whole change block around the given change line, for
// hunk mode: the cursor goes to the block's first line and the range anchor to its
// last, so the native range highlight spans the block. With no block to be found —
// a diff with no changes in it — it falls back to a single-line selection.
//
// scrollIntoView brings as much of the block on screen as fits, for the commands that
// mean to go there. If the given line comes before the block and is on screen, such as
// the header of a file that a jump went to, it stays on screen too. A click leaves
// scrollIntoView false, so that the view doesn't move under the mouse when the block
// the click landed in starts above the viewport.
func (self *DiffLineHelper) SelectChangeBlock(
	pane types.DiffPaneContext, changeViewLine int, scrollIntoView bool,
) {
	view := pane.GetView()
	start, end, ok := self.ChangeBlockBounds(view, changeViewLine)
	if !ok {
		pane.DiffSelectState().Mode = types.DiffSelectModeLine
		view.CancelRangeSelect()
		self.ShowSelectionAtLine(view, changeViewLine, scrollIntoView)
		return
	}
	if scrollIntoView {
		originY, height := pane.GetViewTrait().ViewPortYBounds()
		view.SetOriginY(originShowingChangeBlock(
			originY, height, view.ViewLinesHeight(), min(changeViewLine, start), start, end))
	}
	view.SetRangeSelectStart(end)
	self.ShowSelectionAtLine(view, start, false)
}

// originShowingChangeBlock returns the origin at which a view of the given height
// shows as much as it can of the change block from view line start to view line end,
// out of numLines lines in all. If all of them fit in the view, it shows them from the
// first.
//
// Otherwise the block's first line has to be on screen. If it isn't, it goes to the
// middle of the view, as a line that the view scrolls to always does. If the block's
// last line or the line below it is then below the view, the view scrolls on until
// both are on screen, but no further than to put the first line at the top. The line
// below the block shows where the block ends. Without it, a block that ends on the
// view's bottom row would look the same as one that the view cuts off there.
//
// top is a line at or before start that is to stay on screen too, such as the header
// of the file the block is in. The view then scrolls no further than to put top at the
// top. If top is above the view, it doesn't hold the view back. Pass start if there is
// no such line.
func originShowingChangeBlock(origin, height, numLines, top, start, end int) int {
	if numLines <= height {
		return 0
	}
	if start < origin || start >= origin+height {
		origin = lo.Clamp(start-height/2, 0, numLines-height)
	}
	if top < origin {
		top = start
	}
	last := min(end+1, numLines-1)
	if last >= origin+height {
		origin += min(last+1-(origin+height), top-origin)
	}
	return origin
}

// SelectedHunkBounds returns the change block selected in hunk mode. The range
// anchor stays on the block's far end when a click moves the cursor before its
// handler runs, so it still identifies the selected block.
func (self *DiffLineHelper) SelectedHunkBounds(view *gocui.View) (int, int, bool) {
	anchor := view.RangeSelectStartY()
	if anchor < 0 {
		return 0, 0, false
	}
	return self.ChangeBlockBounds(view, anchor)
}

// RefreshInclusionGutter updates the marks drawn over the diff in the main pane, which
// say which of its lines are in the custom patch being built from it.
//
// They are shown whenever the pane shows a diff the patch is being built from, whether
// or not it has the focus. The pane beside it previews the patch all the while, and the
// marks show the same lines from the side of the diff. A diff of some other commit gets
// none, since a patch built from another commit says nothing about the lines of this one.
//
// Call it whenever either of those can have changed: as a pane's content settles, and
// when the patch itself changes.
func (self *DiffLineHelper) RefreshInclusionGutter() {
	view := self.c.Contexts().Normal.GetView()

	included := self.gutterInclusion()
	if included == nil {
		view.SetInclusionGutter(false, nil)
		return
	}

	resolved := self.resolveDiffLines(diffLineContents(view))
	marks := make([]bool, len(resolved))
	for i, row := range resolved {
		if row.ok && row.info.IsChange() {
			marks[i] = included(row.info)
		}
	}
	view.SetInclusionGutter(true, marks)
}

// ShowsInclusionGutter reports whether the custom patch's marks are drawn over what the
// given view is being given to show: the upper main pane, while it shows the diff of a
// panel the patch is being built from.
//
// It goes by what is known before the content arrives, so that a render can be laid out
// to the width the gutter leaves it. Whether the diff turns out to have any change lines
// to mark doesn't come into it.
func (self *DiffLineHelper) ShowsInclusionGutter(view *gocui.View) bool {
	return view == self.c.Contexts().Normal.GetView() && self.gutterInclusion() != nil
}

// gutterInclusion is patchInclusion for the gutter over the upper main pane, which is
// shown only over the panel's diff and not, say, over a message in its place.
func (self *DiffLineHelper) gutterInclusion() func(types.DiffLineInfo) bool {
	if !self.c.Contexts().Normal.ContentIsDiff() {
		return nil
	}
	return self.patchInclusion()
}

// patchInclusion asks the panel whose diff the main pane is showing which of that diff's
// lines are in the custom patch being built from it, and answers nil where there is no
// such patch.
func (self *DiffLineHelper) patchInclusion() func(types.DiffLineInfo) bool {
	// The side panel nearest the top of the stack, whether it holds the focus itself or
	// either main pane above it does.
	sidePanel := self.c.Context().CurrentSide()
	actions, ok := sidePanel.GetFocusedMainViewDiffSource().(types.FocusedMainViewActions)
	if !ok {
		return nil
	}
	return actions.PatchInclusion()
}

// ShowsCustomPatch reports whether the given view is the one previewing the custom patch
// being built, which is the lower pane while a patch is being built from the diff in the
// upper one.
func (self *DiffLineHelper) ShowsCustomPatch(view *gocui.View) bool {
	return view == self.c.Contexts().NormalSecondary.GetView() && self.patchInclusion() != nil
}
