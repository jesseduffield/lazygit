package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of lines of a file that was renamed, and whose lines moved",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n")
		shell.Commit("commit-01")
		shell.RunCommand([]string{"git", "mv", "old.txt", "new.txt"})
		shell.UpdateFileAndAdd("new.txt", "1\nx\ny\n2\n3\n4\n5\n6\n7\nEIGHT\n9\n10\n")
		shell.Commit("commit-02")
		shell.UpdateFileAndAdd("new.txt", "1\nx\ny\n2\n3\n4\n5\n6\n7\neight\n9\n10\n")
		shell.Commit("commit-03")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The line is line 9 of new.txt, and it was line 7 of old.txt when it was
		// added
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("commit-01"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals(" 7")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+7"),
			).
			PressEscape()

		// The diff of the commit that renamed the file deletes line 8 of old.txt.
		// A context line after the lines that it inserts was at another place in
		// old.txt too.
		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-8")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+8"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals(" 6")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+6"),
			)
	},
})
