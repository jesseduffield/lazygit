package git_commands

import (
	"errors"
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

func TestPathOfConflictSide(t *testing.T) {
	const blob = "0ff3bbb9c8bba2291654cd64067fa417ff54c508"
	const otherBlob = "2db06404f0a1c0ad4d2f5c0f1b1a6d6f0b7a2c33"

	scenarios := []struct {
		name     string
		runner   func(*oscommands.FakeCmdObjRunner)
		expected string
	}{
		{
			name: "same path in the commit",
			runner: func(runner *oscommands.FakeCmdObjRunner) {
				runner.ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "abc:new.txt"}, blob+"\n", nil)
			},
			expected: "new.txt",
		},
		{
			name: "file has another path in the commit",
			runner: func(runner *oscommands.FakeCmdObjRunner) {
				runner.
					ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "abc:new.txt"}, "", errors.New("exit status 1")).
					ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--full-tree", "abc"},
						"100644 blob "+otherBlob+"\tother.txt\x00100644 blob "+blob+"\told name.txt\x00", nil)
			},
			expected: "old name.txt",
		},
		{
			name: "commit has another file at the path",
			runner: func(runner *oscommands.FakeCmdObjRunner) {
				runner.
					ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "abc:new.txt"}, otherBlob+"\n", nil).
					ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--full-tree", "abc"},
						"100644 blob "+otherBlob+"\tnew.txt\x00100644 blob "+blob+"\told.txt\x00", nil)
			},
			expected: "old.txt",
		},
		{
			name: "commit doesn't have the version of the file",
			runner: func(runner *oscommands.FakeCmdObjRunner) {
				runner.
					ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "abc:new.txt"}, otherBlob+"\n", nil).
					ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--full-tree", "abc"},
						"100644 blob "+otherBlob+"\tnew.txt\x00", nil)
			},
			expected: "new.txt",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			runner := oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", ":3:new.txt"}, blob+"\n", nil)
			s.runner(runner)
			instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

			path, err := instance.PathOfConflictSide(3, "new.txt", "abc")
			assert.NoError(t, err)
			assert.Equal(t, s.expected, path)
			runner.CheckForMissingCalls()
		})
	}
}

func TestChangedLinesOfConflictSide(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"diff", "--no-ext-diff", "--no-color", "--unified=0", "--ignore-all-space", "-2", "--", "file.txt",
		}, "* Unmerged path file.txt\ndiff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -2,0 +3 @@\n+<<<<<<< HEAD\n@@ -3,0 +5,4 @@\n+=======\n+theirs\n+>>>>>>> branch\n", nil)
	instance := NewDiffCommands(buildGitCommon(commonDeps{runner: runner}))

	changes, err := instance.ChangedLinesOfConflictSide(2, "file.txt", true)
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
