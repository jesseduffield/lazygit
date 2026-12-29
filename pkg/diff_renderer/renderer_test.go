package diff_renderer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gittest"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// namedPalette has the names of the styles in place of escape sequences, so that
// they can be read in the expected output of the tests. The parentheses tell them
// apart from the text that follows.
var namedPalette = palette{
	deleted:            changeStyles{normal: named("(del)"), emphasized: named("(DEL)"), moved: named("(moved-from)"), movedAlternative: named("(moved-from-2)")},
	added:              changeStyles{normal: named("(add)"), emphasized: named("(ADD)"), moved: named("(moved-to)"), movedAlternative: named("(moved-to-2)")},
	whitespaceError:    named("(error)"),
	faint:              named("(faint)"),
	fileHeader:         named("(file)"),
	fileHeaderNote:     named("(file-note)"),
	fileHeaderRule:     named("(rule)"),
	hunkHeader:         named("(hunk)"),
	hunkHeaderNote:     named("(hunk-note)"),
	conflictHeader:     named("(conflict)"),
	conflictHeaderNote: named("(conflict-note)"),
	conflictEnd:        named("(conflict-end)"),
}

func named(name string) style {
	return style{text: name}
}

// render renders a diff, and makes the escape sequences of the result readable.
// Text with a style is shown as <style>text</>, and » says that the background
// goes on to the edge of the view. Rules are shortened to a single character. Records
// and links are left out.
func render(diff string) string {
	return withoutRecords(renderWithRecords(diff))
}

func withoutRecords(output string) string {
	return regexp.MustCompile(`\{.*?\}`).ReplaceAllString(output, "")
}

// renderWithRecords is like render, but it has the OSC 1717 records as {type;new;old;path}
func renderWithRecords(diff string) string {
	return makeReadable(renderWithNamedPalette(diff, Options{Width: 100, Tr: i18n.EnglishTranslationSet()}))
}

// renderWithLineNumbers is like render, but it has the line numbers. A link that opens
// the editor at a certain line is shown as [line:text], and ¦ is where the line
// continues if it wraps.
func renderWithLineNumbers(diff string) string {
	result := renderWithNamedPalette(diff, Options{Width: 100, LineNumbers: true, Tr: i18n.EnglishTranslationSet()})
	result = regexp.MustCompile(`\x1b\]8;;lazygit-edit://file:(\d+)\x1b\\(.*?)\x1b\]8;;\x1b\\`).ReplaceAllString(result, "[$1:$2]")
	return withoutRecords(makeReadable(result))
}

// renderAsPlainText leaves out all styles, records and links
func renderAsPlainText(diff string, options Options) string {
	options.Width = 20
	options.Tr = i18n.EnglishTranslationSet()
	output, err := io.ReadAll(NewReader(strings.NewReader(diff), options))
	if err != nil {
		panic(err)
	}
	return regexp.MustCompile(`\x1b\[[\d;]*[mK]|\x1b\].*?\x1b\\`).ReplaceAllString(string(output), "")
}

func renderWithNamedPalette(diff string, options Options) string {
	reader := NewReader(strings.NewReader(diff), options)
	reader.renderer.palette = namedPalette
	output, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}
	return string(output)
}

func makeReadable(output string) string {
	for _, replacement := range []struct{ pattern, with string }{
		{`\x1b\]1717;1;(.*?)\x1b\\`, "{$1}"},
		{`\x1b\]8;;.*?\x1b\\`, ""},
		{regexp.QuoteMeta(gocui.WrapIndentMark), "¦"},
		{`\x1b\[(?:\([\w-]+\);?)+m\x1b\[K\x1b\[0m`, "»"},
		{`\x1b\[0m`, "</>"},
		{`─+`, "─"},
		{`\x1b\[\(([\w-]+)\)m`, "<$1>"},
		{`\x1b\[\(([\w-]+)\);\(([\w-]+)\)m`, "<$1;$2>"},
	} {
		output = regexp.MustCompile(replacement.pattern).ReplaceAllString(output, replacement.with)
	}
	return output
}

