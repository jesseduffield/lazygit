package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CloseTheGapWhenIgnoringWhitespaceRemovesTheScreen = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ignoring whitespace where that takes every line on screen out of the diff puts the nearest lines it kept next to where you were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 200)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%03d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")

		// Real changes above and below a long stretch of whitespace-only ones, each
		// far enough from the next to be a hunk of its own.
		for _, i := range []int{5, 15, 25, 35, 45, 155, 165, 175, 185, 195} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		for i := 60; i <= 140; i++ {
			lines[i-1] = " " + lines[i-1]
		}
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-line080")).
			// The selected line is on screen row 21, and every line on the screen is
			// part of the whitespace-only hunk.
			SelectedLineIdx(73).
			OriginY(52).
			Press(keys.Universal.ToggleWhitespaceInDiffView).
			// Ignoring whitespace takes that hunk out of the diff. The nearest line
			// left is the last one of the hunk above, which was off screen. It goes
			// on the row right above the one the selected line was on, and the hunk
			// below follows on that row.
			SelectedLines(
				Contains(" line048"),
			).
			SelectedLineIdx(48).
			OriginY(28)
	},
})
