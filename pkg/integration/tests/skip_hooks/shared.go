package skip_hooks

import (
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// The tests in this package make sure that lazygit skips the hooks when the
// commit that it makes or rewrites has the skip-hook prefix. Add this hook at
// the end of SetupRepo, so that the commits made there aren't affected by it.
func addFailingPreCommitHook(shell *Shell) {
	shell.CreateFile(".git/hooks/pre-commit", "#!/bin/sh\nexit 1\n")
	shell.MakeExecutable(".git/hooks/pre-commit")
}
