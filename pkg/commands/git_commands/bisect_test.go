package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

func TestBisectGetInfo(t *testing.T) {
	forEachRefArgs := []string{"for-each-ref", "--format=%(objectname) %(refname:lstrip=2)", "refs/bisect"}
	headRevParseArgs := []string{"rev-parse", "--verify", "--quiet", "HEAD"}

	scenarios := []struct {
		testName          string
		files             map[string]string
		runner            *oscommands.FakeCmdObjRunner
		expectedStarted   bool
		expectedBisecting bool
		expectedStatuses  map[string]BisectStatus
		expectedCurrent   string
	}{
		{
			testName:        "no bisect in progress",
			files:           map[string]string{},
			runner:          oscommands.NewFakeRunner(t),
			expectedStarted: false,
		},
		{
			testName:         "no commit is marked yet",
			files:            map[string]string{"BISECT_START": "main\n"},
			runner:           oscommands.NewFakeRunner(t).ExpectGitArgs(forEachRefArgs, "", nil),
			expectedStarted:  true,
			expectedStatuses: map[string]BisectStatus{},
		},
		{
			testName: "default terms",
			files: map[string]string{
				"BISECT_START":        "main\n",
				"BISECT_EXPECTED_REV": "ccc\n",
			},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(forEachRefArgs, "eee bad\naaa good-aaa\nbbb good-bbb\nddd skip-ddd\n", nil),
			expectedStarted:   true,
			expectedBisecting: true,
			expectedStatuses: map[string]BisectStatus{
				"eee": BisectStatusNew,
				"aaa": BisectStatusOld,
				"bbb": BisectStatusOld,
				"ddd": BisectStatusSkipped,
			},
			expectedCurrent: "ccc",
		},
		{
			testName: "custom terms",
			files: map[string]string{
				"BISECT_START":        "main\n",
				"BISECT_TERMS":        "fixed\nbroken\n",
				"BISECT_EXPECTED_REV": "bbb\n",
			},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(forEachRefArgs, "aaa broken-aaa\nccc fixed\n", nil),
			expectedStarted:   true,
			expectedBisecting: true,
			expectedStatuses: map[string]BisectStatus{
				"aaa": BisectStatusOld,
				"ccc": BisectStatusNew,
			},
			expectedCurrent: "bbb",
		},
		{
			testName: "checked out another commit during bisect",
			files: map[string]string{
				"BISECT_START":        "main\n",
				"BISECT_EXPECTED_REV": "ccc\n",
				"HEAD":                "fff\n",
			},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(forEachRefArgs, "eee bad\naaa good-aaa\nbbb good-bbb\nddd skip-ddd\n", nil),
			expectedStarted:   true,
			expectedBisecting: true,
			expectedStatuses: map[string]BisectStatus{
				"eee": BisectStatusNew,
				"aaa": BisectStatusOld,
				"bbb": BisectStatusOld,
				"ddd": BisectStatusSkipped,
			},
			expectedCurrent: "fff",
		},
		{
			testName: "checked out a branch during bisect",
			files: map[string]string{
				"BISECT_START":        "main\n",
				"BISECT_EXPECTED_REV": "ccc\n",
				"HEAD":                "ref: refs/heads/main\n",
			},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(forEachRefArgs, "eee bad\naaa good-aaa\nbbb good-bbb\nddd skip-ddd\n", nil).
				ExpectGitArgs(headRevParseArgs, "fff\n", nil),
			expectedStarted:   true,
			expectedBisecting: true,
			expectedStatuses: map[string]BisectStatus{
				"eee": BisectStatusNew,
				"aaa": BisectStatusOld,
				"bbb": BisectStatusOld,
				"ddd": BisectStatusSkipped,
			},
			expectedCurrent: "fff",
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			repoDir := t.TempDir()
			gitDir := filepath.Join(repoDir, ".git")
			assert.NoError(t, os.Mkdir(gitDir, 0o755))
			for path, content := range s.files {
				assert.NoError(t, os.WriteFile(filepath.Join(gitDir, path), []byte(content), 0o644))
			}
			instance := NewBisectCommands(buildGitCommon(commonDeps{runner: s.runner, repoPaths: MockRepoPaths(repoDir)}))

			info := instance.GetInfo()

			assert.Equal(t, s.expectedStarted, info.Started())
			assert.Equal(t, s.expectedBisecting, info.Bisecting())
			assert.Equal(t, s.expectedStatuses, info.statusMap)
			assert.Equal(t, s.expectedCurrent, info.GetCurrentHash())
			s.runner.CheckForMissingCalls()
		})
	}
}
