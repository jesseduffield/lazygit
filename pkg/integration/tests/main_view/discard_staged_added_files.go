package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardStagedAddedFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding all staged lines of an added file deletes it, unless it has unstaged changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Gui.SkipDiscardChangeWarning = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base", "base\n")
		shell.Commit("one")

		shell.CreateFileAndAdd("newA", "a\n")
		shell.CreateFileAndAdd("newB", "b\n")
		shell.UpdateFile("newB", "b\nmore\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("▼ /").IsSelected(),
				Contains("A  newA"),
				Contains("AM newB"),
			).
			NavigateToLine(Contains("newB")).
			Press(keys.Universal.FocusMainView)

		// The unstaged change of newB is a change to what the staged addition brings, so
		// the addition can't be discarded on its own.
		t.Views().Main().
			IsFocused().
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("+b"),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Can't discard the staged changes of 'newB', because there are unstaged changes in the same place. Stage or discard those first.")).
			Confirm()

		t.Views().Secondary().
			IsFocused().
			PressEscape()

		// newA has nothing unstaged, so it goes away; with the warning turned off, this
		// doesn't ask.
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("newA")).
			Press(keys.Universal.FocusMainView)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("+a"),
			).
			Press(keys.Universal.Remove)

		t.Views().Files().Lines(
			Contains("AM newB"),
		)
		t.FileSystem().PathNotPresent("newA")
	},
})
