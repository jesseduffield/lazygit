package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardStagedRangeSpanningFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding staged lines of several files does nothing if one of them has unstaged changes in the same place",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("fileA", "a\n")
		shell.CreateFileAndAdd("fileB", "b\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("fileA", "a\nfromA\n")
		shell.UpdateFileAndAdd("fileB", "b\nfromB\n")
		shell.UpdateFile("fileB", "b\nfromB\nunstagedB\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("▼ /").IsSelected(),
				Contains("M  fileA"),
				Contains("MM fileB"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("+fromA"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			NavigateToLine(Contains("+fromB")).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Can't discard the staged changes of 'fileB', because there are unstaged changes in the same place. Stage or discard those first.")).
			Confirm()

		// fileA could have been discarded, but isn't.
		t.Views().Files().Lines(
			Contains("▼ /"),
			Contains("M  fileA"),
			Contains("MM fileB"),
		)
		t.FileSystem().FileContent("fileA", Equals("a\nfromA\n"))
	},
})
