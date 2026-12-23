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
		Arg(fmt.Sprintf("--find-renames=%d%%", self.diffOptionsManager.RenameSimilarityThreshold())).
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

// OldLinesOfLines returns the range of lines on the old side of diff that a
// range of lines on its new side stands for (see patch.Patch.OldLineRange).
// oldPath and newPath are the paths of their file on the two sides. ok is false
// if diff adds all lines of the range.
func (self *DiffCommands) OldLinesOfLines(
	diff DiffSides, oldPath string, newPath string, newLines models.LineRange,
) (oldLines models.LineRange, ok bool, err error) {
	changes, err := self.ChangedLines(diff, oldPath, newPath, false)
	if err != nil {
		return models.LineRange{}, false, err
	}
	oldLines.Start, oldLines.End, ok = changes.OldLineRange(newLines.Start, newLines.End)
	return oldLines, ok, nil
}

// ChangedLines returns the diff of a file without context lines, which maps
// the lines of the file between the two sides of diff (see
// patch.Patch.OldLineNumber). oldPath and newPath are the paths of the file on
// the two sides. ignoreWhitespace says whether a line whose whitespace changed
// counts as unchanged, as it does in the diffs that we show if the user asks
// for it.
func (self *DiffCommands) ChangedLines(
	diff DiffSides, oldPath string, newPath string, ignoreWhitespace bool,
) (*patch.Patch, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--unified=0").
		ArgIf(ignoreWhitespace, "--ignore-all-space").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.diffOptionsManager.RenameSimilarityThreshold())).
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

// ChangedLinesBetweenStages is ChangedLines for the diff between the versions
// of a file with conflicts in two stages of the index. Stages 1, 2 and 3 are
// the base and the two sides of the conflicts.
func (self *DiffCommands) ChangedLinesBetweenStages(path string, fromStage int, toStage int) (*patch.Patch, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--unified=0").
		Arg(fmt.Sprintf(":%d:%s", fromStage, path), fmt.Sprintf(":%d:%s", toStage, path)).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	return patch.Parse(output), nil
}

// ChangedLinesOfConflictSide is ChangedLines for the diff from a version of a
// file with conflicts in the given stage of the index to the file in the
// working tree, which has the conflicts. Stages 1, 2 and 3 are the base and
// the two sides of the conflicts. The diff maps the lines of the working tree
// that came from that version to their numbers in it. path is the path of the
// file in the working tree.
func (self *DiffCommands) ChangedLinesOfConflictSide(stage int, path string) (*patch.Patch, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--unified=0").
		Arg(fmt.Sprintf("-%d", stage)).
		Arg("--", path).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	return patch.Parse(output), nil
}
