package patch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const simpleDiff = `diff --git a/filename b/filename
index dcd3485..1ba5540 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-orange
+grape
 ...
 ...
 ...
`

const renameWithModificationDiff = `diff --git a/oldname b/newname
similarity index 62%
rename from oldname
rename to newname
index dcd3485..1ba5540 100644
--- a/oldname
+++ b/newname
@@ -1,5 +1,5 @@
 apple
-orange
+grape
 ...
 ...
 ...
`

const addNewlineToEndOfFile = `diff --git a/filename b/filename
index 80a73f1..e48a11c 100644
--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
\ No newline at end of file
+last line
`

const removeNewlinefromEndOfFile = `diff --git a/filename b/filename
index e48a11c..80a73f1 100644
--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
+last line
\ No newline at end of file
`

const twoHunks = `diff --git a/filename b/filename
index e48a11c..b2ab81b 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+orange
 ...
 ...
 ...
@@ -8,6 +8,8 @@ grape
 ...
 ...
 ...
+pear
+lemon
 ...
 ...
 ...
`

const twoHunksWithMoreAdditionsThanRemovals = `diff --git a/filename b/filename
index bac359d75..6e5b89f36 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,6 @@
 apple
-grape
+orange
+kiwi
 ...
 ...
 ...
@@ -8,6 +9,8 @@ grape
 ...
 ...
 ...
+pear
+lemon
 ...
 ...
 ...
`

const twoChangesInOneHunk = `diff --git a/filename b/filename
index 9320895..6d79956 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+kiwi
 orange
-pear
+banana
 lemon
`

// Two deletions with no line between them: they share a new-file line number
// (both sit at the same new-file position), so only their old-file line numbers
// tell them apart.
const consecutiveDeletions = `diff --git a/filename b/filename
index 9320895..6d79956 100644
--- a/filename
+++ b/filename
@@ -1,4 +1,2 @@
 apple
-grape
-pear
 lemon
`

const newFile = `diff --git a/newfile b/newfile
new file mode 100644
index 0000000..4e680cc
--- /dev/null
+++ b/newfile
@@ -0,0 +1,3 @@
+apple
+orange
+grape
`

const deletedFile = `diff --git a/newfile b/newfile
deleted file mode 100644
index 4e680cc1f..000000000
--- a/newfile
+++ /dev/null
@@ -1,3 +0,0 @@
-apple
-orange
-grape
`

const addNewlineToPreviouslyEmptyFile = `diff --git a/newfile b/newfile
index e69de29..c6568ea 100644
--- a/newfile
+++ b/newfile
@@ -0,0 +1 @@
+new line
\ No newline at end of file
`

const exampleHunk = `@@ -1,5 +1,5 @@
 apple
-grape
+orange
...
...
...
`

