package helpers

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// A diff that moves the function y from a.go to b.go, indenting it more
const diffMovingABlock = `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,8 +1,2 @@
 package a
-func x() int {
-	return x
-}
-func y() int {
-	return y
-}
 // end
diff --git a/b.go b/b.go
index 3333333..4444444 100644
--- a/b.go
+++ b/b.go
@@ -1,2 +1,5 @@
 package b
+	func y() int {
+		return y
+	}
 // end
`

func TestMatchingDiffLines(t *testing.T) {
	worktreePath := "/repo"
	added := func(path string, line int) types.DiffLineInfo {
		return types.DiffLineInfo{Path: filepath.Join(worktreePath, path), Type: types.DiffLineAdded, NewLine: line}
	}
	deleted := func(path string, line int) types.DiffLineInfo {
		return types.DiffLineInfo{Path: filepath.Join(worktreePath, path), Type: types.DiffLineDeleted, OldLine: line}
	}
	context := func(path string, line int) types.DiffLineInfo {
		return types.DiffLineInfo{Path: filepath.Join(worktreePath, path), Type: types.DiffLineContext, NewLine: line}
	}

	scenarios := []struct {
		name     string
		line     types.DiffLineInfo
		expected []string
	}{
		{
			name:     "the most similar line comes first",
			line:     added("b.go", 3),
			expected: []string{"a.go -6", "a.go -3"},
		},
		{
			name:     "of equally similar lines, the one with similar neighbors comes first",
			line:     added("b.go", 4),
			expected: []string{"a.go -7", "a.go -4"},
		},
		{
			name:     "a deleted line is matched with added lines",
			line:     deleted("a.go", 5),
			expected: []string{"b.go +2"},
		},
		{
			name:     "a context line has no matches",
			line:     context("a.go", 1),
			expected: []string{},
		},
		{
			name:     "a line that isn't in the diff has no matches",
			line:     added("c.go", 1),
			expected: []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			matches := matchingDiffLines(diffMovingABlock, worktreePath, s.line)
			assert.Equal(t, s.expected, lo.Map(matches, func(match types.DiffLineInfo, _ int) string {
				path, _ := filepath.Rel(worktreePath, match.Path)
				if match.Type == types.DiffLineDeleted {
					return fmt.Sprintf("%s -%d", path, match.OldLine)
				}
				return fmt.Sprintf("%s +%d", path, match.NewLine)
			}))
		})
	}
}

func TestLineToMatch(t *testing.T) {
	deletedLine := types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: 2}
	addedLine := types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 2}
	contextLine := types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 3}

	line, ok := lineToMatch([]types.DiffLineInfo{deletedLine, addedLine})
	assert.True(t, ok)
	assert.Equal(t, addedLine, line)

	line, ok = lineToMatch([]types.DiffLineInfo{deletedLine})
	assert.True(t, ok)
	assert.Equal(t, deletedLine, line)

	_, ok = lineToMatch([]types.DiffLineInfo{contextLine})
	assert.False(t, ok)
}
