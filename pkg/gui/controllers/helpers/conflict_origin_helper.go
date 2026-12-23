package helpers

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeconflicts"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// ConflictOriginHelper shows where the lines of a hunk of a conflict came
// from: the commit that last changed them, and the lines in the diff of that
// commit.
type ConflictOriginHelper struct {
	c *HelperCommon

	lineOriginHelper *LineOriginHelper
	commitJumpHelper *CommitJumpHelper
	subCommitsHelper *SubCommitsHelper
}

func NewConflictOriginHelper(
	c *HelperCommon,
	lineOriginHelper *LineOriginHelper,
	commitJumpHelper *CommitJumpHelper,
	subCommitsHelper *SubCommitsHelper,
) *ConflictOriginHelper {
	return &ConflictOriginHelper{
		c:                c,
		lineOriginHelper: lineOriginHelper,
		commitJumpHelper: commitJumpHelper,
		subCommitsHelper: subCommitsHelper,
	}
}

// conflictSide is one side of the conflicts of a file: where the lines of its
// hunks came from
type conflictSide struct {
	// The stage of the index that has the version of the file on this side
	stage int
	// The list of commits that has the commits that changed the lines; nil
	// for their side of a merge, which is in a list of its own
	list types.Context
	// For their side of a merge or a squash merge, the commit that it merges
	// into HEAD, whose commits the sub-commits panel shows; "" otherwise
	mergedHash string
	// For their side of a rebase, cherry-pick or revert, the entry of the
	// commit that it stopped at; nil otherwise
	entry *conflictEntry

	// For the other sides, what a hunk without lines needs to find the
	// commits that deleted its lines: the commit whose history has the lines
	// of the side, and the base of the conflicts, which is the commit that
	// has the version of the file in stage 1 of the index, or, if base is "",
	// the merge base of HEAD and mergeBaseWith
	tip           string
	base          string
	mergeBaseWith string
}

// conflictEntry is the entry in the commits panel of the commit that a rebase,
// cherry-pick or revert stopped at with conflicts. Its diff is the change that
// they apply. The version of a file on their side of the conflicts is the one
// on the new side of that diff: the commit for a pick, and its parent for a
// revert.
type conflictEntry struct {
	hash    string
	subject string
	// The two ends of the diff of the entry, from the old side to the new one
	from string
	to   string
}

// hunkLineOrigin is the origin of a line of a hunk: the commit that last
// changed the line, and the line in the version of the file in that commit.
// For a hunk without lines, it is the commit that deleted a line that the other
// side changes, and the line in the version of the file before that commit.
type hunkLineOrigin struct {
	git_commands.LineOrigin
	// Whether the commit is the conflict entry, a todo; the commit itself may
	// be in the list too, further down
	isTODO bool
	// Whether the commit deleted the line
	isDeletion bool
}

// sideOfHunk returns the side of the conflicts that a hunk of the given kind
// is on, or the reason why lazygit can't show where the lines of the hunk came
// from. isEmpty says whether the hunk has no lines. It must be called on the UI
// thread.
func (self *ConflictOriginHelper) sideOfHunk(
	selection mergeconflicts.Selection, isEmpty bool,
) (*conflictSide, *types.DisabledReason) {
	if selection == mergeconflicts.MIDDLE {
		return nil, &types.DisabledReason{Text: self.c.Tr.NotAvailableForConflictBase}
	}

	// A merge todo of a rebase merges too, so this goes first
	mergedHash := self.c.Git().Status.MergeHead()
	if mergedHash == "" {
		mergedHash = self.c.Git().Status.SquashMergeHead()
	}
	var entry *conflictEntry
	if mergedHash == "" {
		entry = self.conflictEntry()
	}

	if selection == mergeconflicts.TOP {
		// Our side is HEAD, with the commits panel showing its history
		side := &conflictSide{stage: 2, list: self.c.Contexts().LocalCommits, tip: "HEAD", mergeBaseWith: mergedHash}
		if entry != nil {
			// The change of the entry goes from the base to their side
			side.base = entry.from
		}
		if isEmpty && mergedHash == "" && entry == nil {
			return nil, &types.DisabledReason{Text: self.c.Tr.UnknownOriginOfConflictSide}
		}
		return side, nil
	}

	if mergedHash != "" {
		return &conflictSide{stage: 3, mergedHash: mergedHash, tip: mergedHash, mergeBaseWith: mergedHash}, nil
	}
	if entry != nil {
		return &conflictSide{stage: 3, list: self.c.Contexts().LocalCommits, entry: entry}, nil
	}
	return nil, &types.DisabledReason{Text: self.c.Tr.UnknownOriginOfConflictSide}
}