func TestBlankChangedLinesAreVisibleWithoutBackground(t *testing.T) {
	scenarios := []struct {
		name     string
		diff     string
		expected []string
	}{
		{
			name: "changed file",
			diff: `diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -1,3 +1,4 @@
 one
-old
+
+new
 two
`,
			expected: []string{
				"file ───────────────",
				"",
				"file@1",
				"",
				" one",
				"-old",
				"+",
				"+new",
				" two",
				"",
			},
		},
		{
			name: "conflict with the common ancestor",
			diff: `diff --cc file
index 1111111,2222222..0000000
--- a/file
+++ b/file
@@@ -1,3 -1,2 +1,10 @@@
++<<<<<<< HEAD
 +same
 +
 +ours
++||||||| 1234567
++same
++=======
+ theirs
++>>>>>>> other
  two
`,
			expected: []string{
				"file ───────────────",
				"",
				"file@1",
				"",
				" Current changes: HEAD",
				"  same",
				"+ ",
				"+ ours",
				" Incoming changes: other",
				"- same",
				"+ theirs",
				"────────────────────",
				"  two",
				"",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			for _, options := range []Options{
				{Colors: 8},
				{Colors: 256, CustomColors: config.DiffColorsConfig{Scheme: "coloredText"}},
				{Colors: 1 << 24, CustomColors: config.DiffColorsConfig{Scheme: "coloredText"}},
			} {
				output := renderAsPlainText(s.diff, options)
				assert.Equal(t, s.expected, strings.Split(output, "\n"))
			}
		})
	}
}

func TestRenderFiles(t *testing.T) {
	scenarios := []struct {
		name     string
		diff     string
		expected string
	}{
		{
			name: "changed file",
			diff: `diff --git a/file.go b/file.go
index 1111111..2222222 100644
--- a/file.go
+++ b/file.go
@@ -10,4 +10,4 @@ func main() {
 one
-the old text
+the new text
 three

@@ -30 +30,2 @@
-same
+same
+added
`,
			expected: `<file>file.go</> <rule>─</>

<hunk>file.go@10</><hunk-note>: func main() {</>

one
<del>the </><DEL>old</><del> text</>»
<add>the </><ADD>new</><add> text</>»
three


<hunk>file.go@30</>

<del>same</>»
<add>same</>»
<add>added</>»
`,
		},
		{
			name: "several files after a commit message",
			diff: `commit 1234567

    Subject

diff --git a/new.txt b/new.txt
new file mode 100644
index 0000000..2222222
--- /dev/null
+++ b/new.txt
@@ -0,0 +1 @@
+one
\ No newline at end of file
diff --git a/gone.txt b/gone.txt
deleted file mode 100644
index 1111111..0000000
--- a/gone.txt
+++ /dev/null
@@ -1,2 +0,0 @@
-one
-two
diff --git a/dir/old.txt b/dir/new.txt
similarity index 100%
rename from dir/old.txt
rename to dir/new.txt
diff --git a/from.txt b/to.txt
similarity index 90%
copy from from.txt
copy to to.txt
diff --git a/image.png b/image.png
index 1111111..2222222 100644
Binary files a/image.png and b/image.png differ
diff --git a/script.sh b/script.sh
old mode 100644
new mode 100755
`,
			expected: `commit 1234567

    Subject

<file>new.txt</><file-note> new file</> <rule>─</>

<add>one</>»
<faint>\ No newline at end of file</>

<file>gone.txt</><file-note> deleted</> <rule>─</>

<del>one</>»
<del>two</>»

<file-note>dir/old.txt → </><file>dir/new.txt</> <rule>─</>

<file>to.txt</><file-note> copied from from.txt</> <rule>─</>

<file>image.png</><file-note> binary file</> <rule>─</>

<file>script.sh</><file-note> mode 100644 → 100755</> <rule>─</>
`,
		},
		{
			name: "missing newline on the old side only",
			diff: `diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -1 +1 @@
-one
\ No newline at end of file
+one
`,
			expected: `<file>file</> <rule>─</>

<hunk>file@1</>

<del>one</>»
<faint>\ No newline at end of file</>
<add>one</>»
`,
		},
		{
			name: "submodule",
			diff: `Submodule modules/xyz a32f27c..2d9f921:
  > bump the thing
diff --git a/file b/file
old mode 100644
new mode 100755
`,
			expected: `<file>modules/xyz</><file-note> a32f27c..2d9f921</> <rule>─</>
  > bump the thing

<file>file</><file-note> mode 100644 → 100755</> <rule>─</>
`,
		},
		{
			name: "lines that look like headers",
			diff: `diff --git a/sample.diff b/sample.diff
index 1111111..2222222 100644
--- a/sample.diff
+++ b/sample.diff
@@ -1,3 +1,3 @@
 diff --git a/x b/x
--- a/x
+++ b/x
 @@ -1 +1 @@
`,
			expected: `<file>sample.diff</> <rule>─</>

<hunk>sample.diff@1</>

diff --git a/x b/x
<DEL>-- a</><del>/x</>»
<ADD>++ b</><add>/x</>»
@@ -1 +1 @@
`,
		},
		{
			name: "a warning in the middle of a hunk",
			diff: `diff --git a/file b/file
--- a/file
+++ b/file
@@ -1,2 +1,2 @@
 one
warning: something is wrong
-two
+TWO
`,
			expected: `<file>file</> <rule>─</>

<hunk>file@1</>

one
warning: something is wrong
<del>two</>»
<add>TWO</>»
`,
		},
		{
			name:     "not a diff",
			diff:     "\x1b[33mcommit 1234567\x1b[m\n\n    @@ -1 +1 @@\n@@ -1 +1 @@\n-one\n",
			expected: "\x1b[33mcommit 1234567\x1b[m\n\n    @@ -1 +1 @@\n@@ -1 +1 @@\n-one\n",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, render(s.diff))
		})
	}
}

