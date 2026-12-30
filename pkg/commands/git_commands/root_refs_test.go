package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

func TestReadRootRef(t *testing.T) {
	revParseArgs := []string{"rev-parse", "--verify", "--quiet", "CHERRY_PICK_HEAD"}

	scenarios := []struct {
		testName string
		files    map[string]string
		runner   *oscommands.FakeCmdObjRunner
		expected string
	}{
		{
			testName: "the ref is a file",
			files:    map[string]string{"HEAD": "ref: refs/heads/main\n", "CHERRY_PICK_HEAD": "1234567\n"},
			runner:   oscommands.NewFakeRunner(t),
			expected: "1234567",
		},
		{
			testName: "refs are files, and the ref doesn't exist",
			files:    map[string]string{"HEAD": "ref: refs/heads/main\n"},
			runner:   oscommands.NewFakeRunner(t),
			expected: "",
		},
		{
			testName: "the ref is in a reftable",
			files:    map[string]string{"HEAD": "ref: refs/heads/.invalid\n"},
			runner:   oscommands.NewFakeRunner(t).ExpectGitArgs(revParseArgs, "1234567\n", nil),
			expected: "1234567",
		},
		{
			testName: "refs are in a reftable, and the ref doesn't exist",
			files:    map[string]string{"HEAD": "ref: refs/heads/.invalid\n"},
			runner:   oscommands.NewFakeRunner(t).ExpectGitArgs(revParseArgs, "", errors.New("exit status 1")),
			expected: "",
		},
		{
			testName: "refs are in a reftable, and git fails",
			files:    map[string]string{"HEAD": "ref: refs/heads/.invalid\n"},
			runner:   oscommands.NewFakeRunner(t).ExpectGitArgs(revParseArgs, "fatal: error", errors.New("exit status 128")),
			expected: "",
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			gitDir := t.TempDir()
			for path, content := range s.files {
				assert.NoError(t, os.WriteFile(filepath.Join(gitDir, path), []byte(content), 0o644))
			}

			hash := readRootRef(oscommands.NewDummyCmdObjBuilder(s.runner), gitDir, "CHERRY_PICK_HEAD")

			assert.Equal(t, s.expected, hash)
			s.runner.CheckForMissingCalls()
		})
	}
}
