package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineNotInTheList = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line that was last changed by a commit that the commits panel doesn't show, because it filters by author",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.SetAuthor("Someone Else", "someone.else@example.com")
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first commit")
		shell.SetAuthor("Me", "me@example.com")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Universal.FilteringMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Filtering")).
			Select(Contains("Enter author to filter by")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Enter author:")).
			Type("Me").
			SuggestionLines(Equals("Me <me@example.com>")).
			ConfirmFirstSuggestion()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("second commit").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-two")).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(MatchesRegexp(`^The commit that last changed this line \([0-9a-f]+\) is not in the list of commits$`))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			)
	},
})
