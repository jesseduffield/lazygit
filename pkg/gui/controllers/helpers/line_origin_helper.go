package helpers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// LineOriginHelper shows where a line of a diff came from: the commit that last
// changed it, and the line in that commit's diff.
type LineOriginHelper struct {
	c *HelperCommon

	commitJumpHelper *CommitJumpHelper
	subCommitsHelper *SubCommitsHelper
}

func NewLineOriginHelper(
	c *HelperCommon,
	commitJumpHelper *CommitJumpHelper,
	subCommitsHelper *SubCommitsHelper,
) *LineOriginHelper {
	return &LineOriginHelper{
		c:                c,
		commitJumpHelper: commitJumpHelper,
		subCommitsHelper: subCommitsHelper,
	}
}

// LineOrigins are the origins of lines of a diff
type LineOrigins struct {
	// An origin for each of the commits that last changed the lines: the
	// origin of the first of the lines that the commit changed last
	Commits []git_commands.LineOrigin
	// If HEAD doesn't have all of the commits, but the commit that a merge or a
	// squash merge in progress merges into it does, that commit; nil otherwise
	merged *mergedCommit
}

// mergedCommit is the commit that a merge or a squash merge in progress merges
// into HEAD
type mergedCommit struct {
	hash string
	// The full names of the refs that point at the commit
	refNames []string
}

// FindOriginsOfLines finds the commits that last changed the given lines of
// diff, by blaming the lines on the old side of the diff. The lines are deleted
// lines, context lines, or added lines that replace lines. They come file by
// file, as in a diff. It does this on a worker, with a waiting status, and
// calls show on the UI thread with the origins that it found. If no commit
// changed any of the lines, it calls reportError with a message that says so.
// It must be called on the UI thread.
func (self *LineOriginHelper) FindOriginsOfLines(
	diff git_commands.DiffSides,
	lines []types.DiffLineInfo,
	show func(LineOrigins),
	reportError func(message string),
) error {
	return self.findOriginsOfLinesFor(nil, diff, lines, show, reportError)
}

// findOriginsOfLinesFor is FindOriginsOfLines for a jump that waits in the
// diff pane of its list while git blame runs (see CommitJumpHelper.waitIn), or
// for none if waiting is nil. If the user gives the jump up meanwhile, it shows
// nothing. Unless the jump goes on to wait for its commit, its wait ends when
// git blame is done.
func (self *LineOriginHelper) findOriginsOfLinesFor(
	waiting *waitingJump,
	diff git_commands.DiffSides,
	lines []types.DiffLineInfo,
	show func(LineOrigins),
	reportError func(message string),
) error {
	git := self.c.Git()
	worktreePath := git.RepoPaths.WorktreePath()
	lines = lo.Filter(lines, func(line types.DiffLineInfo, _ int) bool {
		return repoRelativePath(worktreePath, line.Path) != ""
	})
	if len(lines) == 0 {
		return nil
	}
	generation := self.c.State().GetRepoGeneration()
	ignoreWhitespace := self.c.State().GetDiffOptionsManager().IgnoresWhitespace()

	return self.c.WithWaitingStatus(self.c.Tr.FindingOriginOfLineStatus, func(gocui.Task) error {
		var committed []git_commands.LineOrigin
		var merged *mergedCommit
		origins, err := findOriginsOfLines(git, diff, worktreePath, lines, ignoreWhitespace)
		if err == nil {
			committed = originsOfCommits(origins)
			// Only the unstaged changes can have lines of the merged commit: those of
			// files with merge conflicts
			if diff == git_commands.DiffOfUnstagedChanges() {
				merged, err = findMergedCommitOfOrigins(git, committed)
			}
		}

		// Waiting for this keeps the status up until a jump that has to wait
		// for its commit shows a status of its own
		_ = self.c.GocuiGui().OnUIThreadAndWait(func() {
			if self.c.State().GetRepoGeneration() != generation {
				return
			}
			if waiting != nil {
				if !self.commitJumpHelper.isWaiting(waiting) {
					// The user gave the jump up
					return
				}
				defer func() {
					if self.commitJumpHelper.endWaiting(waiting) {
						waiting.list.HandleRenderToMain()
					}
				}()
			}
			if err != nil {
				return
			}
			if len(committed) == 0 {
				reportError(self.c.Tr.LineNotCommittedYet)
				return
			}
			show(LineOrigins{Commits: committed, merged: merged})
		})
		return err
	})
}

