package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackAfterJumpingFromAnotherCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After a jump, moving to another commit and jumping from there keeps the place that the first jump landed on in the history",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\nseven\n8\n9\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nfive\n6\nseven\n8\n9\n")
		shell.Commit("03")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nfive\n6\nSEVEN\n8\n9\n")
		shell.Commit("04")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nFIVE\n6\nSEVEN\n8\n9\n")
		shell.Commit("05")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("05")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-five")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			SelectPreviousItem().
			SelectedLine(Contains("04")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-seven")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("04"))

		// Some terminals send alt+b for option+left
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-seven"),
			).
			Press(config.NewKeybinding("<alt+b>"))

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("05"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-five"),
			).
			Press(keys.Universal.JumpBack).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: There is no jump to go back from"))
			})
	},
})
