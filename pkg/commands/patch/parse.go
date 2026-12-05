package patch

import (
	"regexp"
	"strconv"
	"strings"
)

// Captures, in order: the old start, the old length (omitted by git when it is
// 1), the new start, the new length (likewise), and the trailing context.
var hunkHeaderRegexp = regexp.MustCompile(`(?m)^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(.*)$`)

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

// headerInfo parses a unified diff hunk header line. ok is false for a line that isn't one, e.g. the
// "@@@ -1,2 -1,2 +1,3 @@@" of a combined diff, or a line of a rendered diff that merely starts with "@@".
func headerInfo(header string) (oldStart int, oldLength int, newStart int, newLength int, headerContext string, ok bool) {
	match := hunkHeaderRegexp.FindStringSubmatch(header)
	if match == nil {
		return 0, 0, 0, 0, "", false
	}

	var err1, err2, err3, err4 error
	oldStart, err1 = strconv.Atoi(match[1])
	oldLength, err2 = declaredLength(match[2])
	newStart, err3 = strconv.Atoi(match[3])
	newLength, err4 = declaredLength(match[4])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, 0, 0, 0, "", false
	}
	headerContext = match[5]

	return oldStart, oldLength, newStart, newLength, headerContext, true
}

// declaredLength parses a length capture of a hunk header, which git omits when
// it is 1 (e.g. "@@ -0,0 +1 @@").
func declaredLength(match string) (int, error) {
	if match == "" {
		return 1, nil
	}
	return strconv.Atoi(match)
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
