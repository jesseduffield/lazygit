package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// CommitDiffActions implements what a panel showing a commit's diff offers on that diff
// in the focused main view. Five panels do: the commit files panel shows the diff of one
// file of a commit, and the commits, sub-commits, stash and reflog panels the whole diff
// of whatever they have selected. They all offer the same thing and differ only in which
// diff they show, so they share this, each saying which diff that is.
type CommitDiffActions struct {
	c *ControllerCommon

	// The panel this belongs to, and what it is showing the diff of — nil when it has
	// nothing selected, and so no diff.
	panel  types.Context
	target func() *commitDiffTarget
}

// commitDiffTarget is the diff a panel is showing: the two ends of it, whether it goes
// from the second end to the first, and whether it belongs to a commit lazygit may
// rewrite.
type commitDiffTarget struct {
	from      string
	to        string
	reverse   bool
	canRebase bool
}

var _ types.FocusedMainViewActions = &CommitDiffActions{}

func NewCommitDiffActions(
	c *ControllerCommon, panel types.Context, target func() *commitDiffTarget,
) *CommitDiffActions {
	return &CommitDiffActions{c: c, panel: panel, target: target}
}

// PlainDiffLoader hands out a function that gets the diff the asking pane is showing,
// for the given files — the commit's diff as in the main view, only without the commit's
// message and stat above it, or the diff the custom patch is previewed as, whose lines
// are the patch's own rather than the commit's.
//
// The patch's own diff is handed out whole: it is only ever as big as the patch, and it
// names its files under the trees the patch was materialized into rather than under the
// paths asked for.
//
// A renamed file is asked for under both of its paths, so that its diff comes out as
// the rename that the main view shows. The diff honours diffing mode, so that it is of
// the same two ends that the main view is showing.
func (self *CommitDiffActions) PlainDiffLoader(pane types.DiffPaneContext, paths []string) func() string {
	if self.showsCustomPatch(pane) {
		return self.customPatchDiffLoader()
	}

	target := self.target()
	if target == nil {
		return func() string { return "" }
	}
	from, reverse := self.patchEndpoints(target)
	git := self.c.Git()
	return func() string {
		// An error leaves the renames unknown, which costs only the lines of renamed files
		files, _ := filesInDiffBetween(git, from, target.to, reverse)
		// An error means there is no diff to be had, which for our purposes is the same
		// as an empty one.
		diff, _ := git.WorkingTree.ShowFileDiffCmdObj(
			from, target.to, reverse, withPreviousPaths(paths, files.previousPath), git_commands.DiffModePlain,
		).RunWithOutput()
		return diff
	}
}

// customPatchDiffLoader returns a function that gets the diff the custom patch is
// previewed as, as git writes it — the diff behind what the pane previewing the patch
// shows, in which the lines shown there can be found again. It must be called on the UI
// thread; the function that it returns may be called on any goroutine.
func (self *CommitDiffActions) customPatchDiffLoader() func() string {
	treesDir := self.c.Git().Patch.PatchBuilder.TempDir()
	if treesDir == "" {
		return func() string { return "" }
	}
	cmdObj := self.c.Git().Diff.CustomPatchDiffCmdObj(treesDir, git_commands.DiffModePlain)
	return func() string {
		// An error means the two trees differ, as they do for any patch with something
		// in it. We are after the diff itself either way.
		diff, _ := cmdObj.RunWithOutput()
		return diff
	}
}

