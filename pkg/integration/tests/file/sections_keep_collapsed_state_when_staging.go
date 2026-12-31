package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsKeepCollapsedStateWhenStaging = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, directories stay collapsed or expanded when they move to the other section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir1/file", "one\n")
		shell.CreateFileAndAdd("dir2/file", "one\n")
		shell.Commit("one")

		shell.UpdateFile("dir1/file", "one\nunstaged\n")
		shell.UpdateFile("dir2/file", "one\nunstaged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Equals("  ▼ dir1")).
			PressEnter().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  ▶ dir1").IsSelected(),
				Equals("  ▼ dir2"),
				Equals("    M file"),
				Equals("─── Staged changes"),
			).
			Press(keys.Files.ToggleStagedAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  ▶ dir1").IsSelected(),
				Equals("  ▼ dir2"),
				Equals("    M file"),
			).
			// A change in the staged section is carried back
			PressEnter().
			Press(keys.Files.ToggleStagedAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  ▼ dir1").IsSelected(),
				Equals("    M file"),
				Equals("  ▼ dir2"),
				Equals("    M file"),
				Equals("─── Staged changes"),
			).
			// The same goes for the root item
			NavigateToLine(Equals("▼ /")).
			PressEnter().
			PressPrimaryAction().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("▶ /").IsSelected(),
			)
	},
})
