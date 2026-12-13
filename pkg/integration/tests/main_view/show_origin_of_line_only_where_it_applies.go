package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineOnlyWhereItApplies = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Showing the origin of a line is refused for lines that have none to show, and over diffs whose lines it can't trace",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\nfour\n")
		shell.Commit("second commit")
		shell.UpdateFile("file.txt", "one\nTWO\nTHREE\nfour\n")
		shell.Stash("stash entry")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		// The line replaces none
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+four")).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: This line was added in the diff shown here"))

		t.Views().Main().
			NavigateToLine(Contains("@@")).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: Select a deleted line or a context line"))

		// The pane previewing the custom patch shows the patch's lines at the
		// numbers that the patch gives them
		t.Views().Main().
			NavigateToLine(Contains("-two")).
			PressPrimaryAction().
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: Not available for the custom patch"))

		t.Common().ResetCustomPatch()

		// A stash entry is in no list that has the commits before it, so the
		// command isn't offered there
		t.Views().Stash().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-three")).
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Tap(func() {
				// Jumping to a file is offered over any diff, so a menu that lists
				// it would list this command too if it were offered here
				t.Views().Menu().
					Content(Contains("Jump to file")).
					Content(DoesNotContain("Show origin of line"))
			}).
			Cancel()

		t.Views().Main().
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: Not available for this diff"))

		// In diffing mode, the main view shows a diff against another ref
		t.Views().Commits().
			Focus().
			Press(keys.Universal.DiffingMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Diffing")).
			Select(MatchesRegexp(`Diff \w+`)).
			Confirm()

		t.Views().Commits().
			SelectNextItem().
			SelectedLine(Contains("first commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-TWO")).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Disabled: Not available in diffing mode"))
	},
})
