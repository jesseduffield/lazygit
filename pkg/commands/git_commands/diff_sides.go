package git_commands

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
)

// DiffSides names the two versions of the repo's files that a diff compares
type DiffSides struct {
	kind diffSidesKind
	from string
	to   string
}

type diffSidesKind int

const (
	diffBetweenRevisions diffSidesKind = iota
	diffOfStagedChanges
	diffOfUnstagedChanges
	diffOfUncommittedChanges
)

// DiffBetweenRevisions is the diff from one revision to another
func DiffBetweenRevisions(from string, to string) DiffSides {
	return DiffSides{kind: diffBetweenRevisions, from: from, to: to}
}

// DiffOfStagedChanges is the diff from HEAD to the index
func DiffOfStagedChanges() DiffSides {
	return DiffSides{kind: diffOfStagedChanges}
}

// DiffOfUnstagedChanges is the diff from the index to the working tree
func DiffOfUnstagedChanges() DiffSides {
	return DiffSides{kind: diffOfUnstagedChanges}
}

// DiffOfUncommittedChanges is the diff from HEAD to the working tree
func DiffOfUncommittedChanges() DiffSides {
	return DiffSides{kind: diffOfUncommittedChanges}
}

// OldRevision returns the revision that the old side of the diff is, or "" if
// it is the index
func (self DiffSides) OldRevision() string {
	switch self.kind {
	case diffBetweenRevisions:
		return self.from
	case diffOfStagedChanges, diffOfUncommittedChanges:
		return "HEAD"
	default:
		return ""
	}
}

// args returns the arguments that make git diff compare the two sides
func (self DiffSides) args() []string {
	switch self.kind {
	case diffBetweenRevisions:
		return []string{self.from, self.to}
	case diffOfStagedChanges:
		return []string{"--cached"}
	case diffOfUncommittedChanges:
		return []string{"HEAD"}
	default:
		return nil
	}
}

// OldPathOf returns the path on the old side of diff of the file that has the
// given path on its new side: the path that the file was renamed from, or the
// same path if it wasn't renamed. It detects renames the way the diffs that we
// show do.
func (self *DiffCommands) OldPathOf(diff DiffSides, path string) (string, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--name-status", "-z").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).
		Arg("--diff-filter=R").
		Arg(diff.args()...).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}

	for _, file := range getCommitFilesFromFilenames(output) {
		if file.Path == path {
			return file.PreviousPath, nil
		}
	}
	return path, nil
}

// OldLineOfLine returns the number on the old side of diff of a line, given its
// number on the new side. oldPath and newPath are the paths of its file on the
// two sides. A line that the diff changes stands for a line that the change
// replaces: the one at the same place among the lines of the change, or the
// last of them if the change replaces fewer lines. ok is false for a line that
// the diff adds without replacing any. ignoreWhitespace says whether a line
// whose whitespace changed counts as unchanged, as it does in the diffs that we
// show if the user asks for it.
func (self *DiffCommands) OldLineOfLine(
	diff DiffSides, oldPath string, newPath string, newLine int, ignoreWhitespace bool,
) (int, bool, error) {
	changes, err := self.changedLines(diff, oldPath, newPath, ignoreWhitespace)
	if err != nil {
		return 0, false, err
	}
	oldLine, ok := changes.OldLineNumber(newLine)
	return oldLine, ok, nil
}

// OldLinesOfLines is OldLineOfLine for a range of lines (see
// patch.Patch.OldLineRange). ok is false if diff adds all lines of the range.
func (self *DiffCommands) OldLinesOfLines(
	diff DiffSides, oldPath string, newPath string, newLines models.LineRange,
) (oldLines models.LineRange, ok bool, err error) {
	changes, err := self.changedLines(diff, oldPath, newPath, false)
	if err != nil {
		return models.LineRange{}, false, err
	}
	oldLines.Start, oldLines.End, ok = changes.OldLineRange(newLines.Start, newLines.End)
	return oldLines, ok, nil
}

// changedLines returns the diff of a file without context lines. oldPath and
// newPath are the paths of the file on the two sides of diff.
func (self *DiffCommands) changedLines(
	diff DiffSides, oldPath string, newPath string, ignoreWhitespace bool,
) (*patch.Patch, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--unified=0").
		ArgIf(ignoreWhitespace, "--ignore-all-space").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).
		Arg(diff.args()...).
		Arg("--", oldPath).
		ArgIf(newPath != oldPath, newPath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	return patch.Parse(output), nil
}