// findOriginsOfLines blames the given lines on the old side of diff, and
// returns their origins in the order of lines. A deletion knows its number
// there. A context line may have another number there. An added line stands for
// one or all of the lines that its change replaces (see
// patch.Patch.OldLinesOfLine), and so does a context line that the diff changes
// after all. A line that the diff adds without replacing any has no origin. A
// file may have had another path there. The lines come file by file, as in a
// diff, and are lines of files in the repo at worktreePath.
//
// The unstaged changes of a file with merge conflicts have no old side, because
// the index has several versions of the file. Its lines are blamed as lines of
// the side of the conflicts that they came from instead, and deleted lines have
// no origin.
func findOriginsOfLines(
	git *commands.GitCommand,
	diff git_commands.DiffSides,
	worktreePath string,
	lines []types.DiffLineInfo,
	ignoreWhitespace bool,
) ([]git_commands.LineOrigin, error) {
	origins := []git_commands.LineOrigin{}
	for _, linesOfFile := range lo.PartitionBy(lines, func(line types.DiffLineInfo) string { return line.Path }) {
		path := repoRelativePath(worktreePath, linesOfFile[0].Path)
		originsInFile, err := findOriginsOfLinesInFile(git, diff, path, linesOfFile, ignoreWhitespace)
		if err != nil {
			return nil, err
		}
		origins = append(origins, originsInFile...)
	}
	return origins, nil
}

// findOriginsOfLinesInFile is findOriginsOfLines for lines of the file at
// path, which is relative to the repo
func findOriginsOfLinesInFile(
	git *commands.GitCommand,
	diff git_commands.DiffSides,
	path string,
	lines []types.DiffLineInfo,
	ignoreWhitespace bool,
) ([]git_commands.LineOrigin, error) {
	if diff == git_commands.DiffOfUnstagedChanges() {
		conflictStages, err := git.WorkingTree.ConflictStages(path)
		if err != nil {
			return nil, err
		}
		if len(conflictStages) > 0 {
			return findOriginsOfLinesWithConflicts(git, path, conflictStages, lines, ignoreWhitespace)
		}
	}

	oldPath, err := git.Diff.OldPathOf(diff, path)
	if err != nil {
		return nil, err
	}

	var changes *patch.Patch
	if lo.SomeBy(lines, func(line types.DiffLineInfo) bool { return line.Type != types.DiffLineDeleted }) {
		changes, err = git.Diff.ChangedLines(diff, oldPath, path, ignoreWhitespace)
		if err != nil {
			return nil, err
		}
	}

	oldLines := []int{}
	for _, line := range lines {
		if line.Type == types.DiffLineDeleted {
			oldLines = append(oldLines, line.OldLine)
		} else {
			oldLines = append(oldLines, changes.OldLinesOfLine(line.NewLine)...)
		}
	}
	if len(oldLines) == 0 {
		return nil, nil
	}

	return git.Blame.OriginsOfLines(diff.OldRevision(), oldPath, oldLines, ignoreWhitespace)
}

// findOriginsOfLinesWithConflicts is findOriginsOfLinesInFile for the unstaged
// changes of a file with merge conflicts. conflictStages are the stages in which
// the index has versions of the file.
//
// A line that both sides of the conflicts have is blamed on our side. The lines
// that only their side has are blamed if a merge or a squash merge caused the
// conflicts. In a rebase, a cherry-pick or a revert, they have no origin, and
// neither do the conflict markers, the lines of the base, and the lines that
// were edited since.
func findOriginsOfLinesWithConflicts(
	git *commands.GitCommand, path string, conflictStages []int, lines []types.DiffLineInfo, ignoreWhitespace bool,
) ([]git_commands.LineOrigin, error) {
	newLines := lo.FilterMap(lines, func(line types.DiffLineInfo, _ int) (int, bool) {
		return line.NewLine, line.Type != types.DiffLineDeleted
	})
	if len(newLines) == 0 {
		return nil, nil
	}

	// The origins of lines that aren't found on any side stay empty; these
	// count as not committed
	origins := make([]git_commands.LineOrigin, len(newLines))
	blameInStage := func(stage int, mergedHash string) error {
		changes, err := git.Diff.ChangedLinesOfConflictSide(stage, path, ignoreWhitespace)
		if err != nil {
			return err
		}
		stageLines := []int{}
		indicesOfStageLines := []int{}
		for i, line := range newLines {
			if origins[i].IsCommitted() || changes.ChangesLine(line) {
				continue
			}
			stageLine, _ := changes.OldLineNumber(line)
			stageLines = append(stageLines, stageLine)
			indicesOfStageLines = append(indicesOfStageLines, i)
		}
		if len(stageLines) == 0 {
			return nil
		}
		stageOrigins, err := findOriginsOfLinesInConflictStage(git, stage, mergedHash, path, stageLines, ignoreWhitespace)
		if err != nil {
			return err
		}
		for i, origin := range stageOrigins {
			origins[indicesOfStageLines[i]] = origin
		}
		return nil
	}

	if lo.Contains(conflictStages, 2) {
		if err := blameInStage(2, ""); err != nil {
			return nil, err
		}
	}
	if mergedHash := git.Status.MergeOrSquashMergeHead(); mergedHash != "" && lo.Contains(conflictStages, 3) {
		if err := blameInStage(3, mergedHash); err != nil {
			return nil, err
		}
	}
	return origins, nil
}

