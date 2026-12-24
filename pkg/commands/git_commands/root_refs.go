package git_commands

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// ReftableHeadStub is the content of the HEAD file of a repo that keeps its refs
// in a reftable. The refs live in a binary table there, and the branch that the
// file names resolves nowhere, so that a reader of the file gets an error
// instead of a stale answer.
const ReftableHeadStub = "ref: refs/heads/.invalid"

// readRootRef returns the hash that a ref at the root of gitDir, such as
// CHERRY_PICK_HEAD, points to, or "" if the ref doesn't exist. gitDir must be
// the git dir of the worktree in which cmd runs its commands.
//
// This only runs git if the repo keeps its refs in a reftable. Otherwise the ref
// is a file, and reading it is a lot faster.
func readRootRef(cmd oscommands.ICmdObjBuilder, gitDir string, name string) string {
	if keepsRefsInReftable(gitDir) {
		hash, _, err := cmd.New(NewGitCmd("rev-parse").Arg("--verify", "--quiet", name).ToArgv()).DontLog().RunWithOutputs()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(hash)
	}

	content, err := os.ReadFile(filepath.Join(gitDir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func keepsRefsInReftable(gitDir string) bool {
	head, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	return err == nil && strings.TrimSpace(string(head)) == ReftableHeadStub
}