func TestRenderCombinedDiff(t *testing.T) {
	scenarios := []struct {
		name     string
		diff     string
		expected string
	}{
		{
			name: "indentation with tabs",
			diff: `diff --cc file
index 1111111,2222222..3333333
--- a/file
+++ b/file
@@@ -1,1 -1,1 +1,2 @@@
  	a
++		b
`,
			expected: `{f;;;file}<file>file</> <rule>─</>

{h;1;;file}<hunk>file@1</>

{c;1;;file}<faint>  </>    a
{a;2;;file}<add;faint>++</><add>        b</>»
`,
		},
		{
			name: "merge commit",
			diff: `diff --cc file
index 1111111,2222222..3333333
--- a/file
+++ b/file
@@@ -1,3 -1,3 +1,3 @@@
  a
- the text of ours
 -the text of theirs
++the text of both
  c
`,
			expected: `{f;;;file}<file>file</> <rule>─</>

{h;1;;file}<hunk>file@1</>

{c;1;;file}<faint>  </>a
{d;2;2;file}<del;faint>- </><del>the text of </><DEL>ours</>»
{d;2;2;file}<del;faint> -</><del>the text of theirs</>»
{a;2;;file}<add;faint>++</><add>the text of </><ADD>both</>»
{c;3;;file}<faint>  </>c
`,
		},
		{
			name: "conflict with the common ancestor",
			diff: `diff --cc file
index 1111111,2222222..0000000
--- a/file
+++ b/file
@@@ -1,5 -1,4 +1,14 @@@
  a
++<<<<<<< HEAD
 +first line, ours
 +same
 +added
++||||||| 1234567
++first line, base
++same
++=======
+ first line, base
+ same as ever
++>>>>>>> other
  c
`,
			expected: `{f;;;file}<file>file</> <rule>─</>

{h;1;;file}<hunk>file@1</>

{c;1;;file}<faint>  </>a
<conflict> Current changes:</><conflict-note> HEAD</>»
{a;7;;file}<del;faint>  </><del>first line, </><DEL>base</>»
{a;3;;file}<add;faint>  </><add>first line, </><ADD>ours</>»
{a;4;;file}<faint>  </>same
{a;5;;file}<add;faint>  </><add>added</>»
<conflict> Incoming changes:</><conflict-note> other</>»
{a;10;;file}<faint>  </>first line, base
{a;8;;file}<del;faint>  </><del>same</>»
{a;11;;file}<add;faint>  </><add>same</><ADD> as ever</>»
<conflict-end>─</>
{c;13;;file}<faint>  </>c
`,
		},
		{
			name: "conflict without the common ancestor",
			diff: `diff --cc file
index 1111111,2222222..0000000
--- a/file
+++ b/file
@@@ -1,1 -1,1 +1,5 @@@
++<<<<<<< HEAD
 +ours
++=======
+ theirs
++>>>>>>> other
`,
			expected: `{f;;;file}<file>file</> <rule>─</>

{h;1;;file}<hunk>file@1</>

<conflict> Current changes:</><conflict-note> HEAD</>»
{a;2;;file}<add;faint>  </><add>ours</>»
<conflict> Incoming changes:</><conflict-note> other</>»
{a;4;;file}<add;faint>  </><add>theirs</>»
<conflict-end>─</>
`,
		},
		{
			name: "conflict that breaks off",
			diff: `diff --cc file
index 1111111,2222222..0000000
--- a/file
+++ b/file
@@@ -1,1 -1,1 +1,5 @@@
++<<<<<<< HEAD
 +ours
`,
			expected: `{f;;;file}<file>file</> <rule>─</>

{h;1;;file}<hunk>file@1</>

{a;1;;file}<add;faint>++</><add><<<<<<< HEAD</>»
{a;2;;file}<add;faint> +</><add>ours</>»
`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, renderWithRecords(s.diff))
		})
	}
}

