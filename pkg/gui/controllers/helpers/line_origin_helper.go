package helpers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// LineOriginHelper shows where a line of a diff came from: the commit that last
// changed it, and the line in that commit's diff.
type LineOriginHelper struct {
	c *HelperCommon

	commitJumpHelper *CommitJumpHelper
}

func NewLineOriginHelper(c *HelperCommon, commitJumpHelper *CommitJumpHelper) *LineOriginHelper {
	return &LineOriginHelper{
		c:                c,
		commitJumpHelper: commitJumpHelper,
	}
}

// FindOriginOfLine finds the commit that last changed the given deleted or
// context line of diff, by blaming the line on the old side of the diff. It
// does this on a worker, with a waiting status, and calls show with what it
// found on the UI thread. If no commit changed the line, it calls reportError
// with a message that says so. It must be called on the UI thread.
func (self *LineOriginHelper) FindOriginOfLine(
	diff git_commands.DiffSides,
	line types.DiffLineInfo,
	show func(git_commands.LineOrigin),
	reportError func(message string),
) error {
	path := repoRelativePath(self.c.Git().RepoPaths.WorktreePath(), line.Path)
	if path == "" {
		return nil
	}
	git := self.c.Git()
	generation := self.c.State().GetRepoGeneration()
	ignoreWhitespace := self.c.UserConfig().Git.IgnoreWhitespaceInDiffView

	return self.c.WithWaitingStatus(self.c.Tr.FindingOriginOfLineStatus, func(gocui.Task) error {
		origin, err := findOriginOfLine(git, diff, path, line, ignoreWhitespace)
		if err != nil {
			return err
		}

		self.c.OnUIThread(func() error {
			if self.c.State().GetRepoGeneration() != generation {
				return nil
			}
			if !origin.IsCommitted() {
				reportError(self.c.Tr.LineNotCommittedYet)
				return nil
			}
			show(origin)
			return nil
		})
		return nil
	})
}

// findOriginOfLine blames the given line of the file at path on the old side of
// diff. The line is a deletion, which knows its number there, or a context line,
// which may have another number there. A context line that the diff changes
// after all stands for the line that it replaces; if the diff adds it, no commit
// has it, and the origin is an empty one. The file may have had another path
// there.
func findOriginOfLine(
	git *commands.GitCommand,
	diff git_commands.DiffSides,
	path string,
	line types.DiffLineInfo,
	ignoreWhitespace bool,
) (git_commands.LineOrigin, error) {
	oldPath, err := git.Diff.OldPathOf(diff, path)
	if err != nil {
		return git_commands.LineOrigin{}, err
	}

	oldLine := line.OldLine
	if line.Type == types.DiffLineContext {
		var ok bool
		oldLine, ok, err = git.Diff.OldLineOfLine(diff, oldPath, path, line.NewLine, ignoreWhitespace)
		if err != nil {
			return git_commands.LineOrigin{}, err
		}
		if !ok {
			// No commit has the line
			return git_commands.LineOrigin{}, nil
		}
	}

	return git.Blame.OriginOfLine(diff.OldRevision(), oldPath, oldLine, ignoreWhitespace)
}

// ShowOriginInCommitList selects the commit of origin in list, which is the
// commits panel or the sub-commits panel, and the line of origin in the commit's
// diff (see CommitJumpHelper.JumpTo). It records the jump in the jump history of
// list, as a jump from the place from. It must be called on the UI thread.
func (self *LineOriginHelper) ShowOriginInCommitList(
	list types.Context, origin git_commands.LineOrigin, from context.JumpHistoryEntry,
) {
	to := self.placeOfOrigin(origin)
	self.commitJumpHelper.JumpTo(list, to,
		func() { self.c.ErrorToast(self.originNotInListMessage(origin)) },
		func() { self.commitJumpHelper.JumpHistoryOf(list).Record(from, to) })
}

// placeOfOrigin returns the place in a jump history that origin is: its commit,
// and its line in the commit's diff, which added it there. It must be called on
// the UI thread.
func (self *LineOriginHelper) placeOfOrigin(origin git_commands.LineOrigin) context.JumpHistoryEntry {
	return context.JumpHistoryEntry{
		SelectedHash:   origin.Hash,
		RangeStartHash: origin.Hash,
		Line: types.DiffLineInfo{
			Path:    filepath.Join(self.c.Git().RepoPaths.WorktreePath(), origin.Path),
			Type:    types.DiffLineAdded,
			NewLine: origin.Line,
		},
	}
}

// originNotInListMessage says that the commit of origin is not in the list of
// commits that a jump to it went to
func (self *LineOriginHelper) originNotInListMessage(origin git_commands.LineOrigin) string {
	return utils.ResolvePlaceholderString(self.c.Tr.LineOriginNotInList,
		map[string]string{"commit": utils.ShortHash(origin.Hash)})
}
