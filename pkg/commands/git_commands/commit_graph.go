package git_commands

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/samber/lo"
	"github.com/spf13/afero"
)

// A commit-graph file stores the parents and generation numbers of the commits
// of a repository. Git can output the first commits of a topologically ordered
// log with it without walking the whole history first.
type CommitGraphCommands struct {
	*GitCommon
}

func NewCommitGraphCommands(gitCommon *GitCommon) *CommitGraphCommands {
	return &CommitGraphCommands{
		GitCommon: gitCommon,
	}
}

// Exists reports whether git finds a commit-graph for the repository. Git reads
// the commit-graphs of the alternate object directories too, so a repository
// that borrows its objects from another one has one if that one has one.
func (self *CommitGraphCommands) Exists() bool {
	return lo.SomeBy(self.objectDirs(), func(objectsDir string) bool {
		return lo.SomeBy([]string{
			filepath.Join(objectsDir, "info", "commit-graph"),
			filepath.Join(objectsDir, "info", "commit-graphs", "commit-graph-chain"),
		}, func(path string) bool {
			_, err := self.Fs.Stat(path)
			return err == nil
		})
	})
}

// objectDirs returns the repository's object directory, followed by the
// alternate object directories that it lists in objects/info/alternates
func (self *CommitGraphCommands) objectDirs() []string {
	objectsDir := filepath.Join(self.repoPaths.RepoGitDirPath(), "objects")
	result := []string{objectsDir}

	content, err := afero.ReadFile(self.Fs, filepath.Join(objectsDir, "info", "alternates"))
	if err != nil {
		return result
	}

	for line := range strings.Lines(string(content)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Git resolves a relative path against the object directory. On
		// Windows, git counts a path as absolute if it has a drive letter or
		// starts with a separator. filepath.IsAbs requires both.
		if filepath.VolumeName(line) == "" && !os.IsPathSeparator(line[0]) {
			line = filepath.Join(objectsDir, line)
		}
		result = append(result, line)
	}

	return result
}

// Write writes a commit-graph for all commits that a ref can reach
func (self *CommitGraphCommands) Write() error {
	cmdArgs := NewGitCmd("commit-graph").Arg("write", "--reachable").ToArgv()

	return self.cmd.New(cmdArgs).Run()
}
