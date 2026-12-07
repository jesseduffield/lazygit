package app

import (
	"log"
	"os"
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

// exit quits lazygit with the given exit code.
func exit(code int) {
	os.Exit(code)
}
