package git_commands

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/samber/lo"
)

func loadCommits(
	cmd *oscommands.CmdObj,
	filterPath string,
	parseLogLine func(string) (*models.Commit, bool),
) ([]*models.Commit, error) {
	commits := []*models.Commit{}
	err := streamCommits(cmd, filterPath, false, parseLogLine, func(commit *models.Commit) bool {
		commits = append(commits, commit)
		return false
	})
	return commits, err
}

// streamCommits is loadCommits for a caller that wants each commit as soon as
// git outputs it. If onCommit returns true, it stops. filterByLines says
// whether the log is filtered by a range of lines of the file at filterPath
// (see CommitLogOptions.FilterLines).
func streamCommits(
	cmd *oscommands.CmdObj,
	filterPath string,
	filterByLines bool,
	parseLogLine func(string) (*models.Commit, bool),
	onCommit func(*models.Commit) bool,
) error {
	marker := lo.Ternary(filterByLines, lineLogCommitMarker, commitMarker)
	var commit *models.Commit
	stopped := false
	var filterPaths []string
	var linePatch lineLogPatch
	// A string pool that stores interned strings to reduce memory usage
	pool := make(map[string]string)

	finishLastCommit := func() {
		if commit != nil {
			if filterByLines {
				filterPaths = linePatch.paths
				if linePatch.ranges != nil {
					commit.SetLineRanges(linePatch.ranges)
				}
				linePatch = lineLogPatch{}
			}

			// Only set the filter paths if we have one that is not contained in the original
			// filter path. When filtering on a directory, all file paths will start with that
			// directory, so we needn't bother storing the individual paths. Likewise, if we
			// filter on a file and the file path hasn't changed, we needn't store it either.
			// Only if a file has been moved or renamed do we need to store the paths, but then
			// we need them all so that we can properly render a diff for the rename.
			// A log by a range of lines stores them for every commit, because the
			// diff pane needs the path of the file in each one (see
			// models.Commit.LineRanges).
			if (filterByLines && len(filterPaths) > 0) || lo.SomeBy(filterPaths, func(path string) bool {
				return !strings.HasPrefix(path, filterPath)
			}) {
				commit.SetFilterPaths(lo.Map(filterPaths, func(path string, _ int) string {
					if v, ok := pool[path]; ok {
						return v
					}
					pool[path] = path
					return path
				}))
			}
			stopped = onCommit(commit)
			commit = nil
			filterPaths = nil
		}
	}
	err := cmd.RunAndProcessLines(func(line string) (bool, error) {
		if line == "" {
			return false, nil
		}

		if line[0] == marker {
			finishLastCommit()
			if stopped {
				return true, nil
			}
			var stop bool
			commit, stop = parseLogLine(line[1:])
			if stop {
				commit = nil
				return true, nil
			}
		} else if commit != nil && filterByLines {
			linePatch.addLine(line)
		} else if commit != nil && filterPath != "" {
			// We are filtering by path, and this line is the output of the --name-status flag
			fields := strings.Split(line, "\t")
			// We don't bother looking at the first field (it will be 'A', 'M', 'R072' or a bunch of others).
			// All we care about is the path(s), and there will be one for 'M' and 'A', and two for 'R' or 'C',
			// in which case we want them both so that we can show the diff between the two.
			if len(fields) > 1 {
				filterPaths = append(filterPaths, fields[1:]...)
			}
		}
		return false, nil
	})
	if !stopped {
		finishLastCommit()
	}
	return err
}

// The character that the lines of a git log start with that are about a
// commit, rather than about the paths that it changes (see prettyFormat and
// lineLogPrettyFormat)
const (
	commitMarker        byte = '+'
	lineLogCommitMarker byte = 0
)

// lineLogPatch reads the patch that git log -L outputs for a commit: the
// paths of the file in the commit and in its parent, and where the lines that
// the log follows are in the commit's version of the file.
type lineLogPatch struct {
	inHeader bool
	paths    []string
	ranges   []models.LineRange
}

func (self *lineLogPatch) addLine(line string) {
	switch {
	case strings.HasPrefix(line, "diff --git "):
		self.inHeader = true
	// Lines of the hunks can look like these header lines too
	case self.inHeader && (strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ")):
		// The old side of a file that the commit adds is /dev/null
		path := patch.PathFromDiffHeaderField(line[len("--- "):])
		if path != "" && path != "/dev/null" && !slices.Contains(self.paths, path) {
			self.paths = append(self.paths, path)
		}
	case strings.HasPrefix(line, "@@ "):
		self.inHeader = false
		// git log -L shows all lines of a range as the new side of a hunk
		if start, count, ok := patch.NewLinesOfHunkHeader(line); ok && count > 0 {
			self.ranges = append(self.ranges, models.LineRange{Start: start, End: start + count - 1})
		}
	}
}
