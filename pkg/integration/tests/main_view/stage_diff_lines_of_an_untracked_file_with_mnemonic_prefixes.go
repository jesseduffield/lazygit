package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageDiffLinesOfAnUntrackedFileWithMnemonicPrefixes = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage a line of an untracked file from the focused main view when diff.mnemonicPrefix is set",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFile("file1", "one\ntwo\nthree\n")

		shell.SetConfig("diff.mnemonicPrefix", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("?? file1").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		// The same prefixes as in the diff of a tracked file, and as in the diff that
		// git shows for this file once it is added with --intent-to-add.
		t.Views().Main().
			IsFocused().
			ContainsLines(
				/* EXPECTED:
				Equals("diff --git i/file1 w/file1"),
				ACTUAL: */
				Equals("diff --git 1/file1 2/file1"),
			).
			SelectedLines(
				Contains("+one"),
			).
			PressPrimaryAction()

		t.Views().Files().Lines(
			Contains("AM file1"),
		)
	},
})
