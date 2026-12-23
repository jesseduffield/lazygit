package git_commands

import (
	"io"
	"slices"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

const blameOutput = `ac90ebac688fe8bc2ffd922157a9d2c54681d2aa 11 12 1
author Stefan Haller
author-mail <stefan@example.com>
summary Add blame commands
previous 5c3dbbc3c81e2ea7b4ba2fdd47de96d09eb2f56d pkg/commands/git_commands/old_blame.go
filename pkg/commands/git_commands/old_blame.go
	func NewBlameCommands(gitCommon *GitCommon) *BlameCommands {
ac90ebac688fe8bc2ffd922157a9d2c54681d2aa 12 13
author Stefan Haller
author-mail <stefan@example.com>
summary Add blame commands
previous 5c3dbbc3c81e2ea7b4ba2fdd47de96d09eb2f56d pkg/commands/git_commands/old_blame.go
filename pkg/commands/git_commands/old_blame.go
		return &BlameCommands{
5c3dbbc3c81e2ea7b4ba2fdd47de96d09eb2f56d 20 15 1
author Stefan Haller
author-mail <stefan@example.com>
summary Add a blame command
boundary
filename pkg/commands/git_commands/old_blame.go
	
`

func TestOriginsOfLines(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"blame", "--line-porcelain", "-L12,13", "-L15,15", "abc123^", "--", "pkg/commands/git_commands/blame.go",
		}, blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	origins, err := instance.OriginsOfLines("abc123^", "pkg/commands/git_commands/blame.go", []int{15, 12, 13, 12}, false)
	assert.NoError(t, err)
	first := LineOrigin{
		Hash:    "ac90ebac688fe8bc2ffd922157a9d2c54681d2aa",
		Path:    "pkg/commands/git_commands/old_blame.go",
		Line:    11,
		Subject: "Add blame commands",
	}
	second := first
	second.Line = 12
	third := LineOrigin{
		Hash:    "5c3dbbc3c81e2ea7b4ba2fdd47de96d09eb2f56d",
		Path:    "pkg/commands/git_commands/old_blame.go",
		Line:    20,
		Subject: "Add a blame command",
	}
	assert.Equal(t, []LineOrigin{third, first, second, first}, origins)
	assert.True(t, origins[0].IsCommitted())
	runner.CheckForMissingCalls()
}

func TestOriginsOfLinesIgnoringWhitespace(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"blame", "--line-porcelain", "-w", "-L12,12", "HEAD", "--", "file.txt"},
			blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	_, err := instance.OriginsOfLines("HEAD", "file.txt", []int{12}, true)
	assert.NoError(t, err)
	runner.CheckForMissingCalls()
}

func TestOriginsOfLinesFailsForALineThatGitDidntBlame(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"blame", "--line-porcelain", "-L14,14", "HEAD", "--", "file.txt"},
			blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	_, err := instance.OriginsOfLines("HEAD", "file.txt", []int{14}, false)
	assert.Error(t, err)
	runner.CheckForMissingCalls()
}

func TestOriginsOfLinesInIndex(t *testing.T) {
	stdin := ""
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"show", ":0:file.txt"}, "first\nsecond\n", nil).
		ExpectFunc("blames the contents of the index", func(cmdObj *oscommands.CmdObj) bool {
			if !slices.Equal(cmdObj.GetCmd().Args[1:],
				[]string{"blame", "--line-porcelain", "-L2,2", "--contents", "-", "--", "file.txt"}) {
				return false
			}
			contents, _ := io.ReadAll(cmdObj.GetCmd().Stdin)
			stdin = string(contents)
			return true
		}, "0000000000000000000000000000000000000000 2 2 1\nauthor External file (--contents)\nfilename file.txt\n\tsecond\n", nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	origins, err := instance.OriginsOfLines("", "file.txt", []int{2}, false)
	assert.NoError(t, err)
	assert.Equal(t, "first\nsecond\n", stdin)
	assert.Equal(t, []LineOrigin{{Hash: "0000000000000000000000000000000000000000", Path: "file.txt", Line: 2}}, origins)
	assert.False(t, origins[0].IsCommitted())
	runner.CheckForMissingCalls()
}

func TestOriginsOfLinesInWorkingTree(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"blame", "--line-porcelain", "-w", "-L12,12", "--", "file.txt"},
			blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	origins, err := instance.OriginsOfLinesInWorkingTree("file.txt", []int{12}, true)
	assert.NoError(t, err)
	assert.Len(t, origins, 1)
	runner.CheckForMissingCalls()
}

func TestLineRangesOf(t *testing.T) {
	assert.Equal(t, []models.LineRange{}, lineRangesOf(nil))
	assert.Equal(t,
		[]models.LineRange{{Start: 2, End: 4}, {Start: 7, End: 7}, {Start: 9, End: 10}},
		lineRangesOf([]int{9, 3, 2, 7, 4, 10, 3}))
}

func TestParseLineOrigins(t *testing.T) {
	scenarios := []struct {
		name          string
		output        string
		expected      map[int]LineOrigin
		expectedError bool
	}{
		{
			name:     "quoted file name",
			output:   "ac90ebac 3 4 1\nfilename \"caf\\303\\251.txt\"\n\tline\n",
			expected: map[int]LineOrigin{4: {Hash: "ac90ebac", Path: "café.txt", Line: 3}},
		},
		{
			name:          "no file name",
			output:        "ac90ebac 3 4 1\n\tline\n",
			expectedError: true,
		},
		{
			name:          "garbled first line",
			output:        "fatal: no such path\n\tline\n",
			expectedError: true,
		},
		{
			name:          "record without the line",
			output:        "ac90ebac 3 4 1\nfilename file.txt\n",
			expectedError: true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			origins, err := parseLineOrigins(s.output)
			if s.expectedError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expected, origins)
		})
	}
}

func TestDeletionsOfLines(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"blame", "--line-porcelain", "-L3,4", "--reverse", "base..tip", "--", "file.txt",
		}, `aaaa 5 3 1
author Stefan Haller
summary Unrelated change
previous bbbb renamed.txt
filename file.txt
	deleted line
cccc 9 4 1
author Stefan Haller
summary Tip
boundary
filename file.txt
	line that tip has
`, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	deletions, err := instance.DeletionsOfLines("base", "tip", "file.txt", []int{4, 3}, false)
	assert.NoError(t, err)
	assert.Equal(t, []LineDeletion{{}, {Hash: "bbbb", Path: "renamed.txt", OldLine: 5}}, deletions)
	runner.CheckForMissingCalls()
}
