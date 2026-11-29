package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepTheHeaderOnScreenWhenGoingToAFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going to a file in hunk mode keeps the file's header on screen, even when its first hunk doesn't fit below it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       23,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("aaa.txt", "one\n")
		shell.Commit("one")

		// A new file with more lines than fit in the view below its header.
		lines := make([]string, 13)
		for i := range lines {
			lines[i] = fmt.Sprintf("bbb%02d", i+1)
		}
		shell.UpdateFileAndAdd("aaa.txt", "ONE\n")
		shell.CreateFileAndAdd("bbb.txt", strings.Join(lines, "\n")+"\n")
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-one"),
				Contains("+ONE"),
			).
			// The next file begins just below the view, so going to it brings its
			// header to the top. The view stays there, although the file's hunk is
			// cut off at the bottom.
			Press(keys.Main.NextFile).
			SelectedLines(
				Contains("+bbb01"),
				Contains("+bbb02"),
				Contains("+bbb03"),
				Contains("+bbb04"),
				Contains("+bbb05"),
				Contains("+bbb06"),
				Contains("+bbb07"),
				Contains("+bbb08"),
				Contains("+bbb09"),
				Contains("+bbb10"),
				Contains("+bbb11"),
				Contains("+bbb12"),
				Contains("+bbb13"),
			).
			TopVisibleLine(Contains("diff --git a/bbb.txt b/bbb.txt")).
			Press(keys.Main.PrevFile).
			SelectedLines(
				Contains("-one"),
				Contains("+ONE"),
			).
			TopVisibleLine(Contains("diff --git a/aaa.txt b/aaa.txt")).
			// This time the header of the next file is on screen already, and its hunk
			// begins on screen too. The view scrolls to show more of the hunk, but
			// only until the header is at the top.
			Press(keys.Main.NextFile).
			SelectedLine(Contains("+bbb01")).
			/* EXPECTED:
			TopVisibleLine(Contains("diff --git a/bbb.txt b/bbb.txt"))
			ACTUAL: */
			TopVisibleLine(Contains("diff --git a/aaa.txt b/aaa.txt"))
	},
})
