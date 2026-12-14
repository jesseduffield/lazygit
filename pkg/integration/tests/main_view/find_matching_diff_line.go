package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FindMatchingDiffLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Find the line on the other side of a diff that matches the selected line, for a block that was moved to another file and indented more; pressing the key again goes through the matches and back",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "start a\nx {\n\tone\n}\ny {\n\ttwo\n}\nend a\n")
		shell.CreateFileAndAdd("b.txt", "start b\nend b\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("a.txt", "start a\nend a\n")
		shell.UpdateFileAndAdd("b.txt", "start b\n\ty {\n\t\ttwo\n\t}\nend b\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		// Both closing braces match; the one whose neighbors match too comes
		// first
		t.Views().Main().
			IsFocused().
			NavigateToLine(MatchesRegexp(`^\+\s+}$`)).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Match 1 of 2"))

		t.Views().Main().
			ContainsLines(
				MatchesRegexp(`^-\s+two$`),
				Equals("-}").IsSelected(),
				Equals(" end a"),
			).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Match 2 of 2"))

		t.Views().Main().
			ContainsLines(
				MatchesRegexp(`^-\s+one$`),
				Equals("-}").IsSelected(),
				Equals("-y {"),
			).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Back at the line where the search started"))

		t.Views().Main().
			ContainsLines(
				MatchesRegexp(`^\+\s+two$`),
				MatchesRegexp(`^\+\s+}$`).IsSelected(),
				Equals(" end b"),
			)

		// A deleted line is matched with an added line
		t.Views().Main().
			NavigateToLine(Equals("-y {")).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Match 1 of 1"))

		t.Views().Main().
			SelectedLines(
				MatchesRegexp(`^\+\s+y \{$`),
			)
	},
})
