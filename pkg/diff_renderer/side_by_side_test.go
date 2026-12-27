package diff_renderer

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

// renderSideBySide renders a diff in two columns of 20 characters
func renderSideBySide(diff string) string {
	return makeReadable(renderWithNamedPalette(diff,
		Options{Width: 41, Layout: SideBySideLayout, Tr: i18n.EnglishTranslationSet()}))
}

func TestRenderSideBySide(t *testing.T) {
	scenarios := []struct {
		name string
		// The lines of the diff, from the first hunk header on
		diff string
		// The rows after the hunk header
		expected string
	}{
		{
			name: "changed line",
			diff: `@@ -1,3 +1,3 @@
 one
-the old text
+the new text
 three
`,
			expected: `{c;1;}one                 <faint>│</>one
{d;2;2}<del>the </><DEL>old</><del> text</><del>        </><faint>│</>{a;2;}<add>the </><ADD>new</><add> text</>»
{c;3;}three               <faint>│</>three
`,
		},
		{
			name: "lines without a counterpart have rows of their own",
			diff: `@@ -1,5 +1,5 @@
 one
-gone
-the old text
-gone too
+added
+the new text
+another one
 five
`,
			expected: `{c;1;}one                 <faint>│</>one
{d;2;2}<del>gone</><del>                </><faint>│</>
                    <faint>│</>{a;2;}<add>added</>»
{d;3;3}<del>the </><DEL>old</><del> text</><del>        </><faint>│</>{a;3;}<add>the </><ADD>new</><add> text</>»
{d;4;4}<del>gone too</><del>            </><faint>│</>
                    <faint>│</>{a;4;}<add>another one</>»
{c;5;}five                <faint>│</>five
`,
		},
		{
			name: "only deleted lines",
			diff: `@@ -1,3 +1,1 @@
 one
-two
-three
`,
			expected: `{c;1;}one                 <faint>│</>one
{d;2;2}<del>two</><del>                 </><faint>│</>
{d;2;3}<del>three</><del>               </><faint>│</>
`,
		},
		{
			name: "only added lines",
			diff: `@@ -1,1 +1,3 @@
 one
+two
+
`,
			expected: `{c;1;}one                 <faint>│</>one
                    <faint>│</>{a;2;}<add>two</>»
                    <faint>│</>{a;3;}»
`,
		},
		{
			name: "long lines",
			diff: `@@ -1,3 +1,3 @@
 a context line that is too long
-the old text is too long for a column
+the new text is
-an unrelated line that has to wrap
 end
`,
			expected: `{c;1;}a context line that <faint>│</>a context line that
{c;1;}is too long         <faint>│</>is too long
{d;2;2}<del>the </><DEL>old</><del> text is</><DEL> too</><del> </><faint>│</>{a;2;}<add>the </><ADD>new</><add> text is</>»
{d;2;2}<DEL>long for a column</><del>   </><faint>│</>{a;2;}
{d;3;3}<del>an unrelated line</><del>   </><faint>│</>
{d;3;3}<del>that has to wrap</><del>    </><faint>│</>
{c;3;}end                 <faint>│</>end
`,
		},
		{
			name: "long word",
			diff: `@@ -1,1 +1,1 @@
-abcdefghijklmnopqrstuvwxyz
+abcdefghijklmnopqrstuvwxyz()
`,
			expected: `{d;1;1}<del>abcdefghijklmnopqrst</><faint>│</>{a;1;}<add>abcdefghijklmnopqrst</>»
{d;1;1}<del>uvwxyz</><del>              </><faint>│</>{a;1;}<add>uvwxyz</><ADD>()</>»
`,
		},
		{
			name: "tabs and wide characters",
			diff: "@@ -1,2 +1,2 @@\n-\tfoo\tx\n+\t\tfoo\tx\n 漢字\n",
			expected: `{d;1;1}<del>    foo x</><del>           </><faint>│</>{a;1;}<add>    </><ADD>    </><add>foo x</>»
{c;2;}漢字                <faint>│</>漢字
`,
		},
		{
			name: "missing newline in the old version",
			diff: `@@ -1,2 +1,2 @@
 one
-two
\ No newline at end of file
+two
`,
			expected: `{c;1;}one                 <faint>│</>one
{d;2;2}<del>two</><del>                 </><faint>│</>{a;2;}<add>two</>»
<faint>\ No newline at end</> <faint>│</>
<faint>of file</>             <faint>│</>
`,
		},
		{
			name: "missing newline in both versions of a changed line",
			diff: `@@ -1,1 +1,1 @@
-the old text
\ No newline at end of file
+the new text
\ No newline at end of file
`,
			expected: `{d;1;1}<del>the </><DEL>old</><del> text</><del>        </><faint>│</>{a;1;}<add>the </><ADD>new</><add> text</>»
<faint>\ No newline at end</> <faint>│</><faint>\ No newline at end</>
<faint>of file</>             <faint>│</><faint>of file</>
`,
		},
		{
			name: "missing newline after an added line",
			diff: `@@ -1,1 +1,2 @@
 one
+two
\ No newline at end of file
`,
			expected: `{c;1;}one                 <faint>│</>one
                    <faint>│</>{a;2;}<add>two</>»
                    <faint>│</><faint>\ No newline at end</>
                    <faint>│</><faint>of file</>
`,
		},
		{
			name: "missing newline after a context line",
			diff: `@@ -1,2 +1,1 @@
-one
 two
\ No newline at end of file
`,
			expected: `{d;1;1}<del>one</><del>                 </><faint>│</>
{c;1;}two                 <faint>│</>two
<faint>\ No newline at end</> <faint>│</><faint>\ No newline at end</>
<faint>of file</>             <faint>│</><faint>of file</>
`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			diff := "diff --git a/file b/file\n--- a/file\n+++ b/file\n" + s.diff
			rendering := renderSideBySide(diff)

			_, rows, _ := strings.Cut(rendering, "<hunk>file@1</>\n\n")
			assert.Equal(t, s.expected, strings.ReplaceAll(rows, ";file}", "}"))

			// A line that no row names can't be staged
			assert.Equal(t, linesInRecords(renderWithRecords(diff)), linesInRecords(rendering))
		})
	}
}

