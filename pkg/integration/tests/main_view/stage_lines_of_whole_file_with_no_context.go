package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageLinesOfWholeFileWithNoContext = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Lines can be staged while whole files are shown, even with a diff context size of 0",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffContextSize = 0
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\nTWO\nthree\nFOUR\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			PressPrimaryAction()

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Staging or unstaging changes is not possible with a diff context size of 0.")).
			Confirm()

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.ToggleWholeFileInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Showing whole files"))
			}).
			NavigateToLine(Contains("-two")).
			Press(keys.Universal.ToggleRangeSelect).
			NavigateToLine(Contains("+TWO")).
			PressPrimaryAction()

		t.Views().Secondary().
			Content(Contains("-two").Contains("+TWO").DoesNotContain("FOUR"))

		// The line just staged is a context line of the unstaged diff now.
		t.Views().Main().
			Content(Contains(" TWO").Contains("-four").Contains("+FOUR").DoesNotContain("+TWO"))
	},
})
