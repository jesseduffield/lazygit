package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfHunkNotAvailable = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show origin of hunk isn't available for the base of a conflict, nor for their side of a conflict whose origin lazygit can't tell, such as that of a stash pop; our side still works there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("merge.conflictStyle", "diff3")
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.UpdateFile("file.txt", "1\ntwo stashed\n3\n")
		shell.Stash("change two")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo committed\n3\n")
		shell.Commit("change two")
		shell.RunCommandExpectError([]string{"git", "stash", "pop"})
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
				Contains("|||||||"),
				Equals("2"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Not available for the base of a conflict"))
			}).
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("two stashed"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Lazygit can't tell where the lines of this side of the conflict came from"))
			}).
			SelectPreviousItem().
			SelectPreviousItem().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("two committed"),
				Contains("|||||||"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change two"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two committed"),
			)
	},
})
