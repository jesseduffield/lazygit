package gui

import (
	"os"

	"github.com/samber/lo"
)

// writeFocusStateFile writes "focused" or "unfocused" to the file that an
// editor integration names in the LAZYGIT_FOCUS_STATE_FILE environment
// variable. Lazygit writes it at startup and whenever its terminal gains or
// loses the focus. Editors don't tell their extensions which part of the window
// has the focus, but an integration may need to know whether lazygit has it,
// for example to decide whether a key that toggles lazygit hides it or focuses
// it.
//
// The new content replaces the file in one step, so that the integration never
// reads a half-written file. It isn't synced to disk: this runs on the UI
// thread whenever the focus changes, and the file is of no use after a crash.
func (gui *Gui) writeFocusStateFile(focused bool) {
	if gui.focusStateFile == "" {
		return
	}

	content := lo.Ternary(focused, "focused", "unfocused")

	tempFile := gui.focusStateFile + ".tmp"
	err := os.WriteFile(tempFile, []byte(content), 0o644)
	if err == nil {
		err = os.Rename(tempFile, gui.focusStateFile)
	}
	if err != nil {
		// Only log it. The user can't do anything about it, and the integration
		// may have removed the file's directory already, for example because
		// it replaces this lazygit with a new one.
		gui.c.Log.Errorf("Failed to write the focus state file: %v", err)
	}
}