func TestRecordsOfLines(t *testing.T) {
	assert.Equal(t, `{f;;;my file.go}<file>my file.go</> <rule>─</>

{h;5;;my file.go}<hunk>my file.go@5</>

{c;5;;my file.go}a
{d;6;6;my file.go}<del>b</>»
{d;6;7;my file.go}<del>c</>»
{a;6;;my file.go}<add>d</>»
{c;7;;my file.go}e
`, renderWithRecords(`diff --git a/my file.go b/my file.go
index 1111111..2222222 100644
--- a/my file.go`+"\t"+`
+++ b/my file.go`+"\t"+`
@@ -5,4 +5,3 @@
 a
-b
-c
+d
 e
`))
}

func TestRuleOfFileHeaderGoesToTheEdgeOfTheView(t *testing.T) {
	scenarios := []struct {
		name      string
		path      string
		wrapLines bool
		// The header as the view shows it
		expected []string
	}{
		{
			name:      "short name",
			path:      "file.go",
			wrapLines: true,
			expected: []string{
				"file.go ────────────",
			},
		},
		{
			name:      "name that wraps at a hyphen",
			path:      "directory/a-long-file-name.go",
			wrapLines: true,
			expected: []string{
				"directory/a-long-",
				"file-name.go ───────",
			},
		},
		{
			name:      "name that wraps in the middle of a word",
			path:      "directory/a_long_file_name.go",
			wrapLines: true,
			expected: []string{
				"directory/a_long_fil",
				"e_name.go ──────────",
			},
		},
		{
			name:      "name with wide characters",
			path:      "漢字.go",
			wrapLines: true,
			expected: []string{
				"漢字.go ────────────",
			},
		},
		{
			name:      "name that leaves room for a single character",
			path:      "directory/file1.txt",
			wrapLines: true,
			expected: []string{
				"directory/file1.txt",
			},
		},
		{
			name:      "name that is as wide as the view",
			path:      "directory/file12.txt",
			wrapLines: true,
			expected: []string{
				"directory/file12.txt",
			},
		},
		{
			name:      "long name in a view that doesn't wrap",
			path:      "directory/a-long-file-name.go",
			wrapLines: false,
			expected: []string{
				"directory/a-long-file-name.go",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			const width = 20
			output, err := io.ReadAll(NewReader(
				strings.NewReader(fmt.Sprintf("diff --git a/%s b/%s\n", s.path, s.path)),
				Options{Width: width, WrapLines: s.wrapLines, Tr: i18n.EnglishTranslationSet()}))
			assert.NoError(t, err)
			text := regexp.MustCompile(`\x1b\].*?\x1b\\|\x1b\[.*?m`).ReplaceAllString(string(output), "")
			rows, _, _ := utils.WrapViewLinesToWidth(s.wrapLines, false, text, width, 0)
			assert.Equal(t, s.expected, rows)
		})
	}
}

