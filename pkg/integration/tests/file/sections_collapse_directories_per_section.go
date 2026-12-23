package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsCollapseDirectoriesPerSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, each section collapses its directories separately",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/file", "one\n")
		shell.CreateFileAndAdd("other", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("dir/file", "one\nstaged\n")
		shell.UpdateFile("dir/file", "one\nstaged\nunstaged\n")
		shell.UpdateFileAndAdd("other", "one\nstaged\n")
		shell.UpdateFile("other", "one\nstaged\nunstaged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  M other"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  M other"),
			).
			// Go to the directory in the staged section
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectNextItem().
			SelectedLine(Contains("dir")).
			PressEnter().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  M other"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  ▶ dir").IsSelected(),
				Equals("  M other"),
			).
			// Collapsing all keeps the selection in its section
			Press(keys.Files.CollapseAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▶ /"),
				Equals("─── Staged changes"),
				Equals("▶ /").IsSelected(),
			).
			Press(keys.Files.ExpandAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  M other"),
				Equals("─── Staged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  ▼ dir"),
				Equals("    M file"),
				Equals("  M other"),
			)
	},
})
