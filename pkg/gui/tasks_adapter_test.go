package gui

import (
	"bytes"
	"io"
	"os/exec"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestStartCmdWithPipeWhenPipeCannotBeCreated(t *testing.T) {
	cmd := exec.Command("non-existent-command")
	// Assigning stdout up front makes cmd.StdoutPipe fail. This happens in
	// practice on the Unix pty fallback path: a failed pty start can leave
	// the tty assigned to the command's stdout.
	cmd.Stdout = &bytes.Buffer{}

	_, r := startCmdWithPipe(cmd, utils.NewDummyLog())

	// NewCmdTask's scanner panics on a nil reader, so startCmdWithPipe must
	// not return one even when it can't create the pipe.
	assert.NotNil(t, r)
}

func TestStartCmdWithPipeWhenCmdCannotBeStarted(t *testing.T) {
	startErr := exec.Command("non-existent-command").Start()
	assert.Error(t, startErr)

	_, r := startCmdWithPipe(exec.Command("non-existent-command"), utils.NewDummyLog())

	output, _ := io.ReadAll(r)
	/* EXPECTED:
	assert.Equal(t, startErr.Error(), string(output))
	ACTUAL: */
	assert.Equal(t, "", string(output))
}

func TestStartCmdInPtyWhenCmdCannotBeStarted(t *testing.T) {
	_, startErr := oscommands.StartPty(exec.Command("non-existent-command"), 80, 24)
	assert.Error(t, startErr)

	_, r := startCmdInPty(exec.Command("non-existent-command"), 80, 24, utils.NewDummyLog())

	output, _ := io.ReadAll(r)
	/* EXPECTED:
	assert.Equal(t, startErr.Error(), string(output))
	ACTUAL: */
	assert.Equal(t, "", string(output))
}
