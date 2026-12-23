package git_commands

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type BlameCommands struct {
	*GitCommon
}

func NewBlameCommands(gitCommon *GitCommon) *BlameCommands {
	return &BlameCommands{
		GitCommon: gitCommon,
	}
}

// Blame a range of lines. For each line, output the hash of the commit where
// the line last changed, then a space, then a description of the commit (author
// and date), another space, and then the line. For example:
//
//	ac90ebac688fe8bc2ffd922157a9d2c54681d2aa (Stefan Haller 2023-08-01 14:54:56 +0200 11) func NewBlameCommands(gitCommon *GitCommon) *BlameCommands {
//	ac90ebac688fe8bc2ffd922157a9d2c54681d2aa (Stefan Haller 2023-08-01 14:54:56 +0200 12) 	return &BlameCommands{
//	ac90ebac688fe8bc2ffd922157a9d2c54681d2aa (Stefan Haller 2023-08-01 14:54:56 +0200 13) 		GitCommon: gitCommon,
func (self *BlameCommands) BlameLineRange(filename string, commit string, firstLine int, numLines int) (string, error) {
	cmdArgs := NewGitCmd("blame").
		Arg("-l").
		Arg(fmt.Sprintf("-L%d,+%d", firstLine, numLines)).
		Arg(commit).
		Arg("--").
		Arg(filename)

	return self.cmd.New(cmdArgs.ToArgv()).DontLog().RunWithOutput()
}

// LineOrigin is the commit that last changed a line, and where the line is in
// that commit's version of the file
type LineOrigin struct {
	Hash string
	// Path is the path of the file in that commit. It differs from the path
	// that was blamed if the file was renamed since.
	Path string
	Line int
	// Subject is the subject of the commit
	Subject string
}

// IsCommitted reports whether a commit changed the line, as opposed to the line
// being one that only the index or the working tree have
func (self LineOrigin) IsCommitted() bool {
	return strings.Trim(self.Hash, "0") != ""
}

// OriginsOfLines finds the commits that last changed the given lines of the
// version of path at rev, and returns them in the order of lines. If rev is
// "", it blames the version of path in the index.
func (self *BlameCommands) OriginsOfLines(rev string, path string, lines []int, ignoreWhitespace bool) ([]LineOrigin, error) {
	if rev == "" {
		return self.OriginsOfLinesInStage(0, path, lines, ignoreWhitespace)
	}

	cmdArgs := blameLinesCmdArgs(lines, ignoreWhitespace).Arg(rev, "--", path)
	return originsOfLines(self.cmd.New(cmdArgs.ToArgv()).DontLog(), path, lines)
}

// OriginsOfLinesInStage is OriginsOfLines for the version of path in the given
// stage of the index. Stage 0 is the index of a file without conflicts; stages
// 1, 2 and 3 are the base and the two sides of a file with conflicts.
func (self *BlameCommands) OriginsOfLinesInStage(stage int, path string, lines []int, ignoreWhitespace bool) ([]LineOrigin, error) {
	// git blame can't read the index, but it can blame contents that it is
	// given as if they were the version of the file in the working tree
	contents, err := self.cmd.New(
		NewGitCmd("show").
			Arg(fmt.Sprintf(":%d:%s", stage, path)).
			ToArgv()).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}

	cmdArgs := blameLinesCmdArgs(lines, ignoreWhitespace).Arg("--contents", "-", "--", path)
	cmdObj := self.cmd.New(cmdArgs.ToArgv()).DontLog()
	cmdObj.SetStdin(contents)
	return originsOfLines(cmdObj, path, lines)
}

// OriginsOfLinesInWorkingTree is OriginsOfLines for the version of path in the
// working tree. If path has merge conflicts, and a merge caused them, git blame
// also finds the commits of the merged branch.
func (self *BlameCommands) OriginsOfLinesInWorkingTree(path string, lines []int, ignoreWhitespace bool) ([]LineOrigin, error) {
	cmdArgs := blameLinesCmdArgs(lines, ignoreWhitespace).Arg("--", path)
	return originsOfLines(self.cmd.New(cmdArgs.ToArgv()).DontLog(), path, lines)
}

