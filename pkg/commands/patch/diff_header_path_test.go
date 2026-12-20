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