// conflictEntry returns the entry in the commits panel of the commit that a
// rebase, cherry-pick or revert stopped at with conflicts, or nil if there is
// none. It must be called on the UI thread.
func (self *ConflictOriginHelper) conflictEntry() *conflictEntry {
	for _, commit := range self.c.Model().Commits {
		if !commit.IsTODO() {
			break
		}
		if commit.Status != models.StatusConflicted {
			continue
		}
		// A patch that git am applies has no commit
		if commit.PatchFile() != "" || commit.Action == todo.Merge {
			return nil
		}
		from, to, reverse := context.FromToAndReverseForDiff(commit, nil)
		if reverse {
			from, to = to, from
		}
		return &conflictEntry{hash: commit.Hash(), subject: commit.Name, from: from, to: to}
	}
	return nil
}

// ShowOriginOfHunkDisabledReason returns why ShowOriginOfHunk can't show where
// the lines of a hunk of the given kind came from, or nil if it can. isEmpty
// says whether the hunk has no lines. It must be called on the UI thread.
func (self *ConflictOriginHelper) ShowOriginOfHunkDisabledReason(
	selection mergeconflicts.Selection, isEmpty bool,
) *types.DisabledReason {
	_, disabledReason := self.sideOfHunk(selection, isEmpty)
	return disabledReason
}

// ShowOriginOfHunk selects the commit that last changed the lines of a hunk of
// a conflict, and the lines in the diff of that commit. The hunk is the one at
// place in the file at path, which is relative to the repo, and lines are the
// numbers of its lines in the file. Of the commits that changed them, it goes
// to the one that comes first in the list of commits of the hunk's side. For
// their side of a merge, this is the sub-commits panel, which it opens for the
// commit that the merge merges.
//
// A hunk without lines is on the side that deleted the lines that the other
// side changes. For such a hunk, it selects the commit that deleted the lines
// instead, and the deleted lines in its diff. conflictLines are the lines of
// the conflict of the hunk, from its start marker to its end marker.
//
// It records the jump in the jump history of that list, so that going back
// selects the hunk in the merge conflicts view again.
//
// Finding the commit can take a while, during which the user may go elsewhere.
// The commit is only shown if they still look at the hunk when it is found. It
// must be called on the UI thread.
func (self *ConflictOriginHelper) ShowOriginOfHunk(
	path string, place mergeconflicts.Place, lines []int, conflictLines models.LineRange,
) error {
	side, disabledReason := self.sideOfHunk(place.Selection, len(lines) == 0)
	if disabledReason != nil {
		return errors.New(disabledReason.Text)
	}

	git := self.c.Git()
	generation := self.c.State().GetRepoGeneration()
	ignoreWhitespace := self.c.State().GetDiffOptionsManager().IgnoresWhitespace()

	return self.c.WithWaitingStatus(self.c.Tr.FindingOriginOfLineStatus, func(gocui.Task) error {
		var origins []hunkLineOrigin
		var err error
		if len(lines) == 0 {
			origins, err = findOriginsOfDeletedLines(git, side, path, conflictLines, ignoreWhitespace)
		} else {
			origins, err = findOriginsOfLinesOfSide(git, side, path, lines, ignoreWhitespace)
		}
		var mergedRefNames []string
		if err == nil && side.mergedHash != "" {
			mergedRefNames, err = git.Branch.RefsPointingAt(side.mergedHash)
		}

		_ = self.c.GocuiGui().OnUIThreadAndWait(func() {
			if err != nil || self.c.State().GetRepoGeneration() != generation || !self.showsHunk(path, place) {
				return
			}
			committed := originsOfCommitsOfHunk(origins)
			if len(committed) == 0 {
				self.c.ErrorToast(lo.Ternary(len(lines) == 0,
					self.c.Tr.DeletedLinesOfConflictNotFound, self.c.Tr.LineNotCommittedYet))
				return
			}

			list := side.list
			if list == nil {
				list = self.showCommitsOfMergedCommit(side.mergedHash, mergedRefNames)
			}
			from := self.commitJumpHelper.PlaceOfSelection(list,
				types.DiffLineInfo{Path: filepath.Join(git.RepoPaths.WorktreePath(), path)})
			from.Diff = context.JumpDiffOfMergeConflict
			from.Conflict = place
			places := lo.Map(committed, func(origin hunkLineOrigin, _ int) context.JumpHistoryEntry {
				to := self.lineOriginHelper.placesOfOrigins([]git_commands.LineOrigin{origin.LineOrigin})[0]
				to.SelectedIsTODO, to.RangeStartIsTODO = origin.isTODO, origin.isTODO
				if origin.isDeletion {
					to.Line = types.DiffLineInfo{Path: to.Line.Path, Type: types.DiffLineDeleted, OldLine: origin.Line}
				}
				return to
			})
			self.c.Contexts().MergeConflicts.SetLastJumpList(list)
			self.lineOriginHelper.showPlacesInCommitList(list, places,
				lo.Map(committed, func(origin hunkLineOrigin, _ int) git_commands.LineOrigin { return origin.LineOrigin }),
				from)
		})
		return err
	})
}

