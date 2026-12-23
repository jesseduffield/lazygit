package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// WorkingTreeDiffActions implements what the files panel offers on the diff it renders
// into the focused main view: the diff itself, for the commands that need to read lines
// out of it rather than off the screen.
type WorkingTreeDiffActions struct {
	c *ControllerCommon
}

var _ types.FocusedMainViewActions = &WorkingTreeDiffActions{}

func NewWorkingTreeDiffActions(c *ControllerCommon) *WorkingTreeDiffActions {
	return &WorkingTreeDiffActions{c: c}
}

func (self *WorkingTreeDiffActions) context() *context.WorkingTreeContext {
	return self.c.Contexts().Files
}

// PlainDiffLoader hands out a function that gets the working tree's diff for the given
// files, taken from the side of the index that the asking pane shows. A file whose
// rename is staged is asked for under both of its paths, so that its diff comes out as
// the rename that the main view shows.
func (self *WorkingTreeDiffActions) PlainDiffLoader(pane types.DiffPaneContext, paths []string) func() string {
	node := self.context().GetSelected()
	if node == nil {
		return func() string { return "" }
	}
	paths = withPreviousPaths(paths, func(path string) string {
		if file := self.context().FileTreeViewModel.GetFile(path); file != nil {
			return file.PreviousPath
		}
		return ""
	})
	cmdObj := self.c.Git().WorkingTree.WorktreeFileDiffCmdObj(node, git_commands.DiffModePlain, self.showsStagedSide(pane), paths)
	return func() string {
		// An error means there is no diff to be had, which for our purposes is the same
		// as an empty one.
		diff, _ := cmdObj.RunWithOutput()
		return diff
	}
}

// showsStagedSide reports whether the given main pane is the one showing the staged
// side of a file's diff, which is always the lower one.
func (self *WorkingTreeDiffActions) showsStagedSide(pane types.DiffPaneContext) bool {
	return pane.GetKey() == self.c.Contexts().NormalSecondary.GetKey()
}

// PrimaryAction stages the selected diff lines, or takes them back out of the index
// when what is selected is the staged side of the diff.
func (self *WorkingTreeDiffActions) PrimaryAction(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	if self.c.State().GetDiffOptionsManager().ContextSize() == 0 {
		return fmt.Errorf(self.c.Tr.Actions.NotEnoughContextToStage,
			self.c.UserConfig().Keybinding.Universal.IncreaseContextInDiffView)
	}

	linesByFile, onStagedSide, err := self.diffLineSelection(pane, firstBufferLine, lastBufferLine)
	if err != nil {
		return err
	}
	if len(linesByFile) == 0 {
		return nil
	}

	action := stageDiffLines
	if onStagedSide {
		action = unstageDiffLines
	}
	patches, err := self.buildDiffLinesPatches(linesByFile, action)
	if err != nil {
		return err
	}
	return self.applyDiffLinesPatches(pane, firstBufferLine, patches, action)
}

// DiscardSelection throws the selected diff lines away: on the unstaged side out of the
// working tree, and on the staged side out of both the index and the working tree.
func (self *WorkingTreeDiffActions) DiscardSelection(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	if self.c.State().GetDiffOptionsManager().ContextSize() == 0 {
		return fmt.Errorf(self.c.Tr.Actions.NotEnoughContextToDiscard,
			self.c.UserConfig().Keybinding.Universal.IncreaseContextInDiffView)
	}

	linesByFile, onStagedSide, err := self.diffLineSelection(pane, firstBufferLine, lastBufferLine)
	if err != nil {
		return err
	}
	if len(linesByFile) == 0 {
		return nil
	}

	action := discardUnstagedDiffLines
	if onStagedSide {
		action = discardStagedDiffLines
	}
	patches, err := self.buildDiffLinesPatches(linesByFile, action)
	if err != nil {
		return err
	}

	// Staged lines can't be taken out of the working tree if unstaged changes are in
	// the same place. If that is so for some of the files, none is to be acted on, and
	// it is better to say so than to ask something that can't be done.
	if action == discardStagedDiffLines {
		if err := self.checkDiscardStagedDiffLines(patches); err != nil {
			return err
		}
	}

	return self.c.ConfirmIf(!self.c.UserConfig().Gui.SkipDiscardChangeWarning,
		types.ConfirmOpts{
			Title:  self.c.Tr.DiscardChangeTitle,
			Prompt: self.c.Tr.DiscardChangePrompt,
			HandleConfirm: func() error {
				return self.applyDiffLinesPatches(pane, firstBufferLine, patches, action)
			},
		})
}

