package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsTabWithoutRowInOtherSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, tab in the focused main view leaves the other section alone if it has no row of the selected file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/staged", "one\n")
		shell.CreateFileAndAdd("dir/unstaged", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("dir/staged", "one\nstaged\n")
		shell.UpdateFile("dir/unstaged", "one\nunstaged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ dir").IsSelected(),
				Equals("  M unstaged"),
				Equals("─── Staged changes"),
				Equals("▼ dir"),
				Equals("  M staged"),
			).
			SelectNextItem().
			SelectNextItem().
			PressEnter().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ dir"),
				Equals("  M unstaged"),
				Equals("─── Staged changes"),
				Equals("▶ dir").IsSelected(),
			).
			SelectPreviousItem().
			PressEnter()

		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("+unstaged")).
			Press(keys.Universal.TogglePanel).
			IsFocused()

		// The directory in the staged section stays collapsed
		t.Views().Files().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ dir"),
				Equals("  M unstaged").IsSelected(),
				Equals("─── Staged changes"),
				Equals("▶ dir"),
			)
	},
})