func TestTransform(t *testing.T) {
	type scenario struct {
		testName       string
		filename       string
		diffText       string
		firstLineIndex int
		lastLineIndex  int
		reverse        bool
		stripRename    bool
		expected       string
	}

	scenarios := []scenario{
		{
			testName:       "nothing selected",
			filename:       "filename",
			firstLineIndex: -1,
			lastLineIndex:  -1,
			diffText:       simpleDiff,
			expected:       "",
		},
		{
			testName:       "only context selected",
			filename:       "filename",
			firstLineIndex: 5,
			lastLineIndex:  5,
			diffText:       simpleDiff,
			expected:       "",
		},
		{
			testName:       "whole range selected",
			filename:       "filename",
			firstLineIndex: 0,
			lastLineIndex:  11,
			diffText:       simpleDiff,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-orange
+grape
 ...
 ...
 ...
`,
		},
		{
			testName:       "only removal selected",
			filename:       "filename",
			firstLineIndex: 6,
			lastLineIndex:  6,
			diffText:       simpleDiff,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,4 @@
 apple
-orange
 ...
 ...
 ...
`,
		},
		{
			testName:       "only addition selected",
			filename:       "filename",
			firstLineIndex: 7,
			lastLineIndex:  7,
			diffText:       simpleDiff,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,6 @@
 apple
+grape
 orange
 ...
 ...
 ...
`,
		},
		{
			testName:       "range that extends beyond diff bounds",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       simpleDiff,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-orange
+grape
 ...
 ...
 ...
`,
		},
		{
			testName:       "add newline to end of file",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       addNewlineToEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
\ No newline at end of file
+last line
`,
		},
		{
			testName:       "add newline to end of file, reversed",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			reverse:        true,
			diffText:       addNewlineToEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
\ No newline at end of file
+last line
`,
		},
		{
			testName:       "remove newline from end of file",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
+last line
\ No newline at end of file
`,
		},
		{
			testName:       "remove newline from end of file, reversed",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			reverse:        true,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,4 @@ grape
 ...
 ...
 ...
-last line
+last line
\ No newline at end of file
`,
		},
		{
			testName:       "remove newline from end of file, removal only",
			filename:       "filename",
			firstLineIndex: 8,
			lastLineIndex:  8,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,3 @@ grape
 ...
 ...
 ...
-last line
`,
		},
		{
			testName:       "remove newline from end of file, removal only, reversed",
			filename:       "filename",
			firstLineIndex: 8,
			lastLineIndex:  8,
			reverse:        true,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,5 +60,4 @@ grape
 ...
 ...
 ...
-last line
 last line
\ No newline at end of file
`,
		},
		{
			testName:       "remove newline from end of file, addition only",
			filename:       "filename",
			firstLineIndex: 9,
			lastLineIndex:  9,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,4 +60,5 @@ grape
 ...
 ...
 ...
+last line
 last line
\ No newline at end of file
`,
		},
		{
			testName:       "remove newline from end of file, addition only, reversed",
			filename:       "filename",
			firstLineIndex: 9,
			lastLineIndex:  9,
			reverse:        true,
			diffText:       removeNewlinefromEndOfFile,
			expected: `--- a/filename
+++ b/filename
@@ -60,3 +60,4 @@ grape
 ...
 ...
 ...
+last line
\ No newline at end of file
`,
		},
		{
			testName:       "staging two whole hunks",
			filename:       "filename",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       twoHunks,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+orange
 ...
 ...
 ...
@@ -8,6 +8,8 @@ grape
 ...
 ...
 ...
+pear
+lemon
 ...
 ...
 ...
`,
		},
		{
			testName:       "staging part of both hunks",
			filename:       "filename",
			firstLineIndex: 7,
			lastLineIndex:  15,
			diffText:       twoHunks,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,6 @@
 apple
+orange
 grape
 ...
 ...
 ...
@@ -8,6 +9,7 @@ grape
 ...
 ...
 ...
+pear
 ...
 ...
 ...
`,
		},
		{
			testName:       "adding a new file",
			filename:       "newfile",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       newFile,
			expected: `--- a/newfile
+++ b/newfile
@@ -0,0 +1,3 @@
+apple
+orange
+grape
`,
		},
		{
			testName:       "adding part of a new file",
			filename:       "newfile",
			firstLineIndex: 6,
			lastLineIndex:  7,
			diffText:       newFile,
			expected: `--- a/newfile
+++ b/newfile
@@ -0,0 +1,2 @@
+apple
+orange
`,
		},
		{
			testName:       "adding a new line to a previously empty file",
			filename:       "newfile",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       addNewlineToPreviouslyEmptyFile,
			expected: `--- a/newfile
+++ b/newfile
@@ -0,0 +1 @@
+new line
\ No newline at end of file
`,
		},
		{
			testName:       "adding a new line to a previously empty file, reversed",
			filename:       "newfile",
			firstLineIndex: -100,
			lastLineIndex:  100,
			diffText:       addNewlineToPreviouslyEmptyFile,
			reverse:        true,
			expected: `--- a/newfile
+++ b/newfile
@@ -0,0 +1 @@
+new line
\ No newline at end of file
`,
		},
		{
			testName:       "adding part of a hunk",
			filename:       "filename",
			firstLineIndex: 6,
			lastLineIndex:  7,
			reverse:        false,
			diffText:       twoChangesInOneHunk,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+kiwi
 orange
 pear
 lemon
`,
		},
		{
			testName:       "adding part of a hunk, reverse",
			filename:       "filename",
			firstLineIndex: 6,
			lastLineIndex:  7,
			reverse:        true,
			diffText:       twoChangesInOneHunk,
			expected: `--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+kiwi
 orange
 banana
 lemon
`,
		},
		{
			testName:       "renamed file, whole change selected, strips the rename so only the content change is applied",
			firstLineIndex: 9,
			lastLineIndex:  10,
			stripRename:    true,
			diffText:       renameWithModificationDiff,
			expected: `diff --git a/newname b/newname
index dcd3485..1ba5540 100644
--- a/newname
+++ b/newname
@@ -1,5 +1,5 @@
 apple
-orange
+grape
 ...
 ...
 ...
`,
		},
		{
			testName:       "renamed file, only removal selected, strips the rename",
			firstLineIndex: 9,
			lastLineIndex:  9,
			stripRename:    true,
			diffText:       renameWithModificationDiff,
			expected: `diff --git a/newname b/newname
index dcd3485..1ba5540 100644
--- a/newname
+++ b/newname
@@ -1,5 +1,4 @@
 apple
-orange
 ...
 ...
 ...
`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			lineIndices := ExpandRange(s.firstLineIndex, s.lastLineIndex)

			result := Parse(s.diffText).
				Transform(TransformOpts{
					Reverse:             s.reverse,
					FileNameOverride:    s.filename,
					StripRename:         s.stripRename,
					IncludedLineIndices: lineIndices,
				}).
				FormatPlain()

			assert.Equal(t, s.expected, result)
		})
	}
}

