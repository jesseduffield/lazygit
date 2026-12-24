package patch

import (
	"regexp"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// DiffFilePrefix marks the start of a file's section in a (possibly multi-file)
// unified diff.
const DiffFilePrefix = "diff --git "

// submodulePrefix opens the line a submodule's section of a diff starts with, which
// stands in for the "diff --git" header a file of the repo gets.
const submodulePrefix = "Submodule "

// submoduleSectionPattern matches that line and captures the submodule's path. git
// writes one of two kinds: the commit the submodule is checked out at has moved
// ("Submodule sub a32f27c..2d9f921:", with "..." in place of ".." where the move is
// no fast-forward, " (rewind)" where it goes backwards, and a message in brackets in
// place of the colon where the two commits can't both be read), or its working tree
// is dirty ("Submodule sub contains untracked content").
//
// The path is captured greedily: git writes it unquoted, so a path that itself ends
// in something reading like a range of commits is told apart by taking the last such
// range on the line.
var submoduleSectionPattern = regexp.MustCompile(
	`^Submodule (.+) (?:contains (?:untracked|modified) content|[0-9a-f]+\.{2,3}[0-9a-f]+(?: \(.*\))?:?)$`)

// PathFromDiffHeader extracts the new-file path of a single diff section. A
// submodule's section states its path in the line it opens with. For a file of the
// repo the path comes from the "+++ " line, falling back to the "--- " line when the
// new path is /dev/null (a deleted file). A section without these lines has no hunks:
// it is a rename or copy without a content change, a change of the file mode, or a
// binary file. The path then comes from the "rename to" or "copy to" line, or failing
// that from the "diff --git" line.
func PathFromDiffHeader(fileLines []string) string {
	if path := SubmodulePath(fileLines[0]); path != "" {
		return path
	}

	var oldPath, newPath, copiedOrRenamedPath string
	for _, line := range fileLines {
		if strings.HasPrefix(line, "@@") {
			break // past the header
		}
		switch {
		case strings.HasPrefix(line, "+++ "):
			newPath = PathFromDiffHeaderField(strings.TrimPrefix(line, "+++ "))
		case strings.HasPrefix(line, "--- "):
			oldPath = PathFromDiffHeaderField(strings.TrimPrefix(line, "--- "))
		case strings.HasPrefix(line, "rename to "):
			copiedOrRenamedPath, _ = UnquoteDiffPath(strings.TrimPrefix(line, "rename to "))
		case strings.HasPrefix(line, "copy to "):
			copiedOrRenamedPath, _ = UnquoteDiffPath(strings.TrimPrefix(line, "copy to "))
		}
	}

	if newPath != "" && newPath != "/dev/null" {
		return newPath
	}
	if oldPath != "" && oldPath != "/dev/null" {
		return oldPath
	}
	if copiedOrRenamedPath != "" {
		return copiedOrRenamedPath
	}
	return pathFromDiffGitLine(fileLines[0])
}

// SubmodulePath returns the submodule whose section the given line opens, and "" for
// every other line.
//
// A submodule gets no "diff --git" header and no hunks: git states which commits it
// moved between and lists them, so that one line is all there is to take the path
// from. The prefix is tested first so that the pattern is run over next to no lines
// of a diff.
func SubmodulePath(line string) string {
	if !strings.HasPrefix(line, submodulePrefix) {
		return ""
	}
	if match := submoduleSectionPattern.FindStringSubmatch(line); match != nil {
		return match[1]
	}
	return ""
}

// pathFromDiffGitLine extracts the path from a "diff --git" line of a file whose
// path is the same on both sides. The two paths are separated by a space, but a
// path may contain spaces too. So, like `git apply`, we split the line at the space
// where the two halves name the same path once their prefixes are stripped. Either
// half may be quoted.
func pathFromDiffGitLine(line string) string {
	rest := strings.TrimPrefix(line, DiffFilePrefix)
	for i, c := range rest {
		if c != ' ' {
			continue
		}
		path := PathFromDiffHeaderField(rest[i+1:])
		if path != "" && path == PathFromDiffHeaderField(rest[:i]) {
			return path
		}
	}
	return ""
}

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
