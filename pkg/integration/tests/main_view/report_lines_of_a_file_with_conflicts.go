package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ReportLinesOfAFileWithConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Staging, discarding or editing lines of a file with merge conflicts in the diff of its directory shows an error",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// A renderer that states which line of the file each row of its diff shows, for
		// the diff of a file with conflicts too. It ignores its input and prints this one.
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: `printf '\033]1717;1\007'; ` +
				`printf '\033]1717;1;f;;;file1\007file1\n'; ` +
				`printf '\033]1717;1;c;4;;file1\007  The\n'; ` +
				`printf '\033]1717;1;a;6;;file1\007 +First Change\n'; ` +
				`printf '\033]1717;1;a;8;;file1\007+ Second Change\n'; ` +
				`cat >/dev/null`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shared.CreateMergeConflictFiles(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		expectError := func() {
			t.ExpectPopup().Alert().
				Title(Equals("Error")).
				Content(Equals("Can't stage or discard individual lines of 'file1', because it has merge conflicts. Resolve them, and then stage the whole file.")).
				Confirm()
		}

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  UU file1"),
				Equals("  UU file2"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("First Change"),
			).
			PressPrimaryAction().
			Tap(expectError).
			Press(keys.Universal.Remove).
			Tap(expectError).
			Press(keys.Main.EditSelectHunk).
			Tap(expectError)

		t.Views().Files().Lines(
			Equals("▼ /").IsSelected(),
			Equals("  UU file1"),
			Equals("  UU file2"),
		)
	},
})
