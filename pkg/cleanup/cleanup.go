// Package cleanup removes what lazygit leaves behind, such as its temp dir,
// when a signal terminates it. That happens when the terminal that lazygit
// runs in closes (SIGHUP, or SIGTERM on Windows), when another process asks it
// to quit (SIGTERM), or when the user presses ctrl+c before the UI has started
// (SIGINT), for example while lazygit asks whether to create a repo.
package cleanup

import (
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

var (
	mutex    sync.Mutex
	cleanups []func()

	// Gets SIGINT until StopHandlingInterrupts is called
	interrupts = make(chan os.Signal, 1)
)

// OnTermination registers f to run when a signal terminates lazygit, if
// HandleTerminationSignals was called. The functions run in the reverse order
// of their registration, like deferred calls. f mustn't depend on the UI
// thread, which may be blocked, or busy with what f cleans up.
func OnTermination(f func()) {
	mutex.Lock()
	defer mutex.Unlock()

	cleanups = append(cleanups, f)
}

// HandleTerminationSignals runs the functions that OnTermination registers
// when lazygit gets SIGHUP or SIGTERM, or SIGINT until StopHandlingInterrupts
// is called. Afterwards, lazygit quits as the signal would make it quit.
func HandleTerminationSignals() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGTERM)
	signal.Notify(interrupts, syscall.SIGINT)
	go utils.Safe(func() {
		var sig os.Signal
		select {
		case sig = <-signals:
		case sig = <-interrupts:
		}
		runCleanups()
		terminate(sig.(syscall.Signal))
	})
}

// StopHandlingInterrupts lets SIGINT do again what it did before
// HandleTerminationSignals. Call it once the UI has taken over the terminal.
// From then on, ctrl+c is a key for the UI, or for a program that lazygit runs
// in its terminal, which gets the SIGINT that lazygit gets.
func StopHandlingInterrupts() {
	signal.Stop(interrupts)
}

func runCleanups() {
	mutex.Lock()
	defer mutex.Unlock()

	for _, f := range slices.Backward(cleanups) {
		f()
	}
}
