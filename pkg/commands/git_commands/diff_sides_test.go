package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

func TestOldPathOf(t *testing.T) {
	scenarios := []struct {
		name         string
		diff         DiffSides
		path         string
		expectedArgs []string
		output       string
		expected     string
	}{
		{
			name: "renamed file",
			diff: DiffBetweenRevisions("abc^", "abc"),
			path: "new.txt",
			expectedArgs: []string{
				"diff", "--no-ext-diff", "--name-status", "-z", "--find-renames=50%", "--diff-filter=R", "abc^", "abc",
			},
			output:   "R087\x00other-old.txt\x00other-new.txt\x00R100\x00old.txt\x00new.txt\x00",
			expected: "old.txt",
		},
		{
			name: "file that wasn't renamed",
			diff: DiffOfStagedChanges(),
			path: "file.txt",
			expectedArgs: []string{
				"diff", "--no-ext-diff", "--name-status", "-z", "--find-renames=50%", "--diff-filter=R", "--cached",
			},
			output:   "R100\x00old.txt\x00new.txt\x00",
			expected: "file.txt",
		},
		{
			name: "unstaged changes",
			diff: DiffOfUnstagedChanges(),
			path: "file.txt",
			expectedArgs: []string{
				"diff", "--no-ext-diff", "--name-status", "-z", "--find-renames=50%", "--diff-filter=R",
			},
			output:   "",
			expected: "file.txt",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			runner := oscommands.NewFakeRunner(t).ExpectGitArgs(s.expectedArgs, s.output, nil)
			instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

			oldPath, err := instance.OldPathOf(s.diff, s.path)
			assert.NoError(t, err)
			assert.Equal(t, s.expected, oldPath)
			runner.CheckForMissingCalls()
		})
	}
}

func TestChangedLines(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "--ignore-all-space", "--find-renames=50%",
			"abc^", "abc", "--", "old.txt", "new.txt",
		}, "diff --git a/old.txt b/new.txt\n--- a/old.txt\n+++ b/new.txt\n@@ -3,0 +4,2 @@\n+one\n+two\n", nil).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "--find-renames=50%", "--", "file.txt",
		}, "", nil)
	instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

	changes, err := instance.ChangedLines(DiffBetweenRevisions("abc^", "abc"), "old.txt", "new.txt", true)
	assert.NoError(t, err)
	oldLine, ok := changes.OldLineNumber(10)
	assert.True(t, ok)
	assert.Equal(t, 8, oldLine)

	changes, err = instance.ChangedLines(DiffOfUnstagedChanges(), "file.txt", "file.txt", false)
	assert.NoError(t, err)
	oldLine, ok = changes.OldLineNumber(10)
	assert.True(t, ok)
	assert.Equal(t, 10, oldLine)

	runner.CheckForMissingCalls()
}

func TestOldLinesOfLines(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "--find-renames=50%",
			"HEAD", "--", "file.txt",
		}, "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -3,0 +4,2 @@\n+one\n+two\n", nil).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "--find-renames=50%",
			"HEAD", "--", "file.txt",
		}, "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -3,0 +4,2 @@\n+one\n+two\n", nil)
	instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

	oldLines, ok, err := instance.OldLinesOfLines(DiffOfUncommittedChanges(), "file.txt", "file.txt", models.LineRange{Start: 5, End: 10})
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, models.LineRange{Start: 4, End: 8}, oldLines)

	_, ok, err = instance.OldLinesOfLines(DiffOfUncommittedChanges(), "file.txt", "file.txt", models.LineRange{Start: 4, End: 5})
	assert.NoError(t, err)
	assert.False(t, ok)

	runner.CheckForMissingCalls()
}

func TestChangedLinesOfConflictSide(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "-2", "--", "file.txt",
		}, "* Unmerged path file.txt\ndiff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -2,0 +3 @@\n+<<<<<<< HEAD\n@@ -3,0 +5,4 @@\n+=======\n+theirs\n+>>>>>>> branch\n", nil)
	instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

	changes, err := instance.ChangedLinesOfConflictSide(2, "file.txt")
	assert.NoError(t, err)
	oldLine, ok := changes.OldLineNumber(4)
	assert.True(t, ok)
	assert.Equal(t, 3, oldLine)

	runner.CheckForMissingCalls()
}

func TestChangedLinesBetweenStages(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", ":1:file.txt", ":3:file.txt",
		}, "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -3,3 +2,0 @@\n-a\n-b\n-c\n", nil)
	instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

	changes, err := instance.ChangedLinesBetweenStages("file.txt", 1, 3)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 4, 5}, changes.LinesDeletedAfter(2))

	runner.CheckForMissingCalls()
}