// PrimaryAction takes the selected lines into the custom patch being built from this
// diff, or back out of it when the first of them is already in — the same toggling the
// commit files panel does to a whole file at a time.
//
// The commit is not touched, so the diff stays as it is: what changes is the patch
// beside it, and which of its lines are marked as being in that patch.
func (self *CommitDiffActions) PrimaryAction(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	// In the pane showing the patch, the lines are the patch's own, so there they only
	// come back out of it.
	if self.showsCustomPatch(pane) {
		return self.removePatchLines(pane, firstBufferLine, lastBufferLine)
	}

	if self.c.State().GetDiffOptionsManager().ContextSize() == 0 {
		return fmt.Errorf(self.c.Tr.Actions.NotEnoughContextForCustomPatch,
			self.c.UserConfig().Keybinding.Universal.IncreaseContextInDiffView)
	}

	target := self.target()
	if target == nil {
		return nil
	}
	lines := self.c.Helpers().DiffLine.ChangeLinesInBufferRange(pane.GetView(), firstBufferLine, lastBufferLine)
	if len(lines) == 0 {
		return nil
	}
	selection, err := self.selectionByFile(lines)
	if err != nil {
		return err
	}

	patchBuilder := self.c.Git().Patch.PatchBuilder
	from, reverse := self.patchEndpoints(target)
	// A patch is built from one diff, so building from another one means giving up the
	// patch there is — which the user is asked about, as entering the patch builder asks.
	mustDiscardPatch := patchBuilder.Active() && patchBuilder.NewPatchRequired(from, target.to, reverse)
	return self.c.ConfirmIf(mustDiscardPatch, types.ConfirmOpts{
		Title:  self.c.Tr.DiscardPatch,
		Prompt: self.c.Tr.DiscardPatchConfirm,
		HandleConfirm: func() error {
			if mustDiscardPatch {
				patchBuilder.Reset()
			}
			if !patchBuilder.Active() {
				patchBuilder.Start(from, target.to, reverse, target.canRebase)
			}

			err := self.togglePatchLines(selection)
			// Taking the last line back out ends the patch rather than leaving an empty
			// one, so that the pane previewing it and the marks over the diff go with it.
			// The same goes for a patch just started that no line could be put into.
			if patchBuilder.IsEmpty() {
				patchBuilder.Reset()
			}
			if err != nil {
				return err
			}

			// The diff on screen is the one the marks belong to, so they can be brought up
			// to date at once rather than waiting for the render below.
			self.c.Helpers().DiffLine.RefreshInclusionGutter()

			// The selection moves on past the lines just toggled, to the next change of
			// the diff — which is still there, a toggle leaving the diff as it was, so
			// hold input back until it has moved: a second press meanwhile would toggle
			// the same lines straight back.
			self.c.GocuiGui().BeginBlockingEvents()
			self.c.Helpers().DiffLine.RevealSelectionAfterAction(pane, pane, firstBufferLine, len(lines),
				self.c.GocuiGui().EndBlockingEvents)

			// The panel's own render, which is all that is needed: the marks over the diff
			// and the patch previewed beside it have changed, while the commit has not.
			self.c.PostRefreshUpdate(self.panel)
			return nil
		},
	})
}

// removePatchLines takes the selected lines of the custom patch out of it. The primary
// action does this in the pane showing the patch: everything shown there is in the patch
// already, so there is nothing else it could mean.
//
// A line of the patch is named by its position among its file's changes, counted in the
// diff the patch is shown as. That position is the same one the line has among the
// changes the patch holds for that file. Line numbers would not do: a patch that leaves
// an earlier addition out numbers everything after it differently from the commit's diff.
func (self *CommitDiffActions) removePatchLines(
	pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int,
) error {
	lines := self.c.Helpers().DiffLine.ChangeLinesInBufferRange(pane.GetView(), firstBufferLine, lastBufferLine)
	if len(lines) == 0 {
		return nil
	}

	patchBuilder := self.c.Git().Patch.PatchBuilder
	files, err := self.filesInDiff()
	if err != nil {
		return err
	}
	indicesByFilename := map[string][]int{}
	for path, ordinals := range self.c.Helpers().DiffLine.ChangeLineOrdinals(self.customPatchDiffLoader()(), lines) {
		filename := self.patchBuilderPath(path)
		if filename == "" {
			return diffLinesFileNotFoundError(self.c, path)
		}
		included := patchBuilder.IncludedChangeLineIndices(filename)
		indices := []int{}
		for _, ordinal := range ordinals {
			if ordinal < len(included) {
				indices = append(indices, included[ordinal])
			}
		}
		if len(indices) == 0 {
			return diffLinesNotFoundError(self.c, filename)
		}
		indicesByFilename[filename] = indices
	}
	for filename, indices := range indicesByFilename {
		if err := patchBuilder.RemoveFileLineRange(filename, files.previousPath(filename), indices); err != nil {
			return err
		}
	}
	// Taking the last line out ends the patch rather than leaving an empty one, as it does
	// in the diff beside this pane.
	if patchBuilder.IsEmpty() {
		patchBuilder.Reset()
	}

	self.c.Helpers().DiffLine.RefreshInclusionGutter()

	// The lines are gone from the patch, so the selection carries on from where they were,
	// as unstaging leaves it. Input is held until it has moved, so that a second press acts
	// on the patch as it now is.
	self.c.GocuiGui().BeginBlockingEvents()
	self.c.Helpers().DiffLine.RevealSelectionAfterAction(pane, pane, firstBufferLine, 0,
		self.c.GocuiGui().EndBlockingEvents)

	self.c.PostRefreshUpdate(self.panel)
	return nil
}