// DiscardSelectionDisabledReason is nil. Whether staged lines can be discarded depends
// on the unstaged changes near them, and finding that out takes running git. The command
// itself does that, and says why if it can't discard them.
func (self *WorkingTreeDiffActions) DiscardSelectionDisabledReason(types.DiffPaneContext) *types.DisabledReason {
	return nil
}

// EditHunk opens the git hunk holding the selection in an editor, as a patch against
// the index, and applies whatever comes back. It is how you stage something the diff
// can't express — half of a changed line, or a change written differently from either
// side — since what the editor hands back is applied rather than matched against the
// file's own diff.
//
// The hunk is the git one, context and all, rather than lazygit's block of adjacent
// changes: an editable patch is one that still applies, and the context lines are what
// let git place it.
func (self *WorkingTreeDiffActions) EditHunk(
	pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int,
) error {
	linesByFile, onStagedSide, err := self.diffLineSelection(pane, firstBufferLine, lastBufferLine)
	if err != nil {
		return err
	}
	if len(linesByFile) == 0 {
		return nil
	}
	file := linesByFile[0].file

	parsedPatch := patch.Parse(self.c.Git().WorkingTree.WorktreeFileDiff(file, git_commands.DiffModePlain, onStagedSide))
	lineIndices := patch.ChangeLineIndicesForLines(parsedPatch,
		[]patch.LineIdentity{linesByFile[0].lines[0].PatchLineIdentity()})
	if len(lineIndices) == 0 {
		return diffLinesNotFoundError(self.c, file.GetPath())
	}

	hunkIdx := parsedPatch.HunkContainingLine(lineIndices[0])
	hunkStartIdx := parsedPatch.HunkStartIdx(hunkIdx)
	patchText := parsedPatch.
		Transform(patch.TransformOpts{
			Reverse:             onStagedSide,
			IncludedLineIndices: patch.ExpandRange(hunkStartIdx, parsedPatch.HunkEndIdx(hunkIdx)),
			FileNameOverride:    file.GetPath(),
		}).
		FormatPlain()

	patchFilepath, err := self.c.Git().Patch.SaveTemporaryPatch(patchText)
	if err != nil {
		return err
	}

	// The patch is written with a two-line header before its hunk, so the line the
	// user was on sits that much further down the file they are about to edit.
	const headerLineCount = 2
	if err := self.c.Helpers().Files.EditFileAtLineAndWait(patchFilepath,
		lineIndices[0]-hunkStartIdx+headerLineCount+1); err != nil {
		return err
	}

	editedPatchText, err := self.c.Git().File.Cat(patchFilepath)
	if err != nil {
		return err
	}

	self.c.LogAction(self.c.Tr.Actions.ApplyPatch)

	// Everything the editor left behind is taken, this being a patch the user wrote
	// rather than a selection out of one of ours.
	lineCount := strings.Count(editedPatchText, "\n") + 1
	newPatchText := patch.
		Parse(editedPatchText).
		Transform(patch.TransformOpts{
			IncludedLineIndices: patch.ExpandRange(0, lineCount),
			FileNameOverride:    file.GetPath(),
		}).
		FormatPlain()

	if err := self.c.Git().Patch.ApplyPatch(newPatchText, git_commands.ApplyPatchOpts{
		Reverse: onStagedSide,
		Cached:  true,
	}); err != nil {
		return err
	}

	// Block input until the refresh has landed, as the staging commands do: the diff is
	// about to be rebuilt from a file that no longer looks the way it did.
	self.c.RefreshBlockingInput(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	return nil
}

// PatchInclusion is nil: a custom patch is built from a commit's diff, never from the
// working tree's, so no line of this diff is ever in one.
func (self *WorkingTreeDiffActions) PatchInclusion() func(types.DiffLineInfo) bool {
	return nil
}

// diffLinesAction is what is done with the selected lines of the working tree's diff.
type diffLinesAction int

const (
	// stageDiffLines puts lines of the unstaged diff into the index.
	stageDiffLines diffLinesAction = iota
	// unstageDiffLines takes lines of the staged diff back out of the index.
	unstageDiffLines
	// discardUnstagedDiffLines takes lines of the unstaged diff out of the working tree.
	discardUnstagedDiffLines
	// discardStagedDiffLines takes lines of the staged diff out of both the index and the
	// working tree.
	discardStagedDiffLines
)

// readsStagedDiff reports whether the lines the action acts on are those of the staged
// diff, which is where they are found again to build their patch.
func (self diffLinesAction) readsStagedDiff() bool {
	return self == unstageDiffLines || self == discardStagedDiffLines
}

// movesLines reports whether the action moves the lines into the other side's diff,
// rather than throwing them away.
func (self diffLinesAction) movesLines() bool {
	return self == stageDiffLines || self == unstageDiffLines
}

// appliesPatchBackwards reports whether the patch of the lines is applied backwards, to
// take them out of where they are, rather than forwards, to put them somewhere.
func (self diffLinesAction) appliesPatchBackwards() bool {
	return self != stageDiffLines
}

// applyPatchOpts says where the patch of the lines is applied, in this order: to the
// index to stage or unstage them, to the working tree to discard unstaged ones, and to
// both to discard staged ones.
//
// git apply --index would do the last in one go, but it refuses whenever the file has
// unstaged changes at all, wherever they are. The index goes first. If the working tree
// refuses the patch even though it was found to apply, the lines are left unstaged
// rather than gone.
func (self diffLinesAction) applyPatchOpts() []git_commands.ApplyPatchOpts {
	reverse := self.appliesPatchBackwards()
	switch self {
	case stageDiffLines, unstageDiffLines:
		return []git_commands.ApplyPatchOpts{{Cached: true, Reverse: reverse}}
	case discardUnstagedDiffLines:
		return []git_commands.ApplyPatchOpts{{Reverse: reverse}}
	case discardStagedDiffLines:
		return []git_commands.ApplyPatchOpts{{Cached: true, Reverse: reverse}, {Reverse: reverse}}
	}
	return nil
}

// fileDiffLines is the selected change lines of one file of the diff.
type fileDiffLines struct {
	file  *models.File
	lines []types.DiffLineInfo
}

// diffLineSelection resolves what the user has selected in a pane of the focused main
// view to the change lines to act on, and reports whether they are the staged side of
// the diff — which is a question about the pane, so it is the same for every file of a
// directory's diff. When the selection holds no change line, it returns no file, and
// there is nothing to act on.
//
// A directory's diff spans several files, and a patch is of one file, so the lines are
// grouped by the file they belong to, in the order the diff shows the files. If a line
// belongs to no file of the files panel, the diff and the panel disagree. Acting on the
// other lines would do only part of what the user asked for, so this fails instead. It
// also fails if one of the files has merge conflicts.
func (self *WorkingTreeDiffActions) diffLineSelection(
	pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int,
) (linesByFile []fileDiffLines, onStagedSide bool, err error) {
	infos := self.c.Helpers().DiffLine.ChangeLinesInBufferRange(pane.GetView(), firstBufferLine, lastBufferLine)
	infosByPath := lo.GroupBy(infos, func(info types.DiffLineInfo) string { return info.Path })
	paths := lo.Uniq(lo.Map(infos, func(info types.DiffLineInfo, _ int) string { return info.Path }))
	for _, path := range paths {
		file := self.fileForDiffLinePath(path)
		if file == nil {
			return nil, false, diffLinesFileNotFoundError(self.c, path)
		}
		if file.HasInlineMergeConflicts {
			return nil, false, diffLinesOfConflictedFileError(self.c, file.GetPath())
		}
		linesByFile = append(linesByFile, fileDiffLines{file: file, lines: infosByPath[path]})
	}
	return linesByFile, self.showsStagedSide(pane), nil
}

// buildDiffLinesPatches builds the patches for the given action on the selected change
// lines, one per file. If the lines of one file can't be found, no file is to be acted
// on, so every file's patch is built before any is applied.
func (self *WorkingTreeDiffActions) buildDiffLinesPatches(
	linesByFile []fileDiffLines, action diffLinesAction,
) ([]diffLinesPatch, error) {
	patches := make([]diffLinesPatch, 0, len(linesByFile))
	for _, fileLines := range linesByFile {
		p, err := self.buildDiffLinesPatch(fileLines.file, fileLines.lines, action)
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}
	return patches, nil
}

// checkDiscardStagedDiffLines finds out whether the patches for discarding staged lines
// apply, without applying them. It fails, naming the files, if any of them doesn't.
func (self *WorkingTreeDiffActions) checkDiscardStagedDiffLines(patches []diffLinesPatch) error {
	var blockedPaths []string
	for _, p := range patches {
		if p.wholeFile {
			continue
		}
		for _, opts := range discardStagedDiffLines.applyPatchOpts() {
			opts.Check = true
			if err := self.c.Git().Patch.ApplyPatch(p.patch, opts); err != nil {
				blockedPaths = append(blockedPaths, p.file.GetPath())
				break
			}
		}
	}

	if len(blockedPaths) > 0 {
		return discardStagedLinesBlockedError(self.c, blockedPaths)
	}
	return nil
}

func discardStagedLinesBlockedError(c *ControllerCommon, paths []string) error {
	quotedPaths := lo.Map(paths, func(path string, _ int) string { return "'" + path + "'" })
	return errors.New(utils.ResolvePlaceholderString(c.Tr.DiscardStagedLinesBlocked,
		map[string]string{"paths": strings.Join(quotedPaths, ", ")}))
}

// applyDiffLinesPatches applies the patches that buildDiffLinesPatches built, and
// re-renders what that changed. firstBufferLine is where the selection started, which is
// where the work carries on from once the diff has changed under it.
func (self *WorkingTreeDiffActions) applyDiffLinesPatches(
	pane types.DiffPaneContext, firstBufferLine int, patches []diffLinesPatch, action diffLinesAction,
) error {
	self.c.LogAction(self.c.Tr.Actions.ApplyPatch)

	acted := set.New[string]()
	actedSideRemains := false
	for _, p := range patches {
		if err := self.applyDiffLinesPatch(p, action); err != nil {
			return err
		}
		acted.Add(p.file.GetPath())
		actedSideRemains = actedSideRemains || p.changesLeft
	}
	if !actedSideRemains {
		actedSideRemains = self.anyFileHasChangesOnSide(acted, action.readsStagedDiff())
	}

	if self.context().IsSectioned() && !actedSideRemains {
		// With separate sections for staged and unstaged files, the selected row
		// leaves its section with the refresh, so there is nothing left to work on in
		// the main view. Back in the files panel, the selection moves on to the next
		// row of the section.
		self.c.Context().Pop()
	} else {
		// Whether the other side has anything decides which pane the work carries on in.
		// If the lines were staged, they are in the index now, so that side has them. If
		// they were discarded, the other side was not touched, so the model still
		// describes it correctly.
		otherSideHasChanges := action.movesLines() ||
			self.anyFileHasChangesOnSide(set.New[string](), !action.readsStagedDiff())

		// The refresh below queues the re-render of the diff we just changed; this rides it,
		// so that the selection ends up on the change that took the place of the one acted
		// on rather than at a position that means nothing any more — and in the pane the
		// work carries on in, which is not always the one it was in.
		self.revealSelectionInPaneItLandsIn(pane, firstBufferLine, actedSideRemains, otherSideHasChanges)
	}

	// Block input until the refresh has landed, so that a quick second keypress acts on
	// the diff as it now is rather than on the one we just changed.
	self.c.RefreshBlockingInput(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	return nil
}

// fileForDiffLinePath maps the absolute path a diff line carries to the working tree
// file it belongs to, or nil for a path that is no file of this repo's working tree.
func (self *WorkingTreeDiffActions) fileForDiffLinePath(path string) *models.File {
	relativePath := repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), path)
	if relativePath == "" {
		return nil
	}
	return self.context().FileTreeViewModel.GetFile(relativePath)
}

