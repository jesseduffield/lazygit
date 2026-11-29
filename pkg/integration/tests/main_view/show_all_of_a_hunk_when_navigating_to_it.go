package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowAllOfAHunkWhenNavigatingToIt = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going to a hunk scrolls the view so that as much of the hunk as fits is on screen",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = true
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 80)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")

		// A hunk of ten added lines, the last of them too long for the view, so that
		// the hunk takes up eleven of the view's fourteen rows. It sits between two
		// short hunks, one near the top of the diff and one far below it.
		added := make([]string, 10)
		for i := range added {
			added[i] = fmt.Sprintf("added%02d", i+1)
		}
		added[9] += " " + strings.Repeat("word ", 20)
		changed := append([]string{}, lines[:6]...)
		changed = append(changed, added...)
		changed = append(changed, lines[6:]...)
		changed[1] = "LINE02"
		changed[69] = "LINE60"
		shell.UpdateFile("file1", strings.Join(changed, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-line02"),
				Contains("+LINE02"),
			).
			TopVisibleLine(Contains("diff --git a/file1 b/file1")).
			// The long hunk begins on the last two rows of the view. Going to it
			// scrolls the view until all of the hunk is on screen.
			Press(keys.Main.NextHunk).
			SelectedLines(
				Contains("+added01"),
				Contains("+added02"),
				Contains("+added03"),
				Contains("+added04"),
				Contains("+added05"),
				Contains("+added06"),
				Contains("+added07"),
				Contains("+added08"),
				Contains("+added09"),
				Contains("+added10"),
			).
			/* EXPECTED:
			TopVisibleLine(Contains(" line04")).
			ACTUAL: */
			TopVisibleLine(Contains("diff --git a/file1 b/file1")).
			Press(keys.Main.NextHunk).
			SelectedLines(
				Contains("-line60"),
				Contains("+LINE60"),
			).
			// Going back up to the long hunk puts its first line in the middle of the
			// view, as for any jump to a line above the view. The hunk is taller than
			// half the view, so the view scrolls on until all of it is on screen.
			Press(keys.Main.PrevHunk).
			SelectedLines(
				Contains("+added01"),
				Contains("+added02"),
				Contains("+added03"),
				Contains("+added04"),
				Contains("+added05"),
				Contains("+added06"),
				Contains("+added07"),
				Contains("+added08"),
				Contains("+added09"),
				Contains("+added10"),
			).
			/* EXPECTED:
			TopVisibleLine(Contains(" line04"))
			ACTUAL: */
			TopVisibleLine(Contains(" line01"))
	},
})