func TestParseAndFormatPlain(t *testing.T) {
	scenarios := []struct {
		testName string
		patchStr string
	}{
		{
			testName: "simpleDiff",
			patchStr: simpleDiff,
		},
		{
			testName: "addNewlineToEndOfFile",
			patchStr: addNewlineToEndOfFile,
		},
		{
			testName: "removeNewlinefromEndOfFile",
			patchStr: removeNewlinefromEndOfFile,
		},
		{
			testName: "twoHunks",
			patchStr: twoHunks,
		},
		{
			testName: "twoChangesInOneHunk",
			patchStr: twoChangesInOneHunk,
		},
		{
			testName: "newFile",
			patchStr: newFile,
		},
		{
			testName: "deletedFile",
			patchStr: deletedFile,
		},
		{
			testName: "addNewlineToPreviouslyEmptyFile",
			patchStr: addNewlineToPreviouslyEmptyFile,
		},
		{
			testName: "exampleHunk",
			patchStr: exampleHunk,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			// here we parse the patch, then format it, and ensure the result
			// matches the original patch. Note that unified diffs allow omitting
			// the new length in a hunk header if the value is 1, and currently we always
			// omit the new length in such cases.
			patch := Parse(s.patchStr)
			result := formatPlain(patch)
			assert.Equal(t, s.patchStr, result)
		})
	}
}

// Git shows a file with merge conflicts as a combined diff, which compares it to
// both sides of the conflicts.
func TestParseCombinedDiff(t *testing.T) {
	const combinedDiff = `diff --cc filename
index 59069c1,4d385fd..0000000
--- a/filename
+++ b/filename
@@@ -1,2 -1,2 +1,6 @@@
  apple
++<<<<<<< HEAD
 +orange
++=======
+ grape
++>>>>>>> branch
`

	assert.False(t, Parse(combinedDiff).ContainsChanges())
}

func TestLineNumberOfLine(t *testing.T) {
	type scenario struct {
		testName  string
		patchStr  string
		indexes   []int
		expecteds []int
	}

	scenarios := []scenario{
		{
			testName: "twoHunks",
			patchStr: twoHunks,
			// this is really more of a characteristic test than anything.
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 1000},
			expecteds: []int{1, 1, 1, 1, 1, 1, 2, 2, 3, 4, 5, 8, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15},
		},
		{
			testName:  "twoHunksWithMoreAdditionsThanRemovals",
			patchStr:  twoHunksWithMoreAdditionsThanRemovals,
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 1000},
			expecteds: []int{1, 1, 1, 1, 1, 1, 2, 2, 3, 4, 5, 6, 9, 9, 10, 11, 12, 13, 14, 15, 16, 16, 16, 16, 16, 16},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			for i, idx := range s.indexes {
				patch := Parse(s.patchStr)
				result := patch.LineNumberOfLine(idx)
				assert.Equal(t, s.expecteds[i], result)
			}
		})
	}
}