// originsOfCommits returns the first of origins of each commit, in the order of
// origins. It leaves out the origins of lines that no commit has.
func originsOfCommits(origins []git_commands.LineOrigin) []git_commands.LineOrigin {
	return lo.UniqBy(
		lo.Filter(origins, func(origin git_commands.LineOrigin, _ int) bool { return origin.IsCommitted() }),
		func(origin git_commands.LineOrigin) string { return origin.Hash })
}

// findMergedCommitOfOrigins returns the commit that a merge or a squash merge in
// progress merges into HEAD, if the commits of origins are all in its history,
// but not all in the history of HEAD. Otherwise, it returns nil.
func findMergedCommitOfOrigins(git *commands.GitCommand, origins []git_commands.LineOrigin) (*mergedCommit, error) {
	hash := git.Status.MergeOrSquashMergeHead()
	if hash == "" {
		return nil, nil
	}

	hasAllCommits := func(rev string) bool {
		return lo.EveryBy(origins, func(origin git_commands.LineOrigin) bool {
			return git.Branch.IsAncestor(origin.Hash, rev)
		})
	}
	if hasAllCommits("HEAD") || !hasAllCommits(hash) {
		return nil, nil
	}

	refNames, err := git.Branch.RefsPointingAt(hash)
	if err != nil {
		return nil, err
	}
	return &mergedCommit{hash: hash, refNames: refNames}, nil
}

// CommitListOfWorkingTreeLines returns the list of commits to show origins in,
// which are origins of lines of the working tree. This is the commits panel,
// unless only the branch that a merge or a squash merge in progress merges has
// their commits. For these, it opens the sub-commits panel of the branch, like a
// jump from their side of a conflict does. It must be called on the UI thread.
func (self *LineOriginHelper) CommitListOfWorkingTreeLines(origins LineOrigins) types.Context {
	if origins.merged == nil {
		return self.c.Contexts().LocalCommits
	}
	return self.subCommitsHelper.showCommitsOfMergedCommit(origins.merged.hash, origins.merged.refNames)
}

// ShowOriginInCommitList selects the commit of one of origins in list, which
// is the commits panel or the sub-commits panel, and the line of the origin in
// the commit's diff (see CommitJumpHelper.JumpTo). It goes to the origin whose
// commit comes first in list. It records the jump in the jump history of list,
// as a jump from the place from. It must be called on the UI thread.
func (self *LineOriginHelper) ShowOriginInCommitList(
	list types.Context, origins LineOrigins, from context.JumpHistoryEntry,
) {
	self.showPlacesInCommitList(list, self.placesOfOrigins(origins.Commits), origins.Commits, from)
}

// showPlacesInCommitList is ShowOriginInCommitList for origins whose places
// aren't the ones that placesOfOrigins returns: places[i] is the place of
// origins[i] in list.
func (self *LineOriginHelper) showPlacesInCommitList(
	list types.Context, places []context.JumpHistoryEntry, origins []git_commands.LineOrigin, from context.JumpHistoryEntry,
) {
	self.commitJumpHelper.JumpTo(list, places, self.waitingForOriginsMessage(origins),
		func() { self.c.ErrorToast(self.originsNotInListMessage(origins)) },
		func(to context.JumpHistoryEntry) { self.commitJumpHelper.RecordJump(list, from, to) })
}