// DiscardSelection takes the selected lines out of the commit they are part of, by
// building a patch of exactly those lines and removing that patch from the commit. It is
// a rebase, so a later commit that touches the same lines can conflict with it.
//
// The patch it needs is its own, so a patch being built is given up first — which the
// prompt says, there being no way to get it back.
func (self *CommitDiffActions) DiscardSelection(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	target := self.target()
	if target == nil {
		return nil
	}
	lines := self.c.Helpers().DiffLine.ChangeLinesInBufferRange(pane.GetView(), firstBufferLine, lastBufferLine)
	if len(lines) == 0 {
		return nil
	}
	commitIndex := self.indexOfTargetCommit(target)
	if commitIndex == -1 {
		return errors.New(utils.ResolvePlaceholderString(self.c.Tr.CommitNotInCommitsPanel,
			map[string]string{"hash": utils.ShortHash(target.to)}))
	}
	selection, err := self.selectionByFile(lines)
	if err != nil {
		return err
	}

	patchBuilder := self.c.Git().Patch.PatchBuilder
	prompt := lo.Ternary(patchBuilder.IsEmpty(),
		self.c.Tr.DiscardLinesFromCommitPrompt,
		self.c.Tr.DiscardLinesFromCommitPromptWithReset)

	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.DiscardLinesFromCommitTitle,
		Prompt: prompt,
		HandleConfirm: func() error {
			from, reverse := self.patchEndpoints(target)
			patchBuilder.Reset()
			patchBuilder.Start(from, target.to, reverse, target.canRebase)
			if err := self.togglePatchLines(selection); err != nil {
				// This patch exists only to be removed from the commit, so don't leave it
				// behind.
				patchBuilder.Reset()
				return err
			}
			if patchBuilder.IsEmpty() {
				return nil
			}

			// The rebase runs on a worker, which may not read the model, so the commits
			// it rewrites are taken here.
			commits := self.c.Model().Commits
			return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
				Message:              self.c.Tr.RebasingStatus,
				HideWorkingTreeState: true,
			}, func(gocui.Task) error {
				self.c.LogAction(self.c.Tr.Actions.RemovePatchFromCommit)
				err := self.c.Git().Patch.DeletePatchesFromCommit(commits, commitIndex)
				return self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(err)
			})
		},
	})
	return nil
}