func TestIsWellFormed(t *testing.T) {
	// The body of a diff as rendered with the +/- markers moved out of the text
	// and into a gutter: every body line now reads as context, so the lengths no
	// longer match the header.
	const gutterMangled = `diff --git a/filename b/filename
index 9320895..6d79956 100644
--- a/filename
+++ b/filename
@@ -1,4 +1,2 @@
 apple
 grape
 pear
 lemon
`

	scenarios := []struct {
		testName string
		patchStr string
		expected bool
	}{
		{"simpleDiff", simpleDiff, true},
		{"renameWithModificationDiff", renameWithModificationDiff, true},
		{"addNewlineToEndOfFile", addNewlineToEndOfFile, true},
		{"twoHunks", twoHunks, true},
		{"consecutiveDeletions", consecutiveDeletions, true},
		{"newFile", newFile, true},
		{"deletedFile", deletedFile, true},
		{"addNewlineToPreviouslyEmptyFile", addNewlineToPreviouslyEmptyFile, true},
		{"exampleHunk", exampleHunk, true},
		{"gutterMangled", gutterMangled, false},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			assert.Equal(t, s.expected, Parse(s.patchStr).IsWellFormed())
		})
	}
}

func TestIsWellFormedSoFar(t *testing.T) {
	// A diff read only as far as the middle of its second hunk.
	const cutShort = `diff --git a/filename b/filename
index e48a11c..b2ab81b 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
+orange
 ...
 ...
 ...
@@ -8,6 +8,8 @@ grape
 ...
 ...
`

	// The same diff cut short in its first hunk, so that the second is missing
	// entirely rather than short.
	const cutShortInTheFirstHunk = `diff --git a/filename b/filename
index e48a11c..b2ab81b 100644
--- a/filename
+++ b/filename
@@ -1,5 +1,5 @@
 apple
-grape
`

	// A rendering with the +/- markers moved into a gutter, cut short: reading the
	// changes as context makes the hunk longer than its header declares, not shorter,
	// so it doesn't pass for a diff we only have the beginning of.
	const gutterMangledAndCutShort = `diff --git a/filename b/filename
index 9320895..6d79956 100644
--- a/filename
+++ b/filename
@@ -1,4 +1,2 @@
 apple
 grape
 pear
 lemon
 melon
`

	scenarios := []struct {
		testName string
		patchStr string
		expected bool
	}{
		{"simpleDiff", simpleDiff, true},
		{"twoHunks", twoHunks, true},
		{"cutShort", cutShort, true},
		{"cutShortInTheFirstHunk", cutShortInTheFirstHunk, true},
		{"gutterMangledAndCutShort", gutterMangledAndCutShort, false},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			assert.Equal(t, s.expected, Parse(s.patchStr).IsWellFormedSoFar())
		})
	}
}

func TestOldLineNumberOfLine(t *testing.T) {
	type scenario struct {
		testName  string
		patchStr  string
		indexes   []int
		expecteds []int
	}

	scenarios := []scenario{
		{
			testName:  "twoChangesInOneHunk",
			patchStr:  twoChangesInOneHunk,
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 1000},
			expecteds: []int{1, 1, 1, 1, 1, 1, 2, 3, 3, 4, 5, 5, 5},
		},
		{
			testName:  "consecutiveDeletions",
			patchStr:  consecutiveDeletions,
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 1000},
			expecteds: []int{1, 1, 1, 1, 1, 1, 2, 3, 4, 4},
		},
		{
			testName:  "renameWithModificationDiff",
			patchStr:  renameWithModificationDiff,
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 1000},
			expecteds: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 3, 3, 4, 5, 5},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			for i, idx := range s.indexes {
				patch := Parse(s.patchStr)
				result := patch.OldLineNumberOfLine(idx)
				assert.Equal(t, s.expecteds[i], result)
			}
		})
	}
}

