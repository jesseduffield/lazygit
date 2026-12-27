package diff_renderer

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func renderColorWords(diff string) string {
	return makeReadable(renderWithNamedPalette(diff,
		Options{Width: 100, Layout: ColorWordsLayout, Tr: i18n.EnglishTranslationSet()}))
}

// linesInRecords returns the lines that the records of a rendering name. A deleted line is
// identified by its number in the old version, the others by the one in the new version.
func linesInRecords(rendering string) []string {
	records := regexp.MustCompile(`\{([acd]);(\d*);(\d*);`).FindAllStringSubmatch(rendering, -1)
	result := lo.Map(records, func(record []string, _ int) string {
		recordType, newLine, oldLine := record[1], record[2], record[3]
		return recordType + lo.Ternary(recordType == deletedRecord, oldLine, newLine)
	})
	slices.Sort(result)
	return slices.Compact(result)
}

func TestRenderColorWords(t *testing.T) {
	scenarios := []struct {
		name string
		// The lines of the diff, from the first hunk header on
		diff string
		// The rows after the hunk header
		expected string
	}{
		{
			name: "replaced word",
			diff: `@@ -1,3 +1,3 @@
 one
-the old text
+the new text
 three
`,
			expected: `{c;1;}one
{a;2;}the {d;2;2}<del>old</>{a;2;}<add>new</> text
{c;3;}three
`,
		},
		{
			name: "deleted word and added words",
			diff: `@@ -1,1 +1,1 @@
-one two three
+one three four five
`,
			expected: `{a;1;}one{d;1;1}<del> two</>{a;1;} three <add>four five</>
`,
		},
		{
			name: "line replaced by one that has nothing in common with it",
			diff: `@@ -1,1 +1,1 @@
-	one two
+	three
`,
			expected: `{d;1;1}<del>    one two</>»
{a;1;}<add>    three</>»
`,
		},
		{
			name: "changes within the text between spaces",
			diff: `@@ -1,3 +1,3 @@
-	list.selection.clear()
-	other.selection.clear()
-some old text
+	list.selection.drop()
+	other.selection.drop()
+some new text
`,
			expected: `{a;1;}    list.selection.{d;1;1}<del>clear</>{a;1;}<add>drop</>()
{a;2;}    other.selection.{d;2;2}<del>clear</>{a;2;}<add>drop</>()
{a;3;}some {d;3;3}<del>old</>{a;3;}<add>new</> text
`,
		},
		{
			name: "argument inserted before another one",
			diff: `@@ -1,1 +1,1 @@
-	head := read(dir, "HEAD")
+	head := read(self.cmd, dir, "HEAD")
`,
			expected: `{d;1;1}{a;1;}    head := read(<add>self.cmd,</> dir, "HEAD")
`,
		},
		{
			name: "same punctuation at the start and the end of a change",
			diff: `@@ -1,1 +1,1 @@
-	call(a, "x", text)
+	call(a, "some other thing", number+1)
`,
			expected: `{a;1;}    call(a, "{d;1;1}<del>x", text</>{a;1;}<add>some other thing", number+1</>)
`,
		},
		{
			name: "replaced operators",
			diff: `@@ -1,1 +1,1 @@
-if a == b && c <= d {
+if a != b && c < d {
`,
			expected: `{a;1;}if a {d;1;1}<del>==</>{a;1;}<add>!=</> b && c {d;1;1}<del><=</>{a;1;}<add><</> d {
`,
		},
		{
			name: "same words in lines that have nothing to do with each other",
			diff: `@@ -1,2 +1,2 @@
-	info, ok := self.firstLine()
-	return info.text
+	if len(self.lines()) > 0 {
+	return nil
`,
			expected: `{d;1;1}<del>    info, ok := self.firstLine()</>»
{a;1;}<add>    if len(self.lines()) > 0 {</>»
{a;2;}    return {d;2;2}<del>info.text</>{a;2;}<add>nil</>
`,
		},
		{
			name: "arguments spread over several lines",
			diff: `@@ -1,1 +1,5 @@
-	call(first, second.clear(), third)
+	call(
+		first,
+		second.drop(),
+		third,
+	)
`,
			expected: `{a;1;}    call(
{a;2;}        first,
{a;3;}        second.{d;3;1}<del>clear</>{a;3;}<add>drop</>(),
{a;4;}        third<add>,</>
{a;5;}    )
`,
		},
		{
			name: "whole lines deleted and added next to a changed one",
			diff: `@@ -1,4 +1,5 @@
-gone 1
-gone 2
-	some old text
-the end
+	some new text
+	added 1
+
+	added 2
+the end.
`,
			expected: `{d;1;1}<del>gone 1</>»
{d;1;2}<del>gone 2</>»
{a;1;}    some {d;1;3}<del>old</>{a;1;}<add>new</> text
{a;2;}<add>    added 1</>»
{a;3;}»
{a;4;}<add>    added 2</>»
{d;5;4}{a;5;}the end<add>.</>
`,
		},
		{
			name: "lines deleted at the end",
			diff: `@@ -1,3 +1,1 @@
-some text
-gone 1
-gone 2
+some more text
`,
			expected: `{d;1;1}{a;1;}some <add>more</> text
{d;2;2}<del>gone 1</>»
{d;2;3}<del>gone 2</>»
`,
		},
		{
			name: "end of a line replaced and the lines after it deleted",
			diff: `@@ -1,5 +1,2 @@
-one two
-
-gone 1
-gone 2
-three
+one TWO
+three
`,
			expected: `{a;1;}one {d;1;1}<del>two</>{a;1;}<add>TWO</>
{d;2;2}»
{d;2;3}<del>gone 1</>»
{d;2;4}<del>gone 2</>»
{d;2;5}{a;2;}three
`,
		},
		{
			name: "lines replaced and the start of the line after them changed",
			diff: `@@ -1,2 +1,4 @@
-gone
-	two three
+added 1
+
+added 2
+		2 three
`,
			expected: `{d;1;1}<del>gone</>»
{a;1;}<add>added 1</>»
{a;2;}»
{a;3;}<add>added 2</>»
{a;4;}        {d;4;2}<del>two</>{a;4;}<add>2</> three
`,
		},
		{
			name: "words deleted from the start of a line",
			diff: `@@ -1,3 +1,3 @@
-one 1
-	return two
-three
+one 2
+	two
+three
`,
			expected: `{a;1;}one {d;1;1}<del>1</>{a;1;}<add>2</>
{a;2;}    {d;2;2}<del>return </>{a;2;}two
{d;3;3}{a;3;}three
`,
		},
		{
			name: "deleted words from several lines",
			diff: `@@ -1,3 +1,1 @@
-one two
-three
-	four five
+one five
`,
			expected: `{a;1;}one{d;1;1}<del> two</>
{d;1;2}<del>three</>»
{d;1;3}    <del>four</>{a;1;} five
`,
		},
		{
			name: "text with different line breaks",
			diff: `@@ -1,3 +1,2 @@
-one two
-three four
-five
+one two three
+four and five
`,
			expected: `{d;1;1}{a;1;}one two three
{d;2;2}{d;2;3}{a;2;}four <add>and</> five
`,
		},
		{
			name: "indentation",
			diff: `@@ -1,3 +1,4 @@
-one
-	two
-three
+if (one)
+	one
+		two
+	three
`,
			expected: `{a;1;}<add>if (one)</>»
{d;2;1}{a;2;}    one
{d;3;2}{a;3;}        two
{d;4;3}{a;4;}    three
`,
		},
		{
			name: "blank lines",
			diff: `@@ -1,5 +1,5 @@
-
-one
-
-two
-
+  one
+
+
+two three
+
`,
			expected: `{d;1;1}{d;1;2}{a;1;}  one
{a;2;}
{a;3;}
{d;4;3}{d;4;4}{a;4;}two <add>three</>
{d;6;5}{a;5;}
`,
		},
		{
			name: "only blank lines",
			diff: `@@ -1,2 +1,1 @@
-
-
+	
`,
			expected: `{d;2;1}{d;2;2}{a;1;}    
`,
		},
		{
			name: "only deleted or only added lines",
			diff: `@@ -1,3 +1,3 @@
-one
 two
+three
+
 four
`,
			expected: `{d;1;1}<del>one</>»
{c;1;}two
{a;2;}<add>three</>»
{a;3;}»
{c;4;}four
`,
		},
		{
			name: "missing newline on the old side only",
			diff: `@@ -1 +1 @@
-one
\ No newline at end of file
+one
`,
			expected: `{d;1;1}{a;1;}one
`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			diff := "diff --git a/file b/file\n--- a/file\n+++ b/file\n" + s.diff
			rendering := renderColorWords(diff)

			_, rows, _ := strings.Cut(rendering, "<hunk>file@1</>\n\n")
			assert.Equal(t, s.expected, strings.ReplaceAll(rows, ";file}", "}"))

			// A line that no row names can't be staged
			assert.Equal(t, linesInRecords(renderWithRecords(diff)), linesInRecords(rendering))
		})
	}
}

func TestRenderColorWordsInCombinedDiff(t *testing.T) {
	diff := `diff --cc file
index 1111111,2222222..3333333
--- a/file
+++ b/file
@@@ -1,3 -1,3 +1,3 @@@
  a
- the text of ours
 -the text of theirs
++the text of both
  c
`
	assert.Equal(t, renderWithRecords(diff), renderColorWords(diff))
}

func TestRenderColorWordsWithLineNumbers(t *testing.T) {
	assert.Equal(t, `<file>file</> <rule>─</>

[9:<hunk>file@9</>]

<faint>   [9:8]    [9:9] </>¦a
<faint>   [10:9]   [10:10] </>¦b <del>c</><add>d</>
<faint>  [11:10]      </>¦<del>gone</>»
<faint>  [11:11]   [11:11] </>¦    reindented
<faint>       [12:12] </>¦<add>added</>»
<faint>  [13:12]   [13:13] </>¦f
`, renderWithLineNumbers(`diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -8,5 +9,5 @@
 a
-b c
-gone
-reindented
+b d
+	reindented
+added
 f
`, Options{Layout: ColorWordsLayout}))
}
