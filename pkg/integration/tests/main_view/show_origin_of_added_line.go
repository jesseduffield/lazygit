package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfAddedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of an added line that replaces lines: of the lines that its change replaces, the most similar one is blamed. Pressing the key again goes back further in the history of the line.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "alpha = 1\nbeta = 2\ngamma = 3\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "alpha = 1\nbeta = 22\ngamma = 3\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "alpha = 1\nbeta = 22\ngamma = 33\n")
		shell.Commit("03")
		// All lines change, so that they are in one change block, in which the
		// line at the place of beta is gamma
		shell.UpdateFileAndAdd("file.txt", "gamma = 333\nalpha = 111\nbeta = 222\n")
		shell.Commit("04")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("04").IsSelected(),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals("+beta = 222")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("04"),
				Contains("03"),
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+beta = 22"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("04"),
				Contains("03"),
				Contains("02"),
				Contains("01").IsSelected(),
			)

		// The first commit adds the file, so its lines replace none
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+beta = 2"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: This line was added in the diff shown here"))
	},
})
