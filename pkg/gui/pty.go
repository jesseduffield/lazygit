package gui

import (
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/sirupsen/logrus"
)

func (gui *Gui) desiredPtySize(view *gocui.View) (cols, rows uint16) {
	return uint16(gui.renderWidth(view)), uint16(view.InnerHeight())
}

// ptyCmd adapts an oscommands.StartedPty result into the tasks.Cmd shape.
// On Windows the original *exec.Cmd was never Start()ed, so we go through
// the explicit Process handle rather than cmd.Process.
type ptyCmd struct {
	cmd     *exec.Cmd
	process *os.Process
	wait    func() error
}

func (p ptyCmd) Wait() error      { return p.wait() }
func (p ptyCmd) String() string   { return p.cmd.String() }
func (p ptyCmd) Terminate() error { return oscommands.TerminateProcessGracefully(p.process) }

// ptyRender runs the command in a pseudo-terminal. git invokes the stdin filter
// named by GIT_PAGER only when it talks to a terminal, and a renderer reads the
// width it lays out to off it.
//
// Must be called on the UI thread: it reads the view's dimensions, which the
// layout writes.
func (gui *Gui) ptyRender(spec renderSpec) (startRender, onCloseRender) {
	view := spec.view
	cmd := spec.cmd

	// git runs the stdin filter itself, as the pager it is told about here.
	// Named even when there is none, so that git doesn't reach for the user's
	// core.pager instead.
	cmd.Env = append(cmd.Env, "GIT_PAGER="+spec.stdinFilter)

	cols, rows := gui.desiredPtySize(view)

	var pty io.ReadCloser
	start := func() (tasks.Cmd, io.Reader) {
		// The pty (and diff renderer) wrap to this width; apply it here, on the
		// task's goroutine once the previous task has stopped, so it doesn't
		// race that task's writes (see View.SetContentWidth).
		view.SetContentWidth(spec.width)

		startedCmd, p := startCmdInPty(cmd, cols, rows, gui.c.Log)
		pty = p
		return startedCmd, p
	}

	onClose := func() {
		if pty != nil {
			pty.Close()
			pty = nil
		}
	}

	return start, onClose
}

// startCmdInPty starts cmd in a pseudo-terminal of the given size, and returns
// the command along with the pty to read its output from, in the shape that
// NewCmdTask expects from its start func. If the command can't be started, the
// returned reader provides the error instead, so that the view shows what went
// wrong where the output would have been.
func startCmdInPty(cmd *exec.Cmd, cols, rows uint16, log *logrus.Entry) (tasks.Cmd, io.ReadCloser) {
	sp, err := oscommands.StartPty(cmd, cols, rows)
	if err != nil {
		log.Error(err)
		return tasks.ExecCmd{Cmd: cmd}, io.NopCloser(strings.NewReader(err.Error()))
	}

	return ptyCmd{cmd: cmd, process: sp.Process, wait: sp.Wait}, sp.Pty
}
