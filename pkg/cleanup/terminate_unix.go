//go:build !windows

package cleanup

import (
	"os/signal"
	"syscall"
)

// terminate ends lazygit with sig, so that the process that waits for it sees
// that sig terminated it
func terminate(sig syscall.Signal) {
	signal.Reset(sig)
	_ = syscall.Kill(syscall.Getpid(), sig)
	select {}
}