// ShowOriginOfFileLine shows where the given line of the file at path came
// from, as the --blame option asks. The line is a line of the file in the
// working tree, but changes that aren't staged don't count: it is blamed as a
// line of the unstaged changes, on their side of the index. So a line that they
// change stands for the line of the index that it replaces, or for all lines
// that its change replaces if none of them is similar enough to it (see
// patch.Patch.OldLinesOfLine). In a file with merge conflicts, the line itself
// is blamed (see findOriginsOfLines).
//
// The jump is recorded as one from the files panel, together with the head
// commit of the list that it goes to (see CommitListOfWorkingTreeLines), which
// the commits panel selects when lazygit starts. Going back there selects it
// again.
//
// Since showing the origin is what lazygit was started for, the jump waits in
// the diff pane of the commits panel from the start (see
// CommitJumpHelper.waitIn): for git blame, and then for the commit if it hasn't
// loaded yet. For the same reason, errors go into popups rather than toasts. It
// must be called on the UI thread.
func (self *LineOriginHelper) ShowOriginOfFileLine(path string, line int) error {
	reportError := func(message string) { self.c.Alert(self.c.Tr.Error, message) }
	if repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), path) == "" {
		reportError(utils.ResolvePlaceholderString(self.c.Tr.FileNotInRepository, map[string]string{"path": path}))
		return nil
	}

	fileLine := types.DiffLineInfo{Path: path, Type: types.DiffLineContext, NewLine: line}
	// Until git blame finds the commit, there is nothing to say in the pane;
	// the status bar says what is going on
	waiting := self.commitJumpHelper.waitIn(self.c.Contexts().LocalCommits, "")
	return self.findOriginsOfLinesFor(waiting, git_commands.DiffOfUnstagedChanges(), []types.DiffLineInfo{fileLine}, func(origins LineOrigins) {
		list := self.CommitListOfWorkingTreeLines(origins)
		self.commitJumpHelper.JumpTo(list, self.placesOfOrigins(origins.Commits), self.waitingForOriginsMessage(origins.Commits),
			func() { reportError(self.originsNotInListMessage(origins.Commits)) },
			func(to context.JumpHistoryEntry) {
				// The jump waited for the commits, if it had to, so the head commit
				// is there now
				from := self.commitJumpHelper.PlaceOfHeadCommit(list, fileLine)
				from.Diff = context.JumpDiffOfUnstagedChanges
				self.commitJumpHelper.RecordJump(list, from, to)
			})
	}, reportError)
}

// placesOfOrigins returns the places in a jump history that origins are: their
// commits, and their lines in the diffs of the commits, which added them there.
// It must be called on the UI thread.
func (self *LineOriginHelper) placesOfOrigins(origins []git_commands.LineOrigin) []context.JumpHistoryEntry {
	worktreePath := self.c.Git().RepoPaths.WorktreePath()
	return lo.Map(origins, func(origin git_commands.LineOrigin, _ int) context.JumpHistoryEntry {
		return context.JumpHistoryEntry{
			SelectedHash:   origin.Hash,
			RangeStartHash: origin.Hash,
			Line: types.DiffLineInfo{
				Path:    filepath.Join(worktreePath, origin.Path),
				Type:    types.DiffLineAdded,
				NewLine: origin.Line,
			},
		}
	})
}

// waitingForOriginsMessage says that a jump to one of origins waits for their
// commits to load
func (self *LineOriginHelper) waitingForOriginsMessage(origins []git_commands.LineOrigin) string {
	if len(origins) > 1 {
		return self.c.Tr.WaitingForCommitsOfLinesToLoad
	}
	return utils.ResolvePlaceholderString(self.c.Tr.WaitingForCommitWithSubjectToLoad,
		map[string]string{"commit": utils.ShortHash(origins[0].Hash), "subject": origins[0].Subject})
}

// originsNotInListMessage says that none of the commits of origins is in the
// list of commits that a jump to one of them went to
func (self *LineOriginHelper) originsNotInListMessage(origins []git_commands.LineOrigin) string {
	if len(origins) > 1 {
		return self.c.Tr.LineOriginsNotInList
	}
	return utils.ResolvePlaceholderString(self.c.Tr.LineOriginNotInList,
		map[string]string{"commit": utils.ShortHash(origins[0].Hash)})
}
