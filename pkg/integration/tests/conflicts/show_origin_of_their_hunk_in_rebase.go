package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a rebase: the commit that the rebase stopped at, as the conflict entry in the commits panel. Going back selects the hunk again.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree feature\n4\n5\n")
		shell.Commit("change three on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n")
		shell.Commit("change three on master")
		shell.Checkout("feature")
		shell.RunCommandExpectError([]string{"git", "rebase", "master"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("<-- CONFLICT --- change three on feature"),
				Contains("─── Commits"),
				Contains("unrelated change on feature"),
				Contains("change three on master"),
				Contains("add file"),
			)

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- change three on feature"))

		// From there, the origin of the line that it replaces
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("add file"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+3"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			)
	},
})
