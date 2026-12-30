package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackAndForward = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Go back and forward through the jumps to the origins of lines; each of them selects the commit again, focuses the diff, and selects the line again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("commit-01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n")
		shell.Commit("commit-02")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("commit-03")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nFIVE\n6\n7\n8\n9\n")
		shell.Commit("commit-04")
		shell.CreateFileAndAdd("another.txt", "another\n")
		shell.Commit("commit-05")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.JumpBack).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: There is no jump to go back from"))
			}).
			NavigateToLine(Contains("commit-04")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-five")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("commit-02"))

		// Look at a commit next to the one that the jump landed on, then go back
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			SelectPreviousItem().
			SelectedLine(Contains("commit-03")).
			Press(keys.Universal.JumpBack).
			SelectedLine(Contains("commit-04"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-five"),
			).
			PressEscape()

		// Look at a commit next to that one too, then go forward
		t.Views().Commits().
			IsFocused().
			SelectPreviousItem().
			SelectedLine(Contains("commit-05")).
			Press(keys.Universal.JumpForward).
			SelectedLine(Contains("commit-02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			Press(keys.Universal.JumpForward).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: There is no jump to go forward to"))
			}).
			// A second jump from the commit that the first one landed on goes
			// further back
			NavigateToLine(Equals(" 4")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("commit-01"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+4"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("commit-02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals(" 4"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("commit-04"))

		// Some terminals send alt+f for option+right
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-five"),
			).
			Press(keys.Universal.JumpForward).
			Press(config.NewKeybinding("<alt+f>"))

		t.Views().Commits().
			SelectedLine(Contains("commit-01"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+4"),
			)
	},
})
