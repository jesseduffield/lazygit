package filtering

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetPath(t *testing.T) {
	tmpDir := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "repo", "dir"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(tmpDir, "repo", "dir", "file"), nil, 0o644))
	assert.NoError(t, os.Mkdir(filepath.Join(tmpDir, "other"), 0o755))

	// Like git, we get the worktree path with symlinks resolved
	worktreePath, err := filepath.EvalSymlinks(filepath.Join(tmpDir, "repo"))
	assert.NoError(t, err)

	linkPath := filepath.Join(tmpDir, "link")
	hasSymlink := os.Symlink(worktreePath, linkPath) == nil

	scenarios := []struct {
		name         string
		path         string
		worktreePath string
		needsSymlink bool
		expected     string
	}{
		{
			name:         "relative path",
			path:         filepath.Join("dir", "file"),
			worktreePath: worktreePath,
			expected:     filepath.Join("dir", "file"),
		},
		{
			name:         "absolute path inside the worktree",
			path:         filepath.Join(worktreePath, "dir", "file"),
			worktreePath: worktreePath,
			expected:     filepath.Join("dir", "file"),
		},
		{
			name:         "absolute path of a file that doesn't exist",
			path:         filepath.Join(worktreePath, "dir", "deleted"),
			worktreePath: worktreePath,
			expected:     filepath.Join("dir", "deleted"),
		},
		{
			name:         "absolute path outside the worktree",
			path:         filepath.Join(tmpDir, "other"),
			worktreePath: worktreePath,
			expected:     filepath.Join(tmpDir, "other"),
		},
		{
			name:         "absolute path through a symlink",
			path:         filepath.Join(linkPath, "dir", "file"),
			worktreePath: worktreePath,
			needsSymlink: true,
			expected:     filepath.Join("dir", "file"),
		},
		{
			name:         "absolute path through a symlink to a file that doesn't exist",
			path:         filepath.Join(linkPath, "dir", "deleted"),
			worktreePath: worktreePath,
			needsSymlink: true,
			expected:     filepath.Join(linkPath, "dir", "deleted"),
		},
		{
			name:         "no worktree path",
			path:         filepath.Join(worktreePath, "dir", "file"),
			worktreePath: "",
			expected:     filepath.Join(worktreePath, "dir", "file"),
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			if s.needsSymlink && !hasSymlink {
				t.Skip("can't create symlinks on this system")
			}

			filtering := New("", "", s.worktreePath)
			filtering.SetPath(s.path)
			assert.Equal(t, s.expected, filtering.GetPath())
		})
	}
}