// LineDeletion is the commit that deleted a line, and where the line was
// before that commit
type LineDeletion struct {
	// The commit that deleted the line, and the path of the file in that
	// commit
	Hash string
	Path string
	// The number of the line in the version of the file before the commit
	OldLine int
}

// DeletionsOfLines finds the commits that deleted the given lines of the
// version of path in start, on the way from start to end, and returns them in
// the order of lines. start must be an ancestor of end. A line that end still
// has has no deletion; its LineDeletion is empty.
func (self *BlameCommands) DeletionsOfLines(
	start string, end string, path string, lines []int, ignoreWhitespace bool,
) ([]LineDeletion, error) {
	// A reverse blame finds the last commit that had each line. It names the
	// child of that commit that doesn't have the line as the previous one.
	cmdArgs := blameLinesCmdArgs(lines, ignoreWhitespace).Arg("--reverse", start+".."+end, "--", path)
	output, err := self.cmd.New(cmdArgs.ToArgv()).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}

	records, err := blameRecords(output)
	if err != nil {
		return nil, err
	}
	deletionsByLine := map[int]LineDeletion{}
	for _, record := range records {
		blamedLine, deletion, err := parseLineDeletion(record)
		if err != nil {
			return nil, err
		}
		deletionsByLine[blamedLine] = deletion
	}

	deletions := make([]LineDeletion, 0, len(lines))
	for _, line := range lines {
		deletion, ok := deletionsByLine[line]
		if !ok {
			return nil, fmt.Errorf("git blame didn't blame line %d of %s", line, path)
		}
		deletions = append(deletions, deletion)
	}
	return deletions, nil
}

