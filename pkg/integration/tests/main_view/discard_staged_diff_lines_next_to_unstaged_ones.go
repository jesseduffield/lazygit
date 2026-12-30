package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardStagedDiffLinesNextToUnstagedOnes = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding a staged hunk that has an unstaged change in the same place says it can't, before asking",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("file1", "one\nSTAGED\ntwo\nthree\nfour\nfive\n")
		shell.UpdateFile("file1", "one\nSTAGED\ntwo\nUNSTAGED\nthree\nfour\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("MM file1").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("+STAGED"),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Can't discard the staged changes of 'file1', because there are unstaged changes in the same place. Stage or discard those first.")).
			Confirm()

		t.Views().Files().Lines(
			Contains("MM file1"),
		)
		t.FileSystem().FileContent("file1", Equals("one\nSTAGED\ntwo\nUNSTAGED\nthree\nfour\nfive\n"))
	},
})
