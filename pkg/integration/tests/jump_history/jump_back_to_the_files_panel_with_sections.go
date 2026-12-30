package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackToTheFilesPanelWithSections = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, going back to a jump from the staged changes of a file selects the file's row in the staged section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("01")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\neight\n9\n")
		shell.UpdateFile("file.txt", "1\ntwo\n3\n4\n5\n6\n7\neight\n9\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M file.txt").IsSelected(),
				Equals("─── Staged changes"),
				Equals("M file.txt"),
			).
			SelectNextItem().
			Press(keys.Universal.FocusMainView)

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

		t.Views().Files().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M file.txt"),
				Equals("─── Staged changes"),
				Equals("M file.txt").IsSelected(),
			)

		t.Views().Secondary().
			IsFocused().
			Title(Equals("Staged changes")).
			SelectedLines(
				Contains("-8"),
			)
	},
})