// DiscardSelectionDisabledReason says why the selected lines can't be taken out of the
// commit: doing so rewrites it, which is only ours to do for a commit of the branch we
// are on, and not while a rebase is already under way. In the pane previewing the custom
// patch there is nothing to discard from — the lines there are the patch's, and space
// takes them back out of it.
func (self *CommitDiffActions) DiscardSelectionDisabledReason(pane types.DiffPaneContext) *types.DisabledReason {
	if self.showsCustomPatch(pane) {
		return &types.DisabledReason{Text: self.c.Tr.CannotDiscardFromCustomPatchView, ShowErrorInPanel: true}
	}
	target := self.target()
	if target == nil || !target.canRebase {
		return &types.DisabledReason{Text: self.c.Tr.CanOnlyDiscardFromLocalCommits, ShowErrorInPanel: true}
	}
	if self.c.Git().Status.WorkingTreeState().Any() {
		return &types.DisabledReason{Text: self.c.Tr.CantPatchWhileRebasingError, ShowErrorInPanel: true}
	}
	if self.c.State().GetDiffOptionsManager().ContextSize() == 0 {
		return &types.DisabledReason{
			Text: fmt.Sprintf(self.c.Tr.Actions.NotEnoughContextToRemoveLines,
				self.c.UserConfig().Keybinding.Universal.IncreaseContextInDiffView),
			ShowErrorInPanel: true,
		}
	}
	return nil
}

// PatchInclusion says which lines of the commit's diff are in the custom patch being
// built from it. nil when there is no such patch: none is being built at all, or the one
// being built is of another diff, whose lines are not these however alike they look.
func (self *CommitDiffActions) PatchInclusion() func(types.DiffLineInfo) bool {
	patchBuilder := self.c.Git().Patch.PatchBuilder
	target := self.target()
	if !patchBuilder.Active() || target == nil {
		return nil
	}
	from, reverse := self.patchEndpoints(target)
	if patchBuilder.NewPatchRequired(from, target.to, reverse) {
		return nil
	}

	// Which lines of a file are in the patch is asked of the patch builder per file, and
	// a diff can span many, so each is asked about when a line of it first comes up.
	includedByPath := map[string]*set.Set[patch.LineIdentity]{}
	return func(info types.DiffLineInfo) bool {
		path := self.patchBuilderPath(info.Path)
		if path == "" {
			return false
		}
		included, asked := includedByPath[path]
		if !asked {
			included = set.NewFromSlice(patchBuilder.IncludedLineIdentities(path))
			includedByPath[path] = included
		}
		return included.Includes(info.PatchLineIdentity())
	}
}

// commitDiffSelection is the selected lines of a commit's diff, by the file they belong
// to: a patch is built a file at a time, while a selection can span several of them.
type commitDiffSelection struct {
	// What the diff says about each of the files it covers.
	files commitDiffFiles

	// The files the selection covers, in the order the diff shows them.
	paths []string

	// Per file, the lines of it that are selected.
	linesByPath map[string][]patch.LineIdentity
}

// selectionByFile groups the given lines of the commit's diff by the file they belong
// to. If a line belongs to no file of the diff, the diff on screen and the one the
// patch is built from disagree, so this fails and we build nothing.
func (self *CommitDiffActions) selectionByFile(lines []types.DiffLineInfo) (commitDiffSelection, error) {
	files, err := self.filesInDiff()
	if err != nil {
		return commitDiffSelection{}, err
	}
	selection := commitDiffSelection{files: files, linesByPath: map[string][]patch.LineIdentity{}}
	for _, line := range lines {
		path := self.patchBuilderPath(line.Path)
		if _, ok := files[path]; !ok {
			return commitDiffSelection{}, diffLinesFileNotFoundError(self.c, line.Path)
		}
		if _, seen := selection.linesByPath[path]; !seen {
			selection.paths = append(selection.paths, path)
		}
		selection.linesByPath[path] = append(selection.linesByPath[path], line.PatchLineIdentity())
	}
	return selection, nil
}