func TestLineNumbersOfLines(t *testing.T) {
	scenarios := []struct {
		testName string
		patchStr string
	}{
		{"simpleDiff", simpleDiff},
		{"twoHunks", twoHunks},
		{"twoHunksWithMoreAdditionsThanRemovals", twoHunksWithMoreAdditionsThanRemovals},
		{"twoChangesInOneHunk", twoChangesInOneHunk},
		{"consecutiveDeletions", consecutiveDeletions},
		{"renameWithModificationDiff", renameWithModificationDiff},
		{"addNewlineToEndOfFile", addNewlineToEndOfFile},
		{"newFile", newFile},
		{"deletedFile", deletedFile},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			patch := Parse(s.patchStr)
			newLineNumbers, oldLineNumbers := patch.LineNumbersOfLines()

			assert.Len(t, newLineNumbers, patch.LineCount())
			assert.Len(t, oldLineNumbers, patch.LineCount())
			for idx := range patch.LineCount() {
				assert.Equal(t, patch.LineNumberOfLine(idx), newLineNumbers[idx], "new line number of line %d", idx)
				assert.Equal(t, patch.OldLineNumberOfLine(idx), oldLineNumbers[idx], "old line number of line %d", idx)
			}
		})
	}
}

func TestGetNextStageableLineIndex(t *testing.T) {
	type scenario struct {
		testName  string
		patchStr  string
		indexes   []int
		expecteds []int
	}

	scenarios := []scenario{
		{
			testName:  "twoHunks",
			patchStr:  twoHunks,
			indexes:   []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 1000},
			expecteds: []int{6, 6, 6, 6, 6, 6, 6, 7, 15, 15, 15, 15, 15, 15, 15, 15, 16, 16, 16, 16, 16, 16, 16, 16, 16},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			for i, idx := range s.indexes {
				patch := Parse(s.patchStr)
				result := patch.GetNextChangeIdx(idx)
				assert.Equal(t, s.expecteds[i], result)
			}
		})
	}
}

func TestAdjustLineNumber(t *testing.T) {
	type scenario struct {
		oldLineNumbers  []int
		expectedResults []int
	}
	scenarios := []scenario{
		{
			oldLineNumbers:  []int{1, 2, 3, 4, 5, 6, 7},
			expectedResults: []int{1, 2, 2, 3, 4, 7, 8},
		},
	}

	// The following diff was generated from old.txt:
	//   1
	//   2a
	//   2b
	//   3
	//   4
	//   7
	//   8
	// against new.txt:
	//   1
	//   2
	//   3
	//   4
	//   5
	//   6
	//   7
	//   8

	// This test setup makes the test easy to understand, because the resulting
	// adjusted line numbers are the same as the content of the lines in new.txt.

	diff := `--- old.txt	2024-12-16 18:04:29
+++ new.txt	2024-12-16 18:04:27
@@ -2,2 +2 @@
-2a
-2b
+2
@@ -5,0 +5,2 @@
+5
+6
`

	patch := Parse(diff)

	for _, s := range scenarios {
		t.Run("TestAdjustLineNumber", func(t *testing.T) {
			for idx, oldLineNumber := range s.oldLineNumbers {
				result := patch.AdjustLineNumber(oldLineNumber)
				assert.Equal(t, s.expectedResults[idx], result)
			}
		})
	}
}