// JumpHistoryList returns the list of commits whose jump history the merge
// conflicts view goes back and forward through: the list that the last jump
// from there went to. This is the sub-commits panel after a jump from their
// side of a merge, and the commits panel otherwise. It must be called on the UI
// thread.
func (self *ConflictOriginHelper) JumpHistoryList() types.Context {
	if list := self.c.Contexts().MergeConflicts.LastJumpList(); list != nil {
		return list
	}
	return self.c.Contexts().LocalCommits
}

// showCommitsOfMergedCommit opens the sub-commits panel for the commit with
// the given hash, which a merge merges into HEAD, and returns the panel. The
// panel shows the commits of the first of refNames, the names of the refs that
// point at the commit, or of the commit itself if there are none. It is in the
// window of the branches panel, which it goes back to; that panel selects the
// branch if it is a local branch. If the panel shows the commits of the commit
// already, it leaves it as it is, with its jump history. It must be called on
// the UI thread.
func (self *ConflictOriginHelper) showCommitsOfMergedCommit(hash string, refNames []string) types.Context {
	subCommits := self.c.Contexts().SubCommits
	if subCommits.GetMergedHash() == hash {
		return subCommits
	}

	ref := self.refOfCommit(hash, refNames)
	branches := self.c.Contexts().Branches
	if branch, ok := ref.(*models.Branch); ok {
		if idx := lo.IndexOf(self.c.Model().Branches, branch); idx >= 0 {
			branches.SetSelection(idx)
		}
	}
	if err := self.subCommitsHelper.ViewSubCommits(ViewSubCommitsOpts{
		Ref:             ref,
		TitleRef:        ref.ShortRefName(),
		Context:         branches,
		ShowBranchHeads: branches.ShowBranchHeadsInSubCommits(),
		MergedHash:      hash,
	}); err != nil {
		self.c.ErrorToast(err.Error())
	}
	return subCommits
}

// refOfCommit returns the ref whose commits show those of the commit with the
// given hash: the first of refNames, the full names of the refs that point at
// the commit, or the commit itself if there are none. It must be called on the
// UI thread.
func (self *ConflictOriginHelper) refOfCommit(hash string, refNames []string) models.Ref {
	for _, refName := range refNames {
		if name, ok := strings.CutPrefix(refName, "refs/heads/"); ok {
			if branch, found := lo.Find(self.c.Model().Branches, func(branch *models.Branch) bool {
				return branch.Name == name
			}); found {
				return branch
			}
			return &models.Branch{Name: name}
		}
		if name, ok := strings.CutPrefix(refName, "refs/remotes/"); ok {
			remoteName, branchName, _ := strings.Cut(name, "/")
			// The HEAD of a remote points at one of its branches, which is
			// in the list too
			if branchName == "HEAD" {
				continue
			}
			return &models.RemoteBranch{RemoteName: remoteName, Name: branchName}
		}
		if name, ok := strings.CutPrefix(refName, "refs/tags/"); ok {
			return &models.Tag{Name: name}
		}
	}
	return models.NewCommit(self.c.Model().HashPool, models.NewCommitOpts{Hash: hash})
}

// originsOfCommitsOfHunk is originsOfCommits for the origins of the lines of a
// hunk, which tells the conflict entry apart from the commit that it is for
func originsOfCommitsOfHunk(origins []hunkLineOrigin) []hunkLineOrigin {
	return lo.UniqBy(
		lo.Filter(origins, func(origin hunkLineOrigin, _ int) bool { return origin.IsCommitted() }),
		func(origin hunkLineOrigin) string { return fmt.Sprintf("%s %t", origin.Hash, origin.isTODO) })
}

// showsHunk returns whether the merge conflicts view has the focus, with the
// hunk at place of the file at path selected. It must be called on the UI
// thread.
func (self *ConflictOriginHelper) showsHunk(path string, place mergeconflicts.Place) bool {
	mergeConflicts := self.c.Contexts().MergeConflicts
	if !self.c.Context().IsCurrent(mergeConflicts) {
		return false
	}

	mergeConflicts.GetMutex().Lock()
	defer mergeConflicts.GetMutex().Unlock()

	state := mergeConflicts.GetState()
	return state.GetPath() == path && state.SelectedPlace() == place
}