// parseLineDeletion parses the record that git blame --reverse --line-porcelain
// outputs for a line, and returns the line's number in the version that was
// blamed, and its deletion. The record is like the one that parseLineOrigin
// parses, for the last commit that had the line. If a child of that commit
// doesn't have the line, a header names that child, and the file's path in it:
//
//	previous 5c3dbbc3c81e2ea7b4ba2fdd47de96d09eb2f56d pkg/commands/git_commands/blame.go
func parseLineDeletion(record []string) (int, LineDeletion, error) {
	fields := strings.Fields(record[0])
	if len(fields) < 3 {
		return 0, LineDeletion{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}
	line, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, LineDeletion{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}
	blamedLine, err := strconv.Atoi(fields[2])
	if err != nil {
		return 0, LineDeletion{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}

	for _, header := range record[1:] {
		previous, ok := strings.CutPrefix(header, "previous ")
		if !ok {
			continue
		}
		hash, quotedPath, _ := strings.Cut(previous, " ")
		path, err := utils.UnquoteGitPath(quotedPath)
		if err != nil {
			return 0, LineDeletion{}, err
		}
		return blamedLine, LineDeletion{Hash: hash, Path: path, OldLine: line}, nil
	}
	return blamedLine, LineDeletion{}, nil
}

// blameLinesCmdArgs returns the start of a git blame command that blames lines
// and outputs their origins for parseLineOrigins
func blameLinesCmdArgs(lines []int, ignoreWhitespace bool) *GitCommandBuilder {
	cmdArgs := NewGitCmd("blame").
		Arg("--line-porcelain").
		ArgIf(ignoreWhitespace, "-w")
	for _, lineRange := range lineRangesOf(lines) {
		cmdArgs.Arg(fmt.Sprintf("-L%d,%d", lineRange.Start, lineRange.End))
	}
	return cmdArgs
}

// originsOfLines runs cmdObj, a git blame of the given lines of path that
// blameLinesCmdArgs started, and returns the origins of the lines in their
// order
func originsOfLines(cmdObj *oscommands.CmdObj, path string, lines []int) ([]LineOrigin, error) {
	output, err := cmdObj.RunWithOutput()
	if err != nil {
		return nil, err
	}

	originsByLine, err := parseLineOrigins(output)
	if err != nil {
		return nil, err
	}
	origins := make([]LineOrigin, 0, len(lines))
	for _, line := range lines {
		origin, ok := originsByLine[line]
		if !ok {
			return nil, fmt.Errorf("git blame didn't blame line %d of %s", line, path)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}

// lineRangesOf returns the ranges of consecutive lines that lines consist of,
// in ascending order. A line that lines has several times is in one range.
func lineRangesOf(lines []int) []models.LineRange {
	sorted := slices.Clone(lines)
	slices.Sort(sorted)
	ranges := []models.LineRange{}
	for _, line := range slices.Compact(sorted) {
		if len(ranges) > 0 && ranges[len(ranges)-1].End == line-1 {
			ranges[len(ranges)-1].End = line
		} else {
			ranges = append(ranges, models.LineRange{Start: line, End: line})
		}
	}
	return ranges
}

// parseLineOrigins parses the output of git blame --line-porcelain, and returns
// the origins of the lines that it blamed by their numbers in the version that
// was blamed. The output has a record for each line (see parseLineOrigin).
func parseLineOrigins(output string) (map[int]LineOrigin, error) {
	records, err := blameRecords(output)
	if err != nil {
		return nil, err
	}
	origins := map[int]LineOrigin{}
	for _, record := range records {
		blamedLine, origin, err := parseLineOrigin(record)
		if err != nil {
			return nil, err
		}
		origins[blamedLine] = origin
	}
	return origins, nil
}

// blameRecords splits the output of git blame --line-porcelain into the records
// of the lines that it blamed. Each record ends with the line itself, prefixed
// by a tab.
func blameRecords(output string) ([][]string, error) {
	records := [][]string{}
	record := []string{}
	for line := range strings.SplitSeq(strings.TrimSuffix(output, "\n"), "\n") {
		record = append(record, line)
		if !strings.HasPrefix(line, "\t") {
			continue
		}
		records = append(records, record)
		record = []string{}
	}
	if len(record) > 0 {
		return nil, fmt.Errorf("unexpected output of git blame: %q", output)
	}
	return records, nil
}

// parseLineOrigin parses the record that git blame --line-porcelain outputs
// for a line, and returns the line's number in the version that was blamed,
// and its origin. The record starts with the commit's hash, the line's number
// in that commit, and its number in the version that was blamed, and goes on
// with headers. They give the commit's subject, and end with the name of the
// file in that commit:
//
//	ac90ebac688fe8bc2ffd922157a9d2c54681d2aa 11 12 1
//	author Stefan Haller
//	...
//	summary Add blame commands
//	...
//	filename pkg/commands/git_commands/blame.go
//		func NewBlameCommands(gitCommon *GitCommon) *BlameCommands {
func parseLineOrigin(record []string) (int, LineOrigin, error) {
	fields := strings.Fields(record[0])
	if len(fields) < 3 {
		return 0, LineOrigin{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}
	line, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, LineOrigin{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}
	blamedLine, err := strconv.Atoi(fields[2])
	if err != nil {
		return 0, LineOrigin{}, fmt.Errorf("unexpected output of git blame: %q", record[0])
	}

	subject := ""
	for _, header := range record[1:] {
		if strings.HasPrefix(header, "\t") {
			break
		}
		if summary, ok := strings.CutPrefix(header, "summary "); ok {
			subject = summary
		}
		if filename, ok := strings.CutPrefix(header, "filename "); ok {
			path, err := utils.UnquoteGitPath(filename)
			if err != nil {
				return 0, LineOrigin{}, err
			}
			return blamedLine, LineOrigin{Hash: fields[0], Path: path, Line: line, Subject: subject}, nil
		}
	}

	return 0, LineOrigin{}, errors.New("git blame didn't name the file")
}