func TestOldLineNumber(t *testing.T) {
	scenarios := []struct {
		name       string
		hunks      string
		newLine    int
		expected   int
		expectedOk bool
	}{
		{
			name:       "no hunks",
			hunks:      "",
			newLine:    7,
			expected:   7,
			expectedOk: true,
		},
		{
			name:       "line before the only hunk",
			hunks:      "@@ -10,2 +10,5 @@",
			newLine:    9,
			expected:   9,
			expectedOk: true,
		},
		{
			name:       "line after a modification that adds lines",
			hunks:      "@@ -10,2 +10,5 @@",
			newLine:    15,
			expected:   12,
			expectedOk: true,
		},
		{
			name:       "line after a modification of a single line",
			hunks:      "@@ -3 +3 @@ func main() {",
			newLine:    4,
			expected:   4,
			expectedOk: true,
		},
		{
			name:       "line right after an insertion",
			hunks:      "@@ -5,0 +6,2 @@",
			newLine:    8,
			expected:   6,
			expectedOk: true,
		},
		{
			name:       "line right before an insertion",
			hunks:      "@@ -5,0 +6,2 @@",
			newLine:    5,
			expected:   5,
			expectedOk: true,
		},
		{
			name:       "line right after a deletion",
			hunks:      "@@ -6,2 +5,0 @@",
			newLine:    6,
			expected:   8,
			expectedOk: true,
		},
		{
			name:       "line right before a deletion",
			hunks:      "@@ -6,2 +5,0 @@",
			newLine:    5,
			expected:   5,
			expectedOk: true,
		},
		{
			name:       "insertion at the start of the file",
			hunks:      "@@ -0,0 +1,3 @@",
			newLine:    4,
			expected:   1,
			expectedOk: true,
		},
		{
			name:       "line between hunks",
			hunks:      "@@ -2,0 +3,4 @@\n@@ -20,3 +24 @@",
			newLine:    10,
			expected:   6,
			expectedOk: true,
		},
		{
			name:       "modified line",
			hunks:      "@@ -2,0 +3,4 @@\n@@ -20 +24 @@",
			newLine:    24,
			expected:   20,
			expectedOk: true,
		},
		{
			name:       "line of a change that replaces fewer lines",
			hunks:      "@@ -10,2 +10,5 @@",
			newLine:    13,
			expected:   11,
			expectedOk: true,
		},
		{
			name:       "added line",
			hunks:      "@@ -2,0 +3,4 @@",
			newLine:    4,
			expectedOk: false,
		},
		{
			name:       "line after several hunks",
			hunks:      "@@ -2,0 +3,4 @@\n@@ -20,3 +24 @@",
			newLine:    30,
			expected:   28,
			expectedOk: true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			oldLine, ok := Parse(s.hunks).OldLineNumber(s.newLine)
			assert.Equal(t, s.expectedOk, ok)
			if s.expectedOk {
				assert.Equal(t, s.expected, oldLine)
			}
		})
	}
}

func TestOldLinesOfLine(t *testing.T) {
	// Adds new line 4 after old line 3; replaces old lines 10-12 with new lines
	// 11-13, in another order; replaces old lines 20-22 with new line 21; and
	// deletes old lines 30-31
	const hunks = `@@ -3,0 +4 @@
+added
@@ -10,3 +11,3 @@
-	alpha := 1
-	beta := 2
-	gamma := 3
+	gamma := 3 // three
+	alpha := 1 // one
+	beta := 2 // two
@@ -20,3 +21 @@
-	if itemId == "" {
-		return nil
-	}
+	itemIds = lo.Compact(itemIds)
@@ -30,2 +28,0 @@
-gone
-gone too
`

	scenarios := []struct {
		name     string
		newLine  int
		expected []int
	}{
		{
			name:     "line before all hunks",
			newLine:  2,
			expected: []int{2},
		},
		{
			name:     "added line",
			newLine:  4,
			expected: []int{},
		},
		{
			name:     "line between hunks",
			newLine:  8,
			expected: []int{7},
		},
		{
			name:     "changed line whose replaced line is elsewhere in the change",
			newLine:  11,
			expected: []int{12},
		},
		{
			name:     "another changed line of the same change",
			newLine:  12,
			expected: []int{10},
		},
		{
			name:     "changed line that is similar to none of the lines that it replaces",
			newLine:  21,
			expected: []int{20, 21, 22},
		},
		{
			name:     "line after a deletion",
			newLine:  29,
			expected: []int{32},
		},
	}

	patch := Parse(hunks)
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, patch.OldLinesOfLine(s.newLine))
		})
	}
}