// findOriginsOfLinesOfSide finds the commits that last changed the given lines
// of the file at path, which has conflicts. The lines are on the given side of
// the conflicts. It returns their origins in the order of lines.
func findOriginsOfLinesOfSide(
	git *commands.GitCommand, side *conflictSide, path string, lines []int, ignoreWhitespace bool,
) ([]hunkLineOrigin, error) {
	changes, err := git.Diff.ChangedLinesOfConflictSide(side.stage, path)
	if err != nil {
		return nil, err
	}
	// The lines of the side are in the version of the file on that side
	stageLines := lo.FlatMap(lines, func(line int, _ int) []int { return changes.OldLinesOfLine(line) })

	if side.entry != nil {
		pathInEntry, err := git.Diff.PathOfConflictSide(side.stage, path, side.entry.to)
		if err != nil {
			return nil, err
		}
		return findOriginsOfLinesOfEntry(git, side.entry, pathInEntry, stageLines, ignoreWhitespace)
	}

	var origins []git_commands.LineOrigin
	if side.mergedHash != "" {
		// The version on their side is that of the merged commit
		var mergedPath string
		mergedPath, err = git.Diff.PathOfConflictSide(side.stage, path, side.mergedHash)
		if err != nil {
			return nil, err
		}
		origins, err = git.Blame.OriginsOfLines(side.mergedHash, mergedPath, stageLines, ignoreWhitespace)
	} else {
		origins, err = git.Blame.OriginsOfLinesInStage(side.stage, path, stageLines, ignoreWhitespace)
	}
	if err != nil {
		return nil, err
	}
	return lo.Map(origins, func(origin git_commands.LineOrigin, _ int) hunkLineOrigin {
		return hunkLineOrigin{LineOrigin: origin}
	}), nil
}

// findOriginsOfDeletedLines finds the commits that deleted the lines that the
// other side of a conflict of the file at path changes, on the given side. On
// that side, the conflict has no lines. conflictLines are the lines of the
// conflict in the file. It returns the origins of the deleted lines.
//
// For their side of a rebase, cherry-pick or revert, the change of the
// conflict entry deleted them. Otherwise, they are the lines of the base of the
// conflicts that the version of the file on the side doesn't have; a reverse
// blame finds the commits that deleted them on the way from the base to the
// side.
func findOriginsOfDeletedLines(
	git *commands.GitCommand, side *conflictSide, path string, conflictLines models.LineRange, ignoreWhitespace bool,
) ([]hunkLineOrigin, error) {
	changes, err := git.Diff.ChangedLinesOfConflictSide(side.stage, path)
	if err != nil {
		return nil, err
	}
	// The version of the file on the side has none of the lines of the
	// conflict; it had the deleted lines after this line
	_, lineBefore, ok := changes.OldLineRange(conflictLines.Start, conflictLines.End)
	if ok {
		return nil, nil
	}

	if side.entry == nil {
		baseChanges, err := git.Diff.ChangedLinesBetweenStages(path, 1, side.stage)
		if err != nil {
			return nil, err
		}
		return findOriginsOfLinesDeletedOnSide(git, side, path, baseChanges.LinesDeletedAfter(lineBefore), ignoreWhitespace)
	}

	pathInEntry, err := git.Diff.PathOfConflictSide(side.stage, path, side.entry.to)
	if err != nil {
		return nil, err
	}
	diff := git_commands.DiffBetweenRevisions(side.entry.from, side.entry.to)
	oldPath, err := git.Diff.OldPathOf(diff, pathInEntry)
	if err != nil {
		return nil, err
	}
	entryChanges, err := git.Diff.ChangedLines(diff, oldPath, pathInEntry, ignoreWhitespace)
	if err != nil {
		return nil, err
	}
	return lo.Map(entryChanges.LinesDeletedAfter(lineBefore), func(line int, _ int) hunkLineOrigin {
		return hunkLineOrigin{
			LineOrigin: git_commands.LineOrigin{Hash: side.entry.hash, Path: pathInEntry, Line: line, Subject: side.entry.subject},
			isTODO:     true,
			isDeletion: true,
		}
	}), nil
}

