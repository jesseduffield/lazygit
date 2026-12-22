package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsStatusFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, showing only staged or only unstaged files leaves the other section empty",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("both", "one\n")
		shell.CreateFileAndAdd("staged", "one\n")
		shell.CreateFileAndAdd("unstaged", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("both", "one\nstaged\n")
		shell.UpdateFile("both", "one\nstaged\nunstaged\n")
		shell.UpdateFileAndAdd("staged", "one\nstaged\n")
		shell.UpdateFile("unstaged", "one\nunstaged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  M both"),
				Equals("  M unstaged"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  M both"),
				Equals("  M staged"),
			).
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("Show only staged files")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  M both"),
				Equals("  M staged"),
			).
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("Show only unstaged files")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  M both"),
				Equals("  M unstaged"),
				Equals("─── Staged changes"),
			)
	},
})
