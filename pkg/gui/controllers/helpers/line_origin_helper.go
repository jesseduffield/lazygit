package helpers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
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
	return self.findOriginOfLineFor(nil, diff, line, show, reportError)
}

// findOriginOfLineFor is FindOriginOfLine for a jump that waits in the diff
// pane of its list while git blame runs (see CommitJumpHelper.waitIn), or for
// none if waiting is nil. If the user gives the jump up meanwhile, it shows
// nothing. Unless the jump goes on to wait for its commit, its wait ends when
// git blame is done.
func (self *LineOriginHelper) findOriginOfLineFor(
	waiting *waitingJump,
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
			if !origin.IsCommitted() {
				reportError(self.c.Tr.LineNotCommittedYet)
				return
			}
			show(origin)
		})
		return err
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
		changes, err := git.Diff.ChangedLines(diff, oldPath, path, ignoreWhitespace)
		if err != nil {
			return git_commands.LineOrigin{}, err
		}
		var ok bool
		oldLine, ok = changes.OldLineNumber(line.NewLine)
		if !ok {
			// No commit has the line
			return git_commands.LineOrigin{}, nil
		}
	}

	origins, err := git.Blame.OriginsOfLines(diff.OldRevision(), oldPath, []int{oldLine}, ignoreWhitespace)
	if err != nil {
		return git_commands.LineOrigin{}, err
	}
	return origins[0], nil
}

// ShowOriginInCommitList selects the commit of origin in list, which is the
// commits panel or the sub-commits panel, and the line of origin in the commit's
// diff (see CommitJumpHelper.JumpTo). It records the jump in the jump history of
// list, as a jump from the place from. It must be called on the UI thread.
func (self *LineOriginHelper) ShowOriginInCommitList(
	list types.Context, origin git_commands.LineOrigin, from context.JumpHistoryEntry,
) {
	self.commitJumpHelper.JumpTo(list, []context.JumpHistoryEntry{self.placeOfOrigin(origin)}, self.waitingForOriginMessage(origin),
		func() { self.c.ErrorToast(self.originNotInListMessage(origin)) },
		func(to context.JumpHistoryEntry) { self.commitJumpHelper.JumpHistoryOf(list).Record(from, to) })
}

// ShowOriginOfFileLine shows where the given line of the file at path came
// from, as the --blame option asks. The line is a line of the file in the
// working tree, but changes that aren't staged don't count: it is blamed as a
// line of the unstaged changes, on their side of the index. So a line that they
// change stands for the line of the index that it replaces.
//
// The jump is recorded as one from the files panel, together with the head
// commit, which the commits panel selects when lazygit starts. Going back there
// selects it again.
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
	commits := self.c.Contexts().LocalCommits
	// Until git blame finds the commit, there is nothing to say in the pane;
	// the status bar says what is going on
	waiting := self.commitJumpHelper.waitIn(commits, "")
	return self.findOriginOfLineFor(waiting, git_commands.DiffOfUnstagedChanges(), fileLine, func(origin git_commands.LineOrigin) {
		self.commitJumpHelper.JumpTo(commits, []context.JumpHistoryEntry{self.placeOfOrigin(origin)}, self.waitingForOriginMessage(origin),
			func() { reportError(self.originNotInListMessage(origin)) },
			func(to context.JumpHistoryEntry) {
				// The jump waited for the commits, if it had to, so the head commit
				// is there now
				head := ""
				if idx := models.HeadCommitIdx(self.c.Model().Commits); idx >= 0 {
					head = self.c.Model().Commits[idx].Hash()
				}
				from := context.JumpHistoryEntry{
					SelectedHash:   head,
					RangeStartHash: head,
					Line:           fileLine,
					Diff:           context.JumpDiffOfUnstagedChanges,
				}
				self.commitJumpHelper.JumpHistoryOf(commits).Record(from, to)
			})
	}, reportError)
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

// waitingForOriginMessage says that a jump to origin waits for the commit of
// origin to load
func (self *LineOriginHelper) waitingForOriginMessage(origin git_commands.LineOrigin) string {
	return utils.ResolvePlaceholderString(self.c.Tr.WaitingForCommitWithSubjectToLoad,
		map[string]string{"commit": utils.ShortHash(origin.Hash), "subject": origin.Subject})
}

// originNotInListMessage says that the commit of origin is not in the list of
// commits that a jump to it went to
func (self *LineOriginHelper) originNotInListMessage(origin git_commands.LineOrigin) string {
	return utils.ResolvePlaceholderString(self.c.Tr.LineOriginNotInList,
		map[string]string{"commit": utils.ShortHash(origin.Hash)})
}