// diffLinesPatch is how the selected change lines of one file are applied.
type diffLinesPatch struct {
	file *models.File

	// Whether the lines are every change of the file's diff. Acting on all of them is
	// acting on the file itself, which is staged or unstaged as a whole.
	wholeFile bool

	// The patch of the lines, where they are not the whole file.
	patch string

	// Whether the diff the lines were found in holds changes they don't cover.
	changesLeft bool
}

// buildDiffLinesPatch builds what applies the given action to the given change lines of
// one file — a line, a hunk, a range — as a patch built from that file's own diff.
//
// Each selected line is looked for by where it sits in the file. This tells the two
// halves of a modified line apart: the deletion and the addition replacing it share a
// position in the new file and differ only in being a deletion. Context lines are not
// selected: a patch of the lines you picked keeps whatever context it needs around
// them by itself.
//
// It fails if none of the lines are in the diff. The diff on screen is then not the
// one it read; either the file changed since the diff was shown, or we read the
// lines wrongly.
func (self *WorkingTreeDiffActions) buildDiffLinesPatch(
	file *models.File, infos []types.DiffLineInfo, action diffLinesAction,
) (diffLinesPatch, error) {
	parsedPatch := patch.Parse(self.c.Git().WorkingTree.WorktreeFileDiff(file, git_commands.DiffModePlain, action.readsStagedDiff()))

	patchLineIndices := patch.ChangeLineIndicesForLines(parsedPatch,
		lo.Map(infos, func(info types.DiffLineInfo, _ int) patch.LineIdentity {
			return info.PatchLineIdentity()
		}))
	if len(patchLineIndices) == 0 {
		return diffLinesPatch{}, diffLinesNotFoundError(self.c, file.GetPath())
	}

	return self.buildPatchOfLineIndices(file, parsedPatch, patchLineIndices, action)
}

