package patch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathFromDiffHeaderField(t *testing.T) {
	scenarios := []struct {
		name     string
		field    string
		expected string
	}{
		{"new side", "b/file.go", "file.go"},
		{"old side", "a/file.go", "file.go"},
		{"a missing file", "/dev/null", "/dev/null"},
		{"file in a directory", "b/dir/file.go", "dir/file.go"},
		// diff.mnemonicPrefix makes git name the two sides by what they are.
		{"index side", "i/file.go", "file.go"},
		{"working tree side", "w/file.go", "file.go"},
		{"no prefix", "file.go", ""},
		// git terminates the field with a tab when the path has a space in it.
		{"path with a space", "b/with space.go\t", "with space.go"},
		// With core.quotePath enabled (the default) every non-ASCII byte is
		// escaped, and the field is quoted as a whole, prefix included.
		{"non-ASCII path", `"b/caf\303\251.go"`, "café.go"},
		{"non-ASCII path with a space", "\"b/caf\\303\\251 x.go\"\t", "café x.go"},
		{"path with a double quote", `"b/we\"ird.go"`, `we"ird.go`},
		{"path with a backslash", `"b/back\\slash.go"`, `back\slash.go`},
		{"path with a tab", `"b/tab\there.go"`, "tab\there.go"},
		{"undecodable", `"b/unterminated`, ""},
		{"quoted with a mnemonic prefix", `"w/caf\303\251.go"`, "café.go"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, PathFromDiffHeaderField(s.field))
		})
	}
}

func TestSubmodulePath(t *testing.T) {
	scenarios := []struct {
		name     string
		line     string
		expected string
	}{
		{"moved on", "Submodule modules/xyz a32f27c..2d9f921:", "modules/xyz"},
		{"moved back", "Submodule modules/xyz 2d9f921..a32f27c (rewind):", "modules/xyz"},
		{"moved sideways", "Submodule modules/xyz a32f27c...2d9f921:", "modules/xyz"},
		{"added", "Submodule modules/xyz 0000000...2d9f921 (new submodule)", "modules/xyz"},
		{"removed", "Submodule modules/xyz a32f27c...0000000 (submodule deleted)", "modules/xyz"},
		{"commits missing", "Submodule modules/xyz a32f27c...2d9f921 (commits not present)", "modules/xyz"},
		{"dirty", "Submodule modules/xyz contains modified content", "modules/xyz"},
		{"with something new in it", "Submodule modules/xyz contains untracked content", "modules/xyz"},
		// git writes the path unquoted, so one with a space in it, or one ending in
		// something that reads like a range of commits, is told apart by matching the
		// last range on the line.
		{"path with a space", "Submodule my modules/xyz a32f27c..2d9f921:", "my modules/xyz"},
		{"path reading like a range", "Submodule a32f27c..2d9f921 deadbee..fa1afe1:", "a32f27c..2d9f921"},
		// A line of a file that reads like one of these is indented by the column the
		// diff states the line's side in, so it cannot be mistaken for one.
		{"a line of a file", " Submodule modules/xyz contains modified content", ""},
		{"something else entirely", "Submodule support was added", ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, SubmodulePath(s.line))
		})
	}
}

func TestPathFromDiffGitLine(t *testing.T) {
	scenarios := []struct {
		name     string
		line     string
		expected string
	}{
		{"default prefixes", "diff --git a/file.go b/file.go", "file.go"},
		{"mnemonic prefixes", "diff --git i/file.go w/file.go", "file.go"},
		{"path with a space", "diff --git i/my file.go w/my file.go", "my file.go"},
		{"path that looks like it holds the other path", "diff --git i/x w/y w/x w/y", "x w/y"},
		{"quoted paths", `diff --git "i/caf\303\251.go" "w/caf\303\251.go"`, "café.go"},
		// A rename; its path comes from the "rename to" line.
		{"different paths", "diff --git c/old.go i/new.go", ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, pathFromDiffGitLine(s.line))
		})
	}
}