func TestOldLineRange(t *testing.T) {
	// Adds new lines 4-5 after old line 3, replaces old lines 10-14 with new
	// lines 12-13, and old lines 20-21 with new lines 19-22
	const hunks = "@@ -3,0 +4,2 @@\n@@ -10,5 +12,2 @@\n@@ -20,2 +19,4 @@"

	scenarios := []struct {
		name          string
		hunks         string
		newStart      int
		newEnd        int
		expectedStart int
		expectedEnd   int
		expectedOk    bool
	}{
		{
			name:          "no hunks",
			hunks:         "",
			newStart:      5,
			newEnd:        7,
			expectedStart: 5,
			expectedEnd:   7,
			expectedOk:    true,
		},
		{
			name:          "unchanged lines",
			hunks:         hunks,
			newStart:      6,
			newEnd:        11,
			expectedStart: 4,
			expectedEnd:   9,
			expectedOk:    true,
		},
		{
			name:          "range that starts with added lines",
			hunks:         hunks,
			newStart:      4,
			newEnd:        8,
			expectedStart: 4,
			expectedEnd:   6,
			expectedOk:    true,
		},
		{
			name:          "range that ends with added lines",
			hunks:         hunks,
			newStart:      1,
			newEnd:        5,
			expectedStart: 1,
			expectedEnd:   3,
			expectedOk:    true,
		},
		{
			name:       "only added lines",
			hunks:      hunks,
			newStart:   4,
			newEnd:     5,
			expectedOk: false,
		},
		{
			name:          "range that ends with a change that replaces more lines",
			hunks:         hunks,
			newStart:      6,
			newEnd:        13,
			expectedStart: 4,
			expectedEnd:   14,
			expectedOk:    true,
		},
		{
			name:          "range that ends in the middle of a change",
			hunks:         hunks,
			newStart:      6,
			newEnd:        12,
			expectedStart: 4,
			expectedEnd:   10,
			expectedOk:    true,
		},
		{
			name:          "range that starts in the middle of a change",
			hunks:         hunks,
			newStart:      13,
			newEnd:        16,
			expectedStart: 11,
			expectedEnd:   17,
			expectedOk:    true,
		},
		{
			name:          "range that ends with a change that replaces fewer lines",
			hunks:         hunks,
			newStart:      15,
			newEnd:        22,
			expectedStart: 16,
			expectedEnd:   21,
			expectedOk:    true,
		},
		{
			name:       "new file",
			hunks:      "@@ -0,0 +1,3 @@",
			newStart:   1,
			newEnd:     3,
			expectedOk: false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			oldStart, oldEnd, ok := Parse(s.hunks).OldLineRange(s.newStart, s.newEnd)
			assert.Equal(t, s.expectedOk, ok)
			if s.expectedOk {
				assert.Equal(t, s.expectedStart, oldStart)
				assert.Equal(t, s.expectedEnd, oldEnd)
			}
		})
	}
}

func TestChangesLine(t *testing.T) {
	// Adds new lines 3-6 after old line 2, and replaces old line 20 with new
	// line 24
	p := Parse("@@ -2,0 +3,4 @@\n@@ -20 +24 @@")
	assert.False(t, p.ChangesLine(2))
	assert.True(t, p.ChangesLine(3))
	assert.True(t, p.ChangesLine(6))
	assert.False(t, p.ChangesLine(7))
	assert.True(t, p.ChangesLine(24))
	assert.False(t, p.ChangesLine(25))
}

func TestLinesDeletedAfter(t *testing.T) {
	// Deletes old lines 1-2 at the start of the file, old lines 6-8 after new
	// line 3, and replaces old line 20 with new line 15
	p := Parse("@@ -1,2 +0,0 @@\n@@ -6,3 +3,0 @@\n@@ -20 +15 @@")
	assert.Equal(t, []int{1, 2}, p.LinesDeletedAfter(0))
	assert.Equal(t, []int{6, 7, 8}, p.LinesDeletedAfter(3))
	assert.Empty(t, p.LinesDeletedAfter(4))
	assert.Empty(t, p.LinesDeletedAfter(14))
	assert.Empty(t, p.LinesDeletedAfter(15))
}

func TestParseInvalidHunkHeader(t *testing.T) {
	diff := "diff --git a/file.txt b/file.txt\n@@ invalid hunk header\n"
	assert.NotPanics(t, func() {
		p := Parse(diff)
		assert.Empty(t, p.hunks)
		assert.Equal(t, []string{"diff --git a/file.txt b/file.txt", "@@ invalid hunk header"}, p.header)
	})
}