// buildPatchOfLineIndices builds what applies the given action to the change lines at
// the given indices of the file's diff, parsedPatch, which is the diff of the side the
// action reads:
//
//   - stage:            read the unstaged diff, apply it to the index
//   - unstage:          read the staged diff, apply it to the index backwards
//   - discard unstaged: read the unstaged diff, apply it to the working tree backwards
//   - discard staged:   read the staged diff, apply it to the index and to the working
//     tree backwards
//
// It records whether the diff holds changes that the lines don't cover. The caller uses
// this to tell whether the side acted on still has anything of this file in it once we
// are done.
func (self *WorkingTreeDiffActions) buildPatchOfLineIndices(
	file *models.File, parsedPatch *patch.Patch, patchLineIndices []int, action diffLinesAction,
) (diffLinesPatch, error) {
	changesLeft := len(patchLineIndices) < changeLineCount(parsedPatch)

	// Acting on every change of a file is acting on the file itself, and saying so is
	// not the same as applying its diff. The diff of a deleted file is its content
	// going away, and putting that into the index line by line leaves an empty file
	// there rather than the deletion; the diff of an added one is its whole content,
	// and taking that back out leaves an empty file in the index rather than an
	// untracked one.
	//
	// Discarding every staged change of a file that has no unstaged ones is discarding
	// all of its changes, and that is done to the file as a whole too. A file that does
	// have unstaged changes has to be acted on with the patch, so that those stay. A
	// modified file can be; an added, deleted or renamed one can't, since its unstaged
	// changes are changes to what the staged ones bring.
	if !changesLeft {
		switch {
		case action.movesLines():
			return diffLinesPatch{file: file, wholeFile: true}, nil
		case action == discardStagedDiffLines && !file.HasUnstagedChanges:
			return diffLinesPatch{file: file, wholeFile: true}, nil
		case action == discardStagedDiffLines && !strings.HasPrefix(file.ShortStatus, "M"):
			return diffLinesPatch{}, discardStagedLinesBlockedError(self.c, []string{file.GetPath()})
		}
	}

	patchToApply := parsedPatch.
		Transform(patch.TransformOpts{
			Reverse:             action.appliesPatchBackwards(),
			IncludedLineIndices: patchLineIndices,
			FileNameOverride:    file.GetPath(),
		}).
		FormatPlain()
	return diffLinesPatch{file: file, patch: patchToApply, changesLeft: changesLeft}, nil
}

