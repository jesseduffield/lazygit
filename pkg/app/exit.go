package app

import (
	"log"
	"os"

	"github.com/jesseduffield/lazygit/pkg/cleanup"
)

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
// deferred calls that do that otherwise.
func exit(code int) {
	cleanup.Run()
	os.Exit(code)
}
