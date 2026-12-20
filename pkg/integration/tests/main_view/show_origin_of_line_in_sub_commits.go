package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInSubCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line of the diff of a commit in the sub-commits panel, which selects the commit there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "one\nTwo\nthree\n")
		shell.Commit("03")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Lines(
				Contains("03").IsSelected(),
				Contains("02"),
				Contains("01"),
				Contains("first"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-TWO")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			Lines(
				Contains("03"),
				Contains("02").IsSelected(),
				Contains("01"),
				Contains("first"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+TWO"),
			)

		t.Views().Commits().
			Lines(
				Contains("first").IsSelected(),
			)
	},
})
