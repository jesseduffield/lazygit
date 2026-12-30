package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkInRevert = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of an empty hunk on their side of a conflict in a revert: the reverted commit added the lines that our side changes, so the revert deletes them; select the conflict entry, and the deleted lines in its diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "a\nb\nd\ne\n")
		shell.Commit("add file")
		shell.UpdateFileAndAdd("file.txt", "a\nb\nc\nd\ne\n")
		shell.Commit("add c")
		shell.UpdateFileAndAdd("file.txt", "a\nb\nc changed\nd\ne\n")
		shell.Commit("change c")
		shell.RunCommandExpectError([]string{"git", "revert", "--no-edit", "HEAD~1"})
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
			SelectedLine(Contains("<-- CONFLICT --- add c"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-c"),
			)
	},
})
