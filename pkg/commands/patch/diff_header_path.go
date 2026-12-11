package patch

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// PathFromDiffHeaderField decodes one path field of a diff header — the part
// after "--- " or "+++ ", or one of the two paths on the "diff --git" line —
// into the repo-relative path it names.
//
// Returns "" for a field we can't decode: better to resolve nothing than to point
// a consumer at a path that doesn't exist.
func PathFromDiffHeaderField(field string) string {
	path, ok := UnquoteDiffPath(field)
	if !ok {
		return ""
	}
	if path == "/dev/null" {
		return path
	}
	return stripDiffPathPrefix(path)
}

// UnquoteDiffPath decodes a path as git spells it in a diff header. git does this
// in three ways: plain; terminated by a tab, when the path contains a space; or
// C-quoted as a whole (see utils.UnquoteGitPath).
//
// ok is false for a quoted path we can't decode.
func UnquoteDiffPath(field string) (path string, ok bool) {
	path, err := utils.UnquoteGitPath(strings.TrimSuffix(field, "\t"))
	if err != nil {
		return "", false
	}
	return path, true
}

// stripDiffPathPrefix removes the prefix git puts in front of the paths in a diff
// header. By default this is a/ or b/, but with diff.mnemonicPrefix git uses a
// letter that names what is compared, such as i/ for the index and w/ for the
// working tree. Either way the prefix is the first component of the path, and we
// ask git to always put one there (ParseableDiffPrefixes). `git apply` strips the
// same component by default.
//
// Returns "" for a path without a slash, which has no prefix to strip.
func stripDiffPathPrefix(path string) string {
	_, rest, found := strings.Cut(path, "/")
	if !found {
		return ""
	}
	return rest
}