// togglePatchLines takes the selected lines of the commit's diff into the custom patch,
// or out of it. The first line of the selection decides which of the two happens, once
// for the whole selection: pointing at a line that is already in the patch takes the
// whole selection out of it, as toggling a selection of files in the commit files panel
// does.
func (self *CommitDiffActions) togglePatchLines(selection commitDiffSelection) error {
	patchBuilder := self.c.Git().Patch.PatchBuilder
	files, paths := selection.files, selection.paths

	indicesByPath := map[string][]int{}
	wholeFileByPath := map[string]bool{}
	for _, path := range paths {
		indices, everyChange, err := patchBuilder.PatchLineIndicesForLines(
			path, files.previousPath(path), selection.linesByPath[path])
		if err != nil {
			return err
		}
		if len(indices) == 0 {
			return diffLinesNotFoundError(self.c, path)
		}
		indicesByPath[path] = indices

		// Selecting every change of a file the commit adds or deletes is selecting the
		// file: what the commit did to it is not something its content lines can carry,
		// so a patch of those alone would move the content and leave the file behind.
		wholeFileByPath[path] = everyChange && files.isWholeFileOperation(path)
	}

	included, err := patchBuilder.GetFileIncLineIndices(paths[0], files.previousPath(paths[0]))
	if err != nil {
		return err
	}
	removing := lo.Contains(included, indicesByPath[paths[0]][0])

	for _, path := range paths {
		previousPath := files.previousPath(path)
		var err error
		switch {
		case wholeFileByPath[path] && removing:
			err = patchBuilder.RemoveFile(path, previousPath)
		case wholeFileByPath[path]:
			err = patchBuilder.AddFileWhole(path, previousPath)
		case removing:
			err = patchBuilder.RemoveFileLineRange(path, previousPath, indicesByPath[path])
		default:
			err = patchBuilder.AddFileLineRange(path, previousPath, indicesByPath[path])
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// commitDiffFiles records what the diff a patch is being built from says about each of
// the files it covers, by the path the diff shows them under.
type commitDiffFiles map[string]*models.CommitFile

// previousPath says what a file of the diff was called before, and is empty for one
// that wasn't renamed. A renamed file's diff only comes out as a rename when git is
// asked about both of its paths, and its lines are numbered in the file under its old
// name, so the patch builder has to be told the old path along with them.
func (self commitDiffFiles) previousPath(path string) string {
	if file, ok := self[path]; ok {
		return file.PreviousPath
	}
	return ""
}

// isWholeFileOperation reports whether what the commit did to this file is something
// its diff's content lines don't say: creating it or deleting it, which the file
// header carries and a patch built from lines alone would leave out.
func (self commitDiffFiles) isWholeFileOperation(path string) bool {
	file, ok := self[path]
	return ok && (file.Added() || file.Deleted())
}

// filesInDiff asks git which files the diff a patch is being built from covers, and
// what it does to each.
func (self *CommitDiffActions) filesInDiff() (commitDiffFiles, error) {
	target := self.target()
	if target == nil {
		return nil, nil
	}
	from, reverse := self.patchEndpoints(target)
	return filesInDiffBetween(self.c.Git(), from, target.to, reverse)
}

// filesInDiffBetween asks git which files the diff from one ref to another covers, and
// what it does to each. reverse says whether the diff goes the other way.
func filesInDiffBetween(git *commands.GitCommand, from string, to string, reverse bool) (commitDiffFiles, error) {
	files, err := git.Loaders.CommitFileLoader.GetFilesInDiff(from, to, reverse)
	if err != nil {
		return nil, err
	}

	return lo.SliceToMap(files, func(file *models.CommitFile) (string, *models.CommitFile) {
		return file.Path, file
	}), nil
}

// patchEndpoints gives the two ends of the diff a patch is built from. They are the ends
// of the diff shown, except in diffing mode, where what is shown is a diff against
// another ref, possibly the other way around.
func (self *CommitDiffActions) patchEndpoints(target *commitDiffTarget) (string, bool) {
	return self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(target.from, target.reverse)
}

// patchBuilderPath turns the absolute path a diff line carries into the repo-relative
// one the patch builder keys a file by, and "" for a path that is no file of this repo.
func (self *CommitDiffActions) patchBuilderPath(path string) string {
	return repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), path)
}

// indexOfTargetCommit finds the commit the diff belongs to among the commits of the
// branch we are on, which is how a rebase is told which commit to rewrite. -1 when it
// isn't one of them, in which case there is nothing we can rewrite.
func (self *CommitDiffActions) indexOfTargetCommit(target *commitDiffTarget) int {
	return lo.IndexOf(
		lo.Map(self.c.Model().Commits, func(commit *models.Commit, _ int) string { return commit.Hash() }),
		target.to)
}

// showsCustomPatch reports whether the given main pane is the one previewing the custom
// patch being built, rather than the commit's diff — which for a commit's diff is always
// the lower one.
func (self *CommitDiffActions) showsCustomPatch(pane types.DiffPaneContext) bool {
	return pane.GetKey() == self.c.Contexts().NormalSecondary.GetKey()
}

var _ lineOriginSource = &CommitDiffActions{}

// lineOriginDiff returns the diff that the panel shows, if there is a list of commits
// that shows where its lines came from.
func (self *CommitDiffActions) lineOriginDiff(types.DiffPaneContext) (git_commands.DiffSides, bool) {
	if self.lineOriginList() == nil {
		return git_commands.DiffSides{}, false
	}

	target := self.target()
	if target == nil {
		return git_commands.DiffSides{}, false
	}
	if target.reverse {
		return git_commands.DiffBetweenRevisions(target.to, target.from), true
	}
	return git_commands.DiffBetweenRevisions(target.from, target.to), true
}

// hasMergeConflicts is false: the diff is one of commits, which have no conflicts.
func (self *CommitDiffActions) hasMergeConflicts(string) bool {
	return false
}

// showLineOrigin selects the commit of one of origins in the list that lineOriginList
// returns, and the line of the origin in the commit's diff. From the commit files panel,
// it goes back to the list, where the commits around the one that last changed the line
// and its message are on screen.
func (self *CommitDiffActions) showLineOrigin(
	_ types.DiffPaneContext, line types.DiffLineInfo, origins helpers.LineOrigins,
) {
	list := self.lineOriginList()
	self.c.Helpers().LineOrigin.ShowOriginInCommitList(list, origins, self.jumpStart(list, line))
}

// jumpStart returns the place in the jump history of list that a jump from line
// starts at: the commits whose diff the panel shows, and line. For the commit files
// panel, these are the commits whose files it shows; selecting them in list shows the
// line in their diff.
func (self *CommitDiffActions) jumpStart(list types.Context, line types.DiffLineInfo) context.JumpHistoryEntry {
	if self.panel.GetKey() != context.COMMIT_FILES_CONTEXT_KEY {
		return self.c.Helpers().CommitJump.PlaceOfSelection(list, line)
	}

	commitFiles := self.c.Contexts().CommitFiles
	if refRange := commitFiles.GetRefRange(); refRange != nil {
		return context.JumpHistoryEntry{
			SelectedHash: refRange.To.RefName(), RangeStartHash: refRange.From.RefName(), Line: line,
		}
	}
	ref := commitFiles.GetRef()
	hash := ref.RefName()
	commit, isCommit := ref.(*models.Commit)
	isTODO := isCommit && commit.IsTODO()
	return context.JumpHistoryEntry{
		SelectedHash: hash, RangeStartHash: hash, SelectedIsTODO: isTODO, RangeStartIsTODO: isTODO, Line: line,
	}
}

// lineOriginList returns the list of commits that shows the commits which last
// changed the lines of the diff, or nil if there is none. A line of the diff that is
// deleted or left alone was last changed by an older commit, which is in the same list
// as the commits of the diff. A stash entry or a reflog entry is in no list that has
// the commits before it.
//
// For the commit files panel, it is the list whose commit the panel shows the files of.
func (self *CommitDiffActions) lineOriginList() types.Context {
	panel := self.panel
	if panel.GetKey() == context.COMMIT_FILES_CONTEXT_KEY {
		panel = self.c.Contexts().CommitFiles.GetParentContext()
		if panel == nil {
			return nil
		}
	}

	switch panel.GetKey() {
	case context.LOCAL_COMMITS_CONTEXT_KEY, context.SUB_COMMITS_CONTEXT_KEY:
		return panel
	default:
		return nil
	}
}
