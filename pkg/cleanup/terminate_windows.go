package cleanup

import (
	"os"
	"syscall"
)

// terminate ends lazygit after sig. Windows sends nothing but the SIGTERM that
// Go makes of a closed console window, a logoff, or a shutdown; it ends the
// process after a few seconds anyway.
func terminate(syscall.Signal) {
	os.Exit(1)
}