// findOriginsOfLinesDeletedOnSide finds the commits that deleted the given
// lines of the base of the conflicts of the file at path on the way to the
// given side, which doesn't have them. It returns their origins in the order
// of lines, leaving out the lines that it finds no such commit for.
func findOriginsOfLinesDeletedOnSide(
	git *commands.GitCommand, side *conflictSide, path string, baseLines []int, ignoreWhitespace bool,
) ([]hunkLineOrigin, error) {
	if len(baseLines) == 0 {
		return nil, nil
	}

	base := side.base
	if base == "" {
		bases, err := git.Branch.MergeBases("HEAD", side.mergeBaseWith)
		if err != nil {
			return nil, err
		}
		// With several merge bases, the base of the conflicts is a merge of
		// them, which no commit has
		if len(bases) != 1 {
			return nil, nil
		}
		base = bases[0]
	}
	basePath, err := git.Diff.PathOfConflictSide(1, path, base)
	if err != nil {
		return nil, err
	}

	// The reverse blame has to start at an ancestor of the side. In a rebase
	// or cherry-pick, the base is the parent of the commit being picked, which
	// usually isn't. The lines that our side deleted were in the merge base of
	// the two too, unless the commits being rebased added them.
	start, startPath, startLines := base, basePath, baseLines
	if !git.Branch.IsAncestor(base, side.tip) {
		bases, err := git.Branch.MergeBases(base, side.tip)
		if err != nil {
			return nil, err
		}
		if len(bases) != 1 {
			return nil, nil
		}
		start = bases[0]
		diff := git_commands.DiffBetweenRevisions(start, base)
		startPath, err = git.Diff.OldPathOf(diff, basePath)
		if err != nil {
			return nil, err
		}
		changes, err := git.Diff.ChangedLines(diff, startPath, basePath, false)
		if err != nil {
			return nil, err
		}
		startLines = lo.FilterMap(baseLines, func(line int, _ int) (int, bool) {
			if changes.ChangesLine(line) {
				return 0, false
			}
			return changes.OldLineNumber(line)
		})
		if len(startLines) == 0 {
			return nil, nil
		}
	}

	deletions, err := git.Blame.DeletionsOfLines(start, side.tip, startPath, startLines, ignoreWhitespace)
	if err != nil {
		return nil, err
	}
	subjects := map[string]string{}
	origins := []hunkLineOrigin{}
	for _, deletion := range deletions {
		if deletion.Hash == "" {
			continue
		}
		subject, found := subjects[deletion.Hash]
		if !found {
			subject, err = git.Commit.GetCommitSubject(deletion.Hash)
			if err != nil {
				return nil, err
			}
			subjects[deletion.Hash] = subject
		}
		origins = append(origins, hunkLineOrigin{
			LineOrigin: git_commands.LineOrigin{Hash: deletion.Hash, Path: deletion.Path, Line: deletion.OldLine, Subject: subject},
			isDeletion: true,
		})
	}
	return origins, nil
}

// findOriginsOfLinesOfEntry finds the commits that last changed the given lines
// of the version of the file at path on the new side of the diff of entry. The
// change that the diff makes is the one that the entry applies, as if it were a
// commit on top of the old side of the diff. So a line that the diff adds came
// from the entry, and the other lines came from the commits that last changed
// them on the old side. It returns the origins in the order of lines.
func findOriginsOfLinesOfEntry(
	git *commands.GitCommand, entry *conflictEntry, path string, lines []int, ignoreWhitespace bool,
) ([]hunkLineOrigin, error) {
	diff := git_commands.DiffBetweenRevisions(entry.from, entry.to)
	oldPath, err := git.Diff.OldPathOf(diff, path)
	if err != nil {
		return nil, err
	}
	changes, err := git.Diff.ChangedLines(diff, oldPath, path, ignoreWhitespace)
	if err != nil {
		return nil, err
	}

	origins := make([]hunkLineOrigin, len(lines))
	oldLines := []int{}
	indicesOfOldLines := []int{}
	for i, line := range lines {
		if changes.ChangesLine(line) {
			origins[i] = hunkLineOrigin{
				LineOrigin: git_commands.LineOrigin{Hash: entry.hash, Path: path, Line: line, Subject: entry.subject},
				isTODO:     true,
			}
			continue
		}
		oldLine, _ := changes.OldLineNumber(line)
		oldLines = append(oldLines, oldLine)
		indicesOfOldLines = append(indicesOfOldLines, i)
	}
	if len(oldLines) == 0 {
		return origins, nil
	}

	blamed, err := git.Blame.OriginsOfLines(entry.from, oldPath, oldLines, ignoreWhitespace)
	if err != nil {
		return nil, err
	}
	for i, origin := range blamed {
		origins[indicesOfOldLines[i]] = hunkLineOrigin{LineOrigin: origin}
	}
	return origins, nil
}
