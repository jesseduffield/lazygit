package patch

import (
	"regexp"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Captures, in order: the old start, the old length (omitted by git when it is
// 1), the new start, the new length (likewise), and the trailing context.
var hunkHeaderRegexp = regexp.MustCompile(`(?m)^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(.*)$`)

// Parse parses the diff of a single file. A combined diff, which is what git
// shows for a file with merge conflicts, comes out as a patch without hunks: its
// hunk headers have a range for each side, as in "@@@ -1,2 -1,2 +1,6 @@@", and a
// Patch can't represent that.
func Parse(patchStr string) *Patch {
	// ignore trailing newline.
	lines := strings.Split(strings.TrimSuffix(patchStr, "\n"), "\n")

	hunks := []*Hunk{}
	patchHeader := []string{}

	var currentHunk *Hunk
	for _, line := range lines {
		if oldStart, oldLength, newStart, newLength, headerContext, ok := headerInfo(line); ok {
			currentHunk = &Hunk{
				oldStart:          oldStart,
				newStart:          newStart,
				declaredOldLength: oldLength,
				declaredNewLength: newLength,
				headerContext:     headerContext,
				bodyLines:         []*PatchLine{},
			}
			hunks = append(hunks, currentHunk)
		} else if currentHunk != nil {
			currentHunk.bodyLines = append(currentHunk.bodyLines, newHunkLine(line))
		} else {
			patchHeader = append(patchHeader, line)
		}
	}

	return &Patch{
		hunks:  hunks,
		header: patchHeader,
	}
}

func headerInfo(header string) (oldStart int, oldLength int, newStart int, newLength int, headerContext string, ok bool) {
	if !strings.HasPrefix(header, "@@ ") {
		return 0, 0, 0, 0, "", false
	}

	match := hunkHeaderRegexp.FindStringSubmatch(header)
	if match == nil {
		return 0, 0, 0, 0, "", false
	}

	oldStart = utils.MustConvertToInt(match[1])
	oldLength = declaredLength(match[2])
	newStart = utils.MustConvertToInt(match[3])
	newLength = declaredLength(match[4])
	headerContext = match[5]

	return oldStart, oldLength, newStart, newLength, headerContext, true
}

// NewLinesOfHunkHeader returns the first line and the number of lines of the
// new side of a hunk, given the hunk's header line. ok is false if the line
// isn't a hunk header.
func NewLinesOfHunkHeader(header string) (start int, count int, ok bool) {
	match := hunkHeaderRegexp.FindStringSubmatch(header)
	if match == nil {
		return 0, 0, false
	}
	return utils.MustConvertToInt(match[3]), declaredLength(match[4]), true
}

// declaredLength parses a length capture of a hunk header, which git omits when
// it is 1 (e.g. "@@ -0,0 +1 @@").
func declaredLength(match string) int {
	if match == "" {
		return 1
	}
	return utils.MustConvertToInt(match)
}

func newHunkLine(line string) *PatchLine {
	if line == "" {
		return &PatchLine{
			Kind:    CONTEXT,
			Content: "",
		}
	}

	firstChar := line[:1]

	kind := parseFirstChar(firstChar)

	return &PatchLine{
		Kind:    kind,
		Content: line,
	}
}

func parseFirstChar(firstChar string) PatchLineKind {
	switch firstChar {
	case " ":
		return CONTEXT
	case "+":
		return ADDITION
	case "-":
		return DELETION
	case "\\":
		return NEWLINE_MESSAGE
	}

	return CONTEXT
}
