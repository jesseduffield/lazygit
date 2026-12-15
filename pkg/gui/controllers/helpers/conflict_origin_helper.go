package helpers

import (
	"errors"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeconflicts"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// ConflictOriginHelper shows where the lines of a hunk of a conflict came
// from: the commit that last changed them, and the lines in the diff of that
// commit.
type ConflictOriginHelper struct {
	c *HelperCommon

	lineOriginHelper *LineOriginHelper
	commitJumpHelper *CommitJumpHelper
}

func NewConflictOriginHelper(
	c *HelperCommon, lineOriginHelper *LineOriginHelper, commitJumpHelper *CommitJumpHelper,
) *ConflictOriginHelper {
	return &ConflictOriginHelper{
		c:                c,
		lineOriginHelper: lineOriginHelper,
		commitJumpHelper: commitJumpHelper,
	}
}

// conflictSide is one side of the conflicts of a file: where the lines of its
// hunks came from
type conflictSide struct {
	// The stage of the index that has the version of the file on this side
	stage int
	// The list of commits that has the commits that changed the lines
	list types.Context
}

// sideOfHunk returns the side of the conflicts that a hunk of the given kind
// is on, or the reason why lazygit can't show where the lines of the hunk came
// from. It must be called on the UI thread.
func (self *ConflictOriginHelper) sideOfHunk(selection mergeconflicts.Selection) (*conflictSide, *types.DisabledReason) {
	switch selection {
	case mergeconflicts.TOP:
		// Our side is HEAD, with the commits panel showing its history
		return &conflictSide{stage: 2, list: self.c.Contexts().LocalCommits}, nil
	case mergeconflicts.MIDDLE:
		return nil, &types.DisabledReason{Text: self.c.Tr.NotAvailableForConflictBase}
	default:
		return nil, &types.DisabledReason{Text: self.c.Tr.UnknownOriginOfConflictSide}
	}
}

// ShowOriginOfHunkDisabledReason returns why ShowOriginOfHunk can't show where
// the lines of a hunk of the given kind came from, or nil if it can. It must be
// called on the UI thread.
func (self *ConflictOriginHelper) ShowOriginOfHunkDisabledReason(selection mergeconflicts.Selection) *types.DisabledReason {
	_, disabledReason := self.sideOfHunk(selection)
	return disabledReason
}

// ShowOriginOfHunk selects the commit that last changed the lines of a hunk of
// a conflict, and the lines in the diff of that commit. The hunk is the one at
// place in the file at path, which is relative to the repo, and lines are the
// numbers of its lines in the file. Of the commits that changed them, it goes
// to the one that comes first in the list of commits of the hunk's side.
//
// It records the jump in the jump history of that list, so that going back
// selects the hunk in the merge conflicts view again.
//
// Finding the commit can take a while, during which the user may go elsewhere.
// The commit is only shown if they still look at the hunk when it is found. It
// must be called on the UI thread.
func (self *ConflictOriginHelper) ShowOriginOfHunk(path string, place mergeconflicts.Place, lines []int) error {
	side, disabledReason := self.sideOfHunk(place.Selection)
	if disabledReason != nil {
		return errors.New(disabledReason.Text)
	}
	if len(lines) == 0 {
		return nil
	}

	git := self.c.Git()
	generation := self.c.State().GetRepoGeneration()
	ignoreWhitespace := self.c.UserConfig().Git.IgnoreWhitespaceInDiffView

	return self.c.WithWaitingStatus(self.c.Tr.FindingOriginOfLineStatus, func(gocui.Task) error {
		origins, err := findOriginsOfLinesOfSide(git, side, path, lines, ignoreWhitespace)

		_ = self.c.GocuiGui().OnUIThreadAndWait(func() {
			if err != nil || self.c.State().GetRepoGeneration() != generation || !self.showsHunk(path, place) {
				return
			}
			committed := originsOfCommits(origins)
			if len(committed) == 0 {
				self.c.ErrorToast(self.c.Tr.LineNotCommittedYet)
				return
			}

			from := self.commitJumpHelper.PlaceOfSelection(side.list,
				types.DiffLineInfo{Path: filepath.Join(git.RepoPaths.WorktreePath(), path)})
			from.Diff = context.JumpDiffOfMergeConflict
			from.Conflict = place
			self.lineOriginHelper.ShowOriginInCommitList(side.list, committed, from)
		})
		return err
	})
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
) ([]git_commands.LineOrigin, error) {
	changes, err := git.Diff.ChangedLinesOfConflictSide(side.stage, path)
	if err != nil {
		return nil, err
	}
	// The lines of the side are in the version of the file on that side
	stageLines := lo.FlatMap(lines, func(line int, _ int) []int { return changes.OldLinesOfLine(line) })
	return git.Blame.OriginsOfLinesInStage(side.stage, path, stageLines, ignoreWhitespace)
}
