package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ToggleWholeFileContext = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Toggle between showing whole files and the diff context size, keeping the line you were looking at in place",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 100)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%03d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")

		// Three hunks at either end, with a long stretch of unchanged lines between
		// them.
		for _, i := range []int{5, 15, 25, 75, 85, 95} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Main.NextHunk).
			Press(keys.Main.NextHunk).
			SelectedLines(
				Contains("-line025"),
			).
			// The selected line is on screen row 12.
			SelectedLineIdx(26).
			OriginY(14).
			Press(keys.Universal.ToggleWholeFileInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Showing whole files"))
			}).
			// The unchanged lines above it push it five lines further into the diff,
			// and the view follows it, so it stays on row 12 (31 - 19).
			SelectedLines(
				Contains("-line025"),
			).
			SelectedLineIdx(31).
			OriginY(19).
			// Go to a place where every line on the screen is outside the hunks.
			NavigateToLine(Contains(" line060")).
			NavigateToLine(Contains(" line048")).
			SelectedLineIdx(55).
			OriginY(46).
			// Increasing the context size while whole files are shown goes back to
			// the size from before, without increasing it.
			Press(keys.Universal.IncreaseContextInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 3"))
			}).
			// None of the lines on the screen are left. The nearest line that is
			// left is the last one of the hunk above, which goes on the row right
			// above the one the selected line was on (30 - 22 = 8), and the next hunk
			// starts on row 9.
			SelectedLines(
				Contains(" line028"),
			).
			SelectedLineIdx(30).
			OriginY(22).
			Press(keys.Universal.ToggleWholeFileInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Showing whole files"))
			}).
			SelectedLines(
				Contains(" line028"),
			).
			SelectedLineIdx(35).
			OriginY(27).
			// Decreasing it does the same.
			Press(keys.Universal.DecreaseContextInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 3"))
			}).
			SelectedLines(
				Contains(" line028"),
			).
			SelectedLineIdx(30).
			OriginY(22).
			// Now that whole files are no longer shown, the key changes the size again.
			Press(keys.Universal.DecreaseContextInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 2"))
			})
	},
})
