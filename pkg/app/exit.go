package app

import (
	"fmt"
	"log"
	"os"
	"runtime/debug"

	"github.com/jesseduffield/lazygit/pkg/cleanup"
	"golang.org/x/term"
)

// If this environment variable is set to anything but an empty string,
// lazygit waits for a key before it quits with an error. An editor that runs
// lazygit in a terminal of its own sets it, so that the terminal doesn't close
// before the user has read the error message.
const pauseOnErrorEnvVar = "LAZYGIT_PAUSE_ON_ERROR"

// fatal is like log.Fatal, but quits lazygit through exit.
func fatal(v ...any) {
	log.Print(v...)
	exit(1)
}

// fatalf is like log.Fatalf, but quits lazygit through exit.
func fatalf(format string, v ...any) {
	log.Printf(format, v...)
	exit(1)
}

// exit quits lazygit with the given exit code. It removes what lazygit
// removes when it quits normally, such as its temp dir; os.Exit skips the
// deferred calls that do that otherwise. If the code isn't 0 and the
// LAZYGIT_PAUSE_ON_ERROR environment variable is set, it waits for a key
// before it quits.
func exit(code int) {
	cleanup.Run()
	if code != 0 && os.Getenv(pauseOnErrorEnvVar) != "" {
		waitForKey()
	}
	os.Exit(code)
}

// waitForKey asks the user to press a key and returns when they have. It
// returns right away if stdin isn't a terminal, since nobody can press a key
// then.
func waitForKey() {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return
	}

	fmt.Print("\nPress any key to continue...")
	state, err := term.MakeRaw(fd)
	_, _ = os.Stdin.Read(make([]byte, 1))
	if err == nil {
		_ = term.Restore(fd, state)
	}
	fmt.Println()
}

// waitForKeyOnPanic lets the user read a panic of the main goroutine before
// lazygit quits, if the LAZYGIT_PAUSE_ON_ERROR environment variable is set. It
// prints the panic and its stack, and quits through exit with exit code 2, as
// the Go runtime does. Defer it at the start of the main goroutine.
//
// A panic on another goroutine still quits right away. If it waited for a key,
// the main goroutine would go on running the UI in the meantime.
func waitForKeyOnPanic() {
	if os.Getenv(pauseOnErrorEnvVar) == "" {
		return
	}

	if r := recover(); r != nil {
		fmt.Fprintf(os.Stderr, "panic: %v\n\n%s", r, debug.Stack())
		exit(2)
	}
}
