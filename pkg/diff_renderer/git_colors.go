package diff_renderer

import (
	"fmt"
	"regexp"
	"strings"
)

// We tell apart what git has found out about a line by the color that git gives
// it. For this we tell git to use colors that nothing else uses. They are never
// shown. Each is made from the index of what it stands for.
const (
	whitespaceErrorIndex = 0
	// The first of the ones for moved lines, which follow the order of movedLineKinds
	firstMovedLineIndex = 1
)

// markerColor returns one of these colors as git's config has it
func markerColor(index int) string {
	return fmt.Sprintf("#0101%02x", index)
}

// markerSequence returns the escape sequence that git writes for a markerColor
func markerSequence(index int) string {
	return fmt.Sprintf("\x1b[38;2;1;1;%dm", index)
}

// moveInfo is what git's --color-moved has found out about a line
type moveInfo struct {
	moved bool
	// Whether the line belongs to every other one of several moved blocks that
	// follow each other, so that they can be told apart
	alternative bool
	// Whether the line is in the middle of a moved block, for the modes that make
	// a difference
	dimmed bool
}

var movedLineKinds = []struct {
	gitConfigSuffix string
	move            moveInfo
}{
	{"Moved", moveInfo{moved: true}},
	{"MovedAlternative", moveInfo{moved: true, alternative: true}},
	{"MovedDimmed", moveInfo{moved: true, dimmed: true}},
	{"MovedAlternativeDimmed", moveInfo{moved: true, alternative: true, dimmed: true}},
}

// GitConfigs returns the git configs that a git command needs for the renderer to
// recognize moved lines and whitespace errors in its output
func GitConfigs() []string {
	configs := make([]string, 0, 1+2*len(movedLineKinds))
	configs = append(configs, "color.diff.whitespace="+markerColor(whitespaceErrorIndex))
	for i, kind := range movedLineKinds {
		for _, side := range []string{"old", "new"} {
			configs = append(configs, fmt.Sprintf("color.diff.%s%s=%s",
				side, kind.gitConfigSuffix, markerColor(firstMovedLineIndex+i)))
		}
	}
	return configs
}

var (
	colorSequence           = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	whitespaceErrorSequence = markerSequence(whitespaceErrorIndex)
)

// moveInfoOfLine returns what git has found out about whether a line was moved
func moveInfoOfLine(line string) moveInfo {
	for i, kind := range movedLineKinds {
		if strings.HasPrefix(line, markerSequence(firstMovedLineIndex+i)) {
			return kind.move
		}
	}
	return moveInfo{}
}

// stripColors removes the color sequences from a line. It also returns the parts
// of the result that git has marked as whitespace errors.
func stripColors(line string) (string, []span) {
	if !strings.Contains(line, "\x1b[") {
		return line, nil
	}

	var whitespaceErrors []span
	var text strings.Builder
	pos := 0
	inWhitespaceError := false
	addText := func(s string) {
		start := text.Len()
		text.WriteString(s)
		if inWhitespaceError {
			whitespaceErrors = appendSpan(whitespaceErrors, span{start, text.Len()})
		}
	}
	for _, match := range colorSequence.FindAllStringIndex(line, -1) {
		addText(line[pos:match[0]])
		inWhitespaceError = line[match[0]:match[1]] == whitespaceErrorSequence
		pos = match[1]
	}
	addText(line[pos:])
	return text.String(), whitespaceErrors
}
