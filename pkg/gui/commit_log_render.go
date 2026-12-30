package gui

import (
	"io"
	"sync"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// The number of commits that the render of a log of commits reads from git
// before it has the UI thread lay them out
const commitLogBatchSize = 100

// newCommitLogTask renders a log of commits that lazygit lays out itself into
// view. Its prefix may be laid out to the width of the view, so the task is
// created after the layout, as those of commands are.
func (gui *Gui) newCommitLogTask(view *gocui.View, task *types.RenderCommitLogTask) error {
	gui.renderAfterLayout(view, func(reservation tasks.TaskReservation, width int) error {
		spec := renderSpec{view: view, width: width}
		return gui.newTaskForRender(reservation, spec, task.Prefix, task.Key, gui.commitLogRender(task))
	})

	return nil
}

// commitLogRender produces the lines of a log of commits on a goroutine of its
// own, and hands them to the task through a pipe. The goroutine reads the
// commits from git, and has the UI thread lay them out, as it lays out the
// lists of commits: what a row looks like depends on state that the UI thread
// owns, such as the theme.
func (gui *Gui) commitLogRender(task *types.RenderCommitLogTask) runRender {
	return func(spec renderSpec) (startRender, onCloseRender) {
		var reader *io.PipeReader
		start := func() (tasks.Cmd, io.Reader) {
			// See the matching call in plainRender
			spec.view.SetContentWidth(spec.width)

			r, w := io.Pipe()
			reader = r
			cmd := &commitLogCmd{
				key:  task.Key,
				stop: make(chan struct{}),
				done: make(chan struct{}),
			}
			go utils.Safe(func() {
				defer close(cmd.done)
				gui.writeCommitLog(task, w, cmd.stop)
			})
			return cmd, r
		}

		onClose := func() {
			// Closing the reader makes the goroutine's next write fail, so that
			// it stops reading commits from git
			if reader != nil {
				reader.Close()
				reader = nil
			}
		}

		return start, onClose
	}
}

// writeCommitLog writes the rows of the log into w, until the log ends or the
// reader of w closes the pipe. Closing stop makes git stop, also while it is
// still looking for the first commit to output.
func (gui *Gui) writeCommitLog(task *types.RenderCommitLogTask, w *io.PipeWriter, stop <-chan struct{}) {
	defer w.Close()

	var batch []*models.Commit
	var writeErr error
	writeRows := func(logEnded bool) {
		var rows []string
		if err := gui.g.OnUIThreadAndWait(func() {
			rows = task.LayOutRows(batch, logEnded)
		}); err != nil {
			writeErr = err
			return
		}
		batch = nil

		for _, row := range rows {
			if _, err := io.WriteString(w, row+"\n"); err != nil {
				writeErr = err
				return
			}
		}
	}

	err := task.StreamCommits(stop, func(commit *models.Commit) bool {
		batch = append(batch, commit)
		if len(batch) == commitLogBatchSize {
			writeRows(false)
		}
		return writeErr != nil
	})
	if writeErr != nil {
		return
	}

	if err != nil {
		// Such as an unknown ref. If the render was stopped, nobody reads this.
		_, _ = io.WriteString(w, err.Error())
		return
	}

	writeRows(true)
}

// commitLogCmd stands for the goroutine that produces a log of commits, in
// the place of the command whose output a task reads
type commitLogCmd struct {
	key      string
	stop     chan struct{}
	stopOnce sync.Once
	done     chan struct{}
}

var _ tasks.Cmd = &commitLogCmd{}

func (self *commitLogCmd) Wait() error {
	<-self.done
	return nil
}

func (self *commitLogCmd) String() string {
	return self.key
}

func (self *commitLogCmd) Terminate() error {
	self.stopOnce.Do(func() { close(self.stop) })
	return nil
}
