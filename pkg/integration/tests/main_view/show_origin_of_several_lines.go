package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfSeveralLines = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a hunk and of a range of context lines whose lines were last changed by different commits: the commit that changed one of them most recently is selected",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\nfive\n6\n7\n8\n9\n")
		shell.Commit("03")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\nfive\n6\nseven\n8\n9\n")
		shell.Commit("04")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3-5\n6\nseven\n8\n9\n")
		shell.Commit("05")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("05").IsSelected(),
				Contains("04"),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			).
			Press(keys.Universal.FocusMainView)

		// The deleted lines of the hunk were last changed by 02, 01 and 03
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-three"),
				Contains("-4"),
				Contains("-five"),
				Contains("+3-5"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("05"),
				Contains("04"),
				Contains("03").IsSelected(),
				Contains("02"),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			Lines(
				Contains("05").IsSelected(),
				Contains("04"),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			)

		// The context lines were last changed by 01 and 04
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-three"),
			).
			NavigateToLine(Equals(" 6")).
			Press(keys.Universal.ToggleRangeSelect).
			NavigateToLine(Equals(" seven")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("05"),
				Contains("04").IsSelected(),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+seven"),
			)
	},
})
