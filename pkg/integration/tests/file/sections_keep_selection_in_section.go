package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsKeepSelectionInSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, the selection stays in its section when the selected file leaves it, until the section is empty",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("alpha", "one\n")
		shell.CreateFileAndAdd("bravo", "one\n")
		shell.CreateFileAndAdd("charlie", "one\n")
		shell.CreateFileAndAdd("delta", "one\n")
		shell.Commit("one")

		shell.UpdateFile("alpha", "two\n")
		shell.UpdateFile("bravo", "two\n")
		shell.UpdateFile("charlie", "two\n")
		shell.UpdateFileAndAdd("delta", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  M alpha"),
				Equals("  M bravo"),
				Equals("  M charlie"),
				Equals("─── Staged changes"),
				Equals("M delta"),
			).
			NavigateToLine(Contains("bravo")).
			PressPrimaryAction().
			// The next file of the section takes bravo's place
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /"),
				Equals("  M alpha"),
				Equals("  M charlie").IsSelected(),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  M bravo"),
				Equals("  M delta"),
			).
			PressPrimaryAction().
			// There is no next file, so the one before is selected
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M alpha").IsSelected(),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  M bravo"),
				Equals("  M charlie"),
				Equals("  M delta"),
			).
			PressPrimaryAction().
			// The section is empty now, so the selection follows the file
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  M alpha").IsSelected(),
				Equals("  M bravo"),
				Equals("  M charlie"),
				Equals("  M delta"),
			)
	},
})
