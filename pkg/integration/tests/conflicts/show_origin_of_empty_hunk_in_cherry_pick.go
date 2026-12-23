package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkInCherryPick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of an empty hunk on their side of a conflict in a cherry-pick: the commit being picked deleted the lines that our side changes, so select the conflict entry, and the deleted lines in its diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "a\nb\nc\nd\ne\n")
		shell.Commit("add file")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("file.txt", "a\nb\ne\n")
		shell.Commit("delete c and d")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "a\nb\nc master\nd\ne\n")
		shell.Commit("change c on master")
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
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
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- delete c and d"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-c"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains(">>>>>>>"),
			)
	},
})
