package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpForwardFromTheFilesPanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After going back to a jump from the files panel, going forward again works both from the diff of the files panel and from the panel itself",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n")
		shell.Commit("02")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("03")
		shell.UpdateFile("file.txt", "1\ntwo //\n3\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("file.txt")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			SelectedLines(
				Contains("-two"),
			).
			Press(keys.Universal.JumpForward)

		t.Views().Commits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			PressEscape()

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.JumpForward)

		t.Views().Commits().
			SelectedLine(Contains("02"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			)
	},
})
