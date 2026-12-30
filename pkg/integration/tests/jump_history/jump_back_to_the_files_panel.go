package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackToTheFilesPanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going back to a jump from the files panel selects the commit that the commits panel had selected then, and the line in the diff of the files panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("02")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("03")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n4\n5\n6\n7\neight\n9\n")
		shell.UpdateFile("file.txt", "1\ntwo //\n3\n4\n5\n6\n7\neight\n9\n")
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

		t.Views().Files().
			SelectedLine(Contains("file.txt"))

		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			SelectedLines(
				Contains("-two"),
			).
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			NavigateToLine(Contains("-8")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("01"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+8"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Secondary().
			IsFocused().
			Title(Equals("Staged changes")).
			SelectedLines(
				Contains("-8"),
			)
	},
})
