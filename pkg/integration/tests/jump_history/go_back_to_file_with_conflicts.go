package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GoBackToFileWithConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going back to a line of the unstaged changes of a file that has merge conflicts by now focuses the merge conflicts view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo feature\n3\n")
		shell.Commit("change on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo master\n3\n")
		shell.Commit("change on master")
		shell.UpdateFile("file.txt", "1\ntwo\n3\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains(" M file.txt").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two master"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two master"),
			)

		t.Shell().
			RunCommand([]string{"git", "checkout", "--", "file.txt"}).
			RunCommandExpectError([]string{"git", "merge", "feature"})
		t.GlobalPress(keys.Universal.Refresh)

		t.Views().Files().
			Lines(
				Contains("UU file.txt"),
			)

		t.Views().Main().
			Press(keys.Universal.JumpBack)

		t.Views().Files().
			SelectedLine(Contains("UU file.txt"))

		t.Views().MergeConflicts().
			IsFocused()
	},
})