func TestRenderLineNumbers(t *testing.T) {
	scenarios := []struct {
		name     string
		diff     string
		expected string
	}{
		{
			name: "changed file",
			diff: `diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -8,4 +9,4 @@
 a
-b
-c
+d
+	e
 f
`,
			expected: `<file>file</> <rule>─</>

[9:<hunk>file@9</>]

<faint>   [9:8]    [9:9] </>¦a
<faint>   [10:9]      </>¦<del>b</>»
<faint>  [10:10]      </>¦<del>c</>»
<faint>       [10:10] </>¦<add>d</>»
<faint>       [11:11] </>¦<add>    e</>»
<faint>  [12:11]   [12:12] </>¦f
`,
		},
		{
			name: "file with many lines",
			diff: `diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -9999,2 +9998,2 @@
 a
-b
+c
`,
			expected: `<file>file</> <rule>─</>

[9998:<hunk>file@9998</>]

<faint> [9998:9999]  [9998:9998] </>¦a
<faint>[9999:10000]       </>¦<del>b</>»
<faint>       [9999:9999] </>¦<add>c</>»
`,
		},
		{
			name: "new file without a newline at the end",
			diff: `diff --git a/file b/file
new file mode 100644
index 0000000..1111111
--- /dev/null
+++ b/file
@@ -0,0 +1 @@
+a
\ No newline at end of file
`,
			expected: `<file>file</><file-note> new file</> <rule>─</>

<faint>   [1:1] </>¦<add>a</>»
     <faint>\ No newline at end of file</>
`,
		},
		{
			name: "deleted file",
			diff: `diff --git a/file b/file
deleted file mode 100644
index 1111111..0000000
--- a/file
+++ /dev/null
@@ -1,2 +0,0 @@
-a
-b
`,
			expected: `<file>file</><file-note> deleted</> <rule>─</>

<faint>   1 </>¦<del>a</>»
<faint>   2 </>¦<del>b</>»
`,
		},
		{
			name: "merge commit",
			diff: `diff --cc file
index 1111111,2222222..3333333
--- a/file
+++ b/file
@@@ -1,3 -4,3 +4,3 @@@
  a
- the text of ours
 -the text of theirs
++the text of both
  c
`,
			expected: `<file>file</> <rule>─</>

[4:<hunk>file@4</>]

<faint>   [4:4] </>¦<faint>  </>a
<faint>     </>¦<del;faint>- </><del>the text of </><DEL>ours</>»
<faint>     </>¦<del;faint> -</><del>the text of theirs</>»
<faint>   [5:5] </>¦<add;faint>++</><add>the text of </><ADD>both</>»
<faint>   [6:6] </>¦<faint>  </>c
`,
		},
		{
			name: "conflict",
			diff: `diff --cc file
index 1111111,2222222..0000000
--- a/file
+++ b/file
@@@ -1,1 -1,1 +1,7 @@@
++<<<<<<< HEAD
 +ours
++||||||| 1234567
++base
++=======
+ theirs
++>>>>>>> other
`,
			expected: `<file>file</> <rule>─</>

[1:<hunk>file@1</>]

<conflict> Current changes:</><conflict-note> HEAD</>»
<faint>   [4:4] </>¦<del;faint>  </><del>base</>»
<faint>   [2:2] </>¦<add;faint>  </><add>ours</>»
<conflict> Incoming changes:</><conflict-note> other</>»
<faint>   [4:4] </>¦<del;faint>  </><del>base</>»
<faint>   [6:6] </>¦<add;faint>  </><add>theirs</>»
<conflict-end>─</>
`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, renderWithLineNumbers(s.diff))
		})
	}
}

func TestExpandTabs(t *testing.T) {
	scenarios := []struct {
		name           string
		text           string
		column         int
		tabWidth       int
		expected       string
		expectedColumn int
	}{
		{name: "no tabs", text: "a b", column: 3, tabWidth: 4, expected: "a b", expectedColumn: 6},
		{name: "indentation", text: "\t\ta", column: 0, tabWidth: 4, expected: "        a", expectedColumn: 9},
		{name: "different tab width", text: "\ta", column: 0, tabWidth: 8, expected: "        a", expectedColumn: 9},
		{name: "in the middle of the text", text: "ab\tc", column: 0, tabWidth: 4, expected: "ab  c", expectedColumn: 5},
		{name: "part that starts in the middle of a line", text: "\ta", column: 6, tabWidth: 4, expected: "  a", expectedColumn: 9},
		{name: "at a tab stop", text: "\ta", column: 4, tabWidth: 4, expected: "    a", expectedColumn: 9},
		{name: "after a wide character", text: "漢\ta", column: 0, tabWidth: 4, expected: "漢  a", expectedColumn: 5},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			text, column := expandTabs(s.text, s.column, s.tabWidth)
			assert.Equal(t, s.expected, text)
			assert.Equal(t, s.expectedColumn, column)
		})
	}
}

