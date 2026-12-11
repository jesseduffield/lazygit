package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_forEachLineInStream(t *testing.T) {
	scenarios := []struct {
		name          string
		input         string
		expectedLines []string
	}{
		{
			name:          "empty input",
			input:         "",
			expectedLines: []string{},
		},
		{
			name:          "single line",
			input:         "abc\n",
			expectedLines: []string{"abc\n"},
		},
		{
			name:          "single line without line feed",
			input:         "abc",
			expectedLines: []string{"abc"},
		},
		{
			name:          "multiple lines",
			input:         "abc\ndef\n",
			expectedLines: []string{"abc\n", "def\n"},
		},
		{
			name:          "multiple lines including empty lines",
			input:         "abc\n\ndef\n",
			expectedLines: []string{"abc\n", "\n", "def\n"},
		},
		{
			name:          "multiple lines without linefeed at end of file",
			input:         "abc\ndef\nghi",
			expectedLines: []string{"abc\n", "def\n", "ghi"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			lines := []string{}
			forEachLineInStream(strings.NewReader(s.input), func(line string, i int) {
				lines = append(lines, line)
			})
			assert.EqualValues(t, s.expectedLines, lines)
		})
	}
}

func TestRelPathInside(t *testing.T) {
	rel, ok := RelPathInside("/repo", "/repo/dir/file.txt")
	assert.True(t, ok)
	assert.Equal(t, filepath.Join("dir", "file.txt"), rel)

	rel, ok = RelPathInside("/repo", "/repo")
	assert.True(t, ok)
	assert.Equal(t, ".", rel)

	_, ok = RelPathInside("/repo", "/other/file.txt")
	assert.False(t, ok)

	_, ok = RelPathInside("/repo/dir", "/repo/file.txt")
	assert.False(t, ok)
}

func TestNearestExistingDir(t *testing.T) {
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "dir"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "dir", "file"), []byte("content"), 0o644))

	scenarios := []struct {
		name     string
		path     string
		expected string
	}{
		{
			name:     "directory",
			path:     filepath.Join(root, "dir"),
			expected: filepath.Join(root, "dir"),
		},
		{
			name:     "file",
			path:     filepath.Join(root, "dir", "file"),
			expected: filepath.Join(root, "dir"),
		},
		{
			name:     "missing file in a directory that exists",
			path:     filepath.Join(root, "dir", "missing"),
			expected: filepath.Join(root, "dir"),
		},
		{
			name:     "missing file in a missing directory",
			path:     filepath.Join(root, "dir", "missing", "deeper", "missing"),
			expected: filepath.Join(root, "dir"),
		},
		{
			name:     "path below a file",
			path:     filepath.Join(root, "dir", "file", "missing"),
			expected: filepath.Join(root, "dir"),
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, NearestExistingDir(s.path))
		})
	}
}
