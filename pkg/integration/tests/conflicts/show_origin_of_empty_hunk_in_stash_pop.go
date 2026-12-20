package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkInStashPop = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show origin of hunk isn't available for an empty hunk on our side of a conflict whose base lazygit can't tell, such as that of a stash pop",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "a\nb\nc\n")
		shell.Commit("add file")
		shell.UpdateFile("file.txt", "a\nb stashed\nc\n")
		shell.Stash("change b")
		shell.UpdateFileAndAdd("file.txt", "a\nc\n")
		shell.Commit("delete b")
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
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: Lazygit can't tell where the lines of this side of the conflict came from"))
	},
})