func TestLinksOpenTheEditor(t *testing.T) {
	output, err := io.ReadAll(NewReader(strings.NewReader(`diff --git a/file b/file
--- a/file
+++ b/file
@@ -5 +5 @@
-a
+b
diff --git a/gone b/gone
deleted file mode 100644
--- a/gone
+++ /dev/null
@@ -1 +0,0 @@
-a
`), Options{Tr: i18n.EnglishTranslationSet()}))
	assert.NoError(t, err)
	links := regexp.MustCompile(`\x1b\]8;;(.+?)\x1b\\`).FindAllStringSubmatch(string(output), -1)
	assert.Equal(t, 2, len(links))
	assert.Equal(t, "lazygit-edit://file", links[0][1])
	assert.Equal(t, "lazygit-edit://file:5", links[1][1])
}

// What git finds out about a line can only be seen in the colors of its output, so
// this runs git itself
func TestRenderWhatGitFindsOutAboutLines(t *testing.T) {
	gittest.UseEmptyGitConfig(t)
	gittest.UnsetGitRepoEnvVars(t)

	gitDiff := func(t *testing.T, oldText string, newText string, args ...string) string {
		t.Helper()
		dir := t.TempDir()
		assert.NoError(t, os.WriteFile(dir+"/old", []byte(oldText), 0o600))
		assert.NoError(t, os.WriteFile(dir+"/new", []byte(newText), 0o600))

		cmdArgs := lo.FlatMap(GitConfigs(), func(config string, _ int) []string { return []string{"-c", config} })
		cmdArgs = append(cmdArgs, "diff", "--no-index", "--color=always")
		cmd := exec.Command("git", append(append(cmdArgs, args...), "old", "new")...)
		cmd.Dir = dir
		output, err := cmd.Output()
		// git diff --no-index exits with 1 if the files differ
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
			t.Fatal(err)
		}
		return string(output)
	}
	// The rows below the headers
	renderedLines := func(diff string) string {
		_, lines, _ := strings.Cut(render(diff), "<hunk>new@1</>\n\n")
		return lines
	}

	block1 := "a long line that is moved\nanother long line that is moved\n"
	block2 := "some other text that is moved\nyet more of the text that is moved\n"

	t.Run("whitespace error", func(t *testing.T) {
		assert.Equal(t, "<del>one</>»\n<add>one</><error>  </>»\n",
			renderedLines(gitDiff(t, "one\n", "one  \n")))
	})
	t.Run("carriage return", func(t *testing.T) {
		assert.Equal(t, "<del>one</>»\n<add>one</>»\n",
			renderedLines(gitDiff(t, "one\n", "one\r\n")))
	})
	t.Run("moved lines", func(t *testing.T) {
		assert.Equal(t, `<moved-from>a long line that is moved</>»
<moved-from>another long line that is moved</>»
one
two
<moved-to>a long line that is moved</>»
<moved-to>another long line that is moved</>»
`, renderedLines(gitDiff(t, block1+"one\ntwo\n", "one\ntwo\n"+block1, "--color-moved=blocks")))
	})
	t.Run("moved blocks next to each other", func(t *testing.T) {
		assert.Equal(t, `<moved-from>a long line that is moved</>»
<moved-from>another long line that is moved</>»
one
<moved-from>some other text that is moved</>»
<moved-from>yet more of the text that is moved</>»
two
three
<moved-to>some other text that is moved</>»
<moved-to>yet more of the text that is moved</>»
<moved-to-2>a long line that is moved</>»
<moved-to-2>another long line that is moved</>»
`, renderedLines(gitDiff(t, block1+"one\n"+block2+"two\nthree\n", "one\ntwo\nthree\n"+block2+block1, "--color-moved=zebra")))
	})
}

func TestReaderShowsLinesBeforeTheEndOfTheDiff(t *testing.T) {
	source, git := io.Pipe()
	reader := NewReader(source, Options{Tr: i18n.EnglishTranslationSet()})
	go func() {
		_, _ = io.WriteString(git, "diff --git a/file b/file\n--- a/file\n+++ b/file\n@@ -1,2 +1,3 @@\n one\n+two\n")
	}()

	// git hasn't output anything else yet, so this would block if the reader waited
	// for more
	buffer := make([]byte, 4096)
	text := ""
	for !strings.Contains(text, "two") {
		n, err := reader.Read(buffer)
		assert.NoError(t, err)
		text += string(buffer[:n])
	}
	git.Close()
}
