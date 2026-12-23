// Package gittest helps unit tests that run git
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// UseEmptyGitConfig makes git ignore the config of the user and of the system,
// for the rest of the test. Settings such as core.excludesFile or core.autocrlf
// could otherwise change what git does in the test.
func UseEmptyGitConfig(t *testing.T) {
	t.Helper()
	globalConfig := filepath.Join(t.TempDir(), "gitconfig")
	if !assert.NoError(t, os.WriteFile(globalConfig, []byte{}, 0o644)) {
		t.FailNow()
	}

	t.Setenv("GIT_CONFIG_GLOBAL", globalConfig)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

// UnsetGitRepoEnvVars unsets the environment variables that point git to a
// particular repository, for the rest of the test. For example, `git rebase
// --exec` sets GIT_DIR for the commands it runs in a linked worktree. If the
// tests run there, the git commands of the test would operate on that
// worktree's repository instead of the test's own one.
func UnsetGitRepoEnvVars(t *testing.T) {
	t.Helper()
	output, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	if !assert.NoError(t, err) {
		t.FailNow()
	}

	for name := range strings.FieldsSeq(string(output)) {
		// t.Setenv restores the original value when the test is done
		t.Setenv(name, "")
		assert.NoError(t, os.Unsetenv(name))
	}
}
