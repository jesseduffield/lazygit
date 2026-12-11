package git_commands

import (
	"io"
	"slices"
	"testing"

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
`

func TestOriginOfLine(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"blame", "--porcelain", "-L12,+1", "abc123^", "--", "pkg/commands/git_commands/blame.go"},
			blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	origin, err := instance.OriginOfLine("abc123^", "pkg/commands/git_commands/blame.go", 12, false)
	assert.NoError(t, err)
	assert.Equal(t, LineOrigin{
		Hash:    "ac90ebac688fe8bc2ffd922157a9d2c54681d2aa",
		Path:    "pkg/commands/git_commands/old_blame.go",
		Line:    11,
		Subject: "Add blame commands",
	}, origin)
	assert.True(t, origin.IsCommitted())
	runner.CheckForMissingCalls()
}

func TestOriginOfLineIgnoringWhitespace(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"blame", "--porcelain", "-w", "-L3,+1", "HEAD", "--", "file.txt"},
			blameOutput, nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	_, err := instance.OriginOfLine("HEAD", "file.txt", 3, true)
	assert.NoError(t, err)
	runner.CheckForMissingCalls()
}

func TestOriginOfLineInIndex(t *testing.T) {
	stdin := ""
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"show", ":file.txt"}, "first\nsecond\n", nil).
		ExpectFunc("blames the contents of the index", func(cmdObj *oscommands.CmdObj) bool {
			if !slices.Equal(cmdObj.GetCmd().Args[1:],
				[]string{"blame", "--porcelain", "-L2,+1", "--contents", "-", "--", "file.txt"}) {
				return false
			}
			contents, _ := io.ReadAll(cmdObj.GetCmd().Stdin)
			stdin = string(contents)
			return true
		}, "0000000000000000000000000000000000000000 2 2 1\nauthor External file (--contents)\nfilename file.txt\n\tsecond\n", nil)
	instance := NewBlameCommands(buildGitCommon(commonDeps{runner: runner}))

	origin, err := instance.OriginOfLine("", "file.txt", 2, false)
	assert.NoError(t, err)
	assert.Equal(t, "first\nsecond\n", stdin)
	assert.Equal(t, LineOrigin{Hash: "0000000000000000000000000000000000000000", Path: "file.txt", Line: 2}, origin)
	assert.False(t, origin.IsCommitted())
	runner.CheckForMissingCalls()
}

func TestParseLineOrigin(t *testing.T) {
	scenarios := []struct {
		name          string
		output        string
		expected      LineOrigin
		expectedError bool
	}{
		{
			name:     "quoted file name",
			output:   "ac90ebac 3 4 1\nfilename \"caf\\303\\251.txt\"\n\tline\n",
			expected: LineOrigin{Hash: "ac90ebac", Path: "café.txt", Line: 3},
		},
		{
			name:          "no file name",
			output:        "ac90ebac 3 4 1\n\tline\n",
			expectedError: true,
		},
		{
			name:          "garbled first line",
			output:        "fatal: no such path\n",
			expectedError: true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			origin, err := parseLineOrigin(s.output)
			if s.expectedError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expected, origin)
		})
	}
}