// DiscardStagedChangesOfFiles takes all staged changes of the given files out of both
// the index and the working tree, and keeps their unstaged changes. If it can't do this
// for one of the files, it does nothing, and says why.
func (self *WorkingTreeDiffActions) DiscardStagedChangesOfFiles(files []*models.File) error {
	discard, err := self.PrepareDiscardStagedChangesOfFiles(files)
	if err != nil {
		return err
	}
	return discard()
}

// PrepareDiscardStagedChangesOfFiles finds out whether all staged changes of the given
// files can be discarded, and returns what discards them if so. This lets the caller
// ask first, and only if it can be done.
func (self *WorkingTreeDiffActions) PrepareDiscardStagedChangesOfFiles(files []*models.File) (func() error, error) {
	patches := make([]diffLinesPatch, 0, len(files))
	for _, file := range files {
		parsedPatch := patch.Parse(self.c.Git().WorkingTree.WorktreeFileDiff(file, git_commands.DiffModePlain, true))
		p, err := self.buildPatchOfLineIndices(file, parsedPatch, changeLineIndices(parsedPatch), discardStagedDiffLines)
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}

	if err := self.checkDiscardStagedDiffLines(patches); err != nil {
		return nil, err
	}

	return func() error {
		for _, p := range patches {
			if err := self.applyDiffLinesPatch(p, discardStagedDiffLines); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

// applyDiffLinesPatch applies what buildDiffLinesPatch built for the given action.
func (self *WorkingTreeDiffActions) applyDiffLinesPatch(p diffLinesPatch, action diffLinesAction) error {
	if p.wholeFile {
		switch action {
		case unstageDiffLines:
			return self.c.Git().WorkingTree.UnStageFile(p.file.Names(), p.file.Tracked)
		case discardStagedDiffLines:
			return self.c.Git().WorkingTree.DiscardAllFileChanges(p.file)
		default:
			return self.c.Git().WorkingTree.StageFile(p.file.GetPath())
		}
	}
	for _, opts := range action.applyPatchOpts() {
		if err := self.c.Git().Patch.ApplyPatch(p.patch, opts); err != nil {
			return err
		}
	}
	return nil
}

// changeLineIndices returns the indices of a patch's lines that are changes rather than
// context or header.
func changeLineIndices(p *patch.Patch) []int {
	return lo.FilterMap(p.Lines(), func(line *patch.PatchLine, idx int) (int, bool) {
		return idx, line.IsAddition() || line.IsDeletion()
	})
}

// changeLineCount returns how many of a patch's lines are changes rather than context
// or header. A selection of the whole diff covers exactly that many.
func changeLineCount(p *patch.Patch) int {
	return lo.CountBy(p.Lines(), func(line *patch.PatchLine) bool {
		return line.IsAddition() || line.IsDeletion()
	})
}

// revealSelectionInPaneItLandsIn arranges for the selection to carry on where the work
// does, which is not always the pane it was in.
//
// Each side of the diff has a pane of its own, so acting on one usually leaves
// everything where it is. But a pane is only shown while its side has something in it:
// staging the last unstaged change takes the upper pane away, and unstaging the last
// staged one takes the lower one away. The refresh moves the focus into whichever pane
// is left, and this puts the selection there to meet it — on the lines just acted on,
// which are in that pane now, unless they were discarded rather than moved, in which
// case on what is left of the file.
func (self *WorkingTreeDiffActions) revealSelectionInPaneItLandsIn(
	pane types.DiffPaneContext, firstBufferLine int, actedSideRemains bool, otherSideHasChanges bool,
) {
	target := pane
	if !actedSideRemains && otherSideHasChanges {
		target = self.otherPane(pane)
	}

	// Hold input back until the selection is on the change the work carries on from. The
	// refresh holds it until the model is up to date, but the diff is re-rendered after
	// that, and until it has been the selection is still on lines that aren't there any
	// more — so a key pressed meanwhile would act on nothing.
	self.c.GocuiGui().BeginBlockingEvents()
	self.c.Helpers().DiffLine.RevealSelectionAfterAction(pane, target, firstBufferLine, 0,
		self.c.GocuiGui().EndBlockingEvents)
}

// IsSectioned reports whether the files panel has separate sections for staged and
// unstaged files. The two sides of a file's diff are then rows of their own rather
// than two panes of the main view.
func (self *WorkingTreeDiffActions) IsSectioned() bool {
	return self.context().IsSectioned()
}

// SelectRowInOtherSection selects the row of the selected file in the other section of
// the files panel, if the other section has one. The main view then shows the other
// side of the file's diff, and the focus moves into the pane that shows it.
func (self *WorkingTreeDiffActions) SelectRowInOtherSection() {
	files := self.context()
	node := files.GetSelected()
	if node == nil {
		return
	}

	path := node.GetInternalPath()
	other := files.SectionOfSide(node.Section != filetree.StagedSection)
	// The directories of the other section are only expanded if it has the row.
	hasRow := files.GetRoot(other).Some(func(n *filetree.Node[models.File]) bool {
		return n.GetInternalPath() == path
	})
	if !hasRow {
		return
	}

	files.ExpandToPath(path, other)
	if idx, found := files.GetIndexForPath(path, other); found {
		files.SetSelection(idx)
		self.c.PostRefreshUpdate(files)
	}
}

// otherPane returns the main pane that isn't the given one.
func (self *WorkingTreeDiffActions) otherPane(pane types.DiffPaneContext) types.DiffPaneContext {
	if pane.GetKey() == self.c.Contexts().Normal.GetKey() {
		return self.c.Contexts().NormalSecondary
	}
	return self.c.Contexts().Normal
}

// anyFileHasChangesOnSide reports whether any file under the selected node, other than
// the ones named by except, has changes on the given side of the index, as the model
// has them. The model is right about any file the action didn't touch; the ones it did
// touch report for themselves, their entry not being right until the refresh lands.
func (self *WorkingTreeDiffActions) anyFileHasChangesOnSide(except *set.Set[string], staged bool) bool {
	node := self.context().GetSelected()
	if node == nil {
		return false
	}

	found := false
	_ = node.ForEachFile(func(file *models.File) error {
		if except.Includes(file.GetPath()) {
			return nil
		}
		if (staged && file.HasStagedChanges) || (!staged && file.HasUnstagedChanges) {
			found = true
		}
		return nil
	})
	return found
}

var _ lineOriginSource = &WorkingTreeDiffActions{}

// lineOriginDiff returns the diff that pane shows: the staged or the unstaged changes of
// the files that the panel has selected.
func (self *WorkingTreeDiffActions) lineOriginDiff(pane types.DiffPaneContext) (git_commands.DiffSides, bool) {
	if self.context().GetSelected() == nil {
		return git_commands.DiffSides{}, false
	}
	if self.showsStagedSide(pane) {
		return git_commands.DiffOfStagedChanges(), true
	}
	return git_commands.DiffOfUnstagedChanges(), true
}

// hasMergeConflicts reports whether the file at the given absolute path has merge
// conflicts, as the files panel has it.
func (self *WorkingTreeDiffActions) hasMergeConflicts(path string) bool {
	file := self.fileForDiffLinePath(path)
	return file != nil && file.HasMergeConflicts
}

// showLineOrigin selects the commit of one of origins, and the line of the origin in the
// commit's diff. The commits panel has every commit that the working tree is built on.
// For a line of a file with merge conflicts that came from the branch being merged, it
// goes to the commits of that branch in the sub-commits panel instead. The focus moves
// to the diff of the panel.
//
// The jump is recorded in the jump history of the panel, together with the commits that
// the panel had selected. Going back there selects them again, so that the panel doesn't
// stay far down in the history.
func (self *WorkingTreeDiffActions) showLineOrigin(
	pane types.DiffPaneContext, line types.DiffLineInfo, origins helpers.LineOrigins,
) {
	list := self.c.Helpers().LineOrigin.CommitListOfWorkingTreeLines(origins)
	from := self.c.Helpers().CommitJump.PlaceOfSelection(list, line)
	from.Diff = lo.Ternary(self.showsStagedSide(pane), context.JumpDiffOfStagedChanges, context.JumpDiffOfUnstagedChanges)
	self.c.Helpers().LineOrigin.ShowOriginInCommitList(list, origins, from)
}
