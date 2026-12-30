package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FindMatchingDiffLineOnlyWhereItApplies = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Finding the line that matches the selected line is refused for a context line and for a range of lines, and says so if no line matches",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file.txt", "one\nsomething else\nthree\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals(" one")).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Disabled: Select an added line or a deleted line"))

		t.Views().Main().
			NavigateToLine(Equals("-two")).
			Press(keys.Universal.ToggleRangeSelect).
			NavigateToLine(Equals("+something else")).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("Disabled: Select a single line"))

		t.Views().Main().
			Press(keys.Universal.ToggleRangeSelect).
			SelectedLines(
				Equals("+something else"),
			).
			Press(keys.Main.FindMatchingDiffLine)

		t.ExpectToast(Equals("No line on the other side of the diff is similar to this line"))
	},
})
