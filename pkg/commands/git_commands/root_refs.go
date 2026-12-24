package git_commands

import (
	"os"
	"path/filepath"
	"strings"
)

// ReftableHeadStub is the content of the HEAD file of a repo that keeps its refs
// in a reftable. The refs live in a binary table there, and the branch that the
// file names resolves nowhere, so that a reader of the file gets an error
// instead of a stale answer.
const ReftableHeadStub = "ref: refs/heads/.invalid"

// readRootRef returns the hash that a ref at the root of gitDir, such as
// CHERRY_PICK_HEAD, points to, or "" if the ref doesn't exist.
func readRootRef(gitDir string, name string) string {
	content, err := os.ReadFile(filepath.Join(gitDir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}
