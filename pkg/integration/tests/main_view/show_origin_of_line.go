package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a deleted line and of a context line of a commit's diff: the commit that last changed the line is selected, and so is the line in that commit's diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n")
		shell.Commit("02")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("03")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nFIVE\n6\n7\n8\n9\n")
		shell.Commit("04")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("04").IsSelected(),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			).
			Press(keys.Universal.FocusMainView)

		// Of the hunk that is selected, the deleted line is the one whose origin is
		// shown
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-five"),
				Contains("+FIVE"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("04"),
				Contains("03"),
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			NavigateToLine(Equals(" 4")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("04"),
				Contains("03"),
				Contains("02"),
				Contains("01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+4"),
			)
	},
})
