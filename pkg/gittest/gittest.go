// Package gittest helps unit tests that run git
package gittest

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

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
