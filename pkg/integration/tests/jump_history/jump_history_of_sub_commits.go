package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpHistoryOfSubCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The sub-commits panel has a jump history of its own, which it forgets when it is opened again",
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
			SelectedLine(Contains("03")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-TWO")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().SubCommits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-TWO"),
			).
			Press(keys.Universal.JumpForward)

		t.Views().SubCommits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+TWO"),
			).
			PressEscape()

		t.Views().SubCommits().
			IsFocused().
			PressEscape()

		// The jumps were the sub-commits panel's
		t.Views().Commits().
			Focus().
			Press(keys.Universal.JumpBack)

		t.ExpectToast(Equals("Disabled: There is no jump to go back from"))

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.ExpectToast(Equals("Disabled: There is no jump to go back from"))
	},
})
