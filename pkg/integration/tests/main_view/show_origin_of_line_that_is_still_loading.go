package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineThatIsStillLoading = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line that was last changed by a commit that the commits panel is still loading; the commit is selected once it arrives",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first")
		shell.NewBranch("side")
		shell.CreateNEmptyCommits(400)
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("origin")
		// The commits of the side branch come before the origin in the commits
		// panel, but blaming the line doesn't have to go through them
		shell.Merge("side")
		shell.UpdateFileAndAdd("file.txt", "one\nTwo\nthree\n")
		shell.Commit("last")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("last")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-TWO")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Footer(Equals("403 of 404")).
			SelectedLine(Contains("origin"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+TWO"),
			)
	},
})
