package filtering

import (
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

type Filtering struct {
	path string // the filename that gets passed to git log; relative to the worktree root if it is inside the worktree
	// The range of lines of the file at path that the commits are filtered
	// by, as lines of the file in HEAD at the time the filter was set; nil if
	// the commits are filtered by the whole file
	lines              *models.LineRange
	author             string // the author that gets passed to git log
	selectedCommitHash string // the commit that was selected before we entered filtering mode
	worktreePath       string
}

func New(path string, author string, worktreePath string) Filtering {
	m := Filtering{author: author, worktreePath: worktreePath}
	m.SetPath(path)
	return m
}

func (m *Filtering) Active() bool {
	return m.path != "" || m.author != ""
}

func (m *Filtering) Reset() {
	m.path = ""
	m.lines = nil
	m.author = ""
}

func (m *Filtering) SetPath(path string) {
	m.path = relativeToWorktree(path, m.worktreePath)
}

func (m *Filtering) GetPath() string {
	return m.path
}

// SetLines sets the range of lines of the file of the filter, or nil to filter
// by the whole file
func (m *Filtering) SetLines(lines *models.LineRange) {
	m.lines = lines
}

func (m *Filtering) GetLines() *models.LineRange {
	return m.lines
}

func (m *Filtering) SetAuthor(author string) {
	m.author = author
}

func (m *Filtering) GetAuthor() string {
	return m.author
}

func (m *Filtering) SetSelectedCommitHash(hash string) {
	m.selectedCommitHash = hash
}

func (m *Filtering) GetSelectedCommitHash() string {
	return m.selectedCommitHash
}

// If path is an absolute path inside the worktree, return it relative to the
// worktree root, the form that the file trees use. Otherwise return it
// unchanged; git log accepts it either way.
func relativeToWorktree(path string, worktreePath string) string {
	if !filepath.IsAbs(path) || worktreePath == "" {
		return path
	}

	if rel, ok := relativeIfInside(path, worktreePath); ok {
		return rel
	}

	// git reports the worktree path with symlinks resolved, so resolve them in
	// path too, in case it goes through one (such as /tmp on macOS). This fails
	// if the file doesn't exist any more.
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		if rel, ok := relativeIfInside(resolved, worktreePath); ok {
			return rel
		}
	}

	return path
}

func relativeIfInside(path string, dir string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}

	return rel, true
}
