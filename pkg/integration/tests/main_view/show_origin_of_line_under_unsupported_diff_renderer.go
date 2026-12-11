package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineUnderUnsupportedDiffRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line under a diff renderer whose output can't be acted on; the diff of the commit that last changed the line is git's own too, so that the line can be selected in it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// `cat -n` numbers every line, which pushes the +/- column off the start of
		// it, and it says nothing about what it is rendering
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: "cat -n"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals("-two")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("second commit"),
				Contains("first commit").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+two"),
			)
	},
})
