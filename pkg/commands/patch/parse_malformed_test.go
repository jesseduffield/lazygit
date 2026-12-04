package patch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Lines that start with "@@" but aren't a unified diff hunk header (a combined
// diff's "@@@ -1,2 -1,2 +1,3 @@@", or a rendered line of a file that starts with
// "@@") must not make Parse panic.
func TestParseDoesNotPanicOnNonUnifiedHunkHeader(t *testing.T) {
	input := "diff --cc file.txt\n--- a/file.txt\n+++ b/file.txt\n@@@ -1,2 -1,2 +1,3 @@@\n  a\n++b\n"
	assert.NotPanics(t, func() {
		p := Parse(input)
		assert.False(t, p.IsWellFormed() && p.ContainsChanges())
	})
}