func TestRenderSideBySideWithLineNumbers(t *testing.T) {
	assert.Equal(t, `<file>file</> <rule>─</>

[9:<hunk>file@9</>]

<faint>   [9:8] </>a                                           <faint>│</><faint>   [9:9] </>a
<faint>   [10:9] </><del>the </><DEL>old</><del> text is too long for a column that</><del>  </><faint>│</><faint>  [10:10] </><add>the </><ADD>new</><add> text is too long for a column that</>»
<faint>     </><del>has only half of the width</><del>                  </><faint>│</><faint>     </><add>has only half of the width</>»
<faint>  [11:10] </><del>gone</><del>                                        </><faint>│</>
                                                 <faint>│</><faint>  [11:11] </><add>added</>»
                                                 <faint>│</><faint>  [12:12] </><add>another one</>»
<faint>  [13:11] </>f                                           <faint>│</><faint>  [13:13] </>f
`, renderWithLineNumbers(`diff --git a/file b/file
index 1111111..2222222 100644
--- a/file
+++ b/file
@@ -8,4 +9,5 @@
 a
-the old text is too long for a column that has only half of the width
-gone
+the new text is too long for a column that has only half of the width
+added
+another one
 f
`, Options{Layout: SideBySideLayout}))
}

func TestRenderSideBySideDoesNotPairMovedLines(t *testing.T) {
	moved := markerSequence(firstMovedLineIndex)
	assert.Equal(t, `<file>file</> <rule>─</>

<hunk>file@1</>

<moved-from>the moved text</><moved-from>      </><faint>│</>
                    <faint>│</><moved-to>the text was moved</>»
<del>the </><DEL>old</><del> text</><del>        </><faint>│</><add>the </><ADD>new</><add> text</>»
`, withoutRecords(renderSideBySide("diff --git a/file b/file\n--- a/file\n+++ b/file\n@@ -1,2 +1,2 @@\n"+
		moved+"-the moved text\x1b[m\n"+
		"-the old text\n"+
		moved+"+the text was moved\x1b[m\n"+
		"+the new text\n")))
}

func TestRenderSideBySideShowsSomeFilesUnified(t *testing.T) {
	scenarios := []struct {
		name string
		diff string
	}{
		{
			name: "new file",
			diff: `diff --git a/file b/file
new file mode 100644
--- /dev/null
+++ b/file
@@ -0,0 +1,2 @@
+one
+two
`,
		},
		{
			name: "deleted file",
			diff: `diff --git a/file b/file
deleted file mode 100644
--- a/file
+++ /dev/null
@@ -1,2 +0,0 @@
-one
-two
`,
		},
		{
			name: "combined diff",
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
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			options := Options{Width: 41, LineNumbers: true, Tr: i18n.EnglishTranslationSet()}
			unified := renderWithNamedPalette(s.diff, options)
			options.Layout = SideBySideLayout
			assert.Equal(t, unified, renderWithNamedPalette(s.diff, options))
		})
	}
}
