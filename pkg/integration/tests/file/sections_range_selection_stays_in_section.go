package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsRangeSelectionStaysInSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, a range selection can't extend into the other section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("alpha", "one\n")
		shell.CreateFileAndAdd("bravo", "one\n")
		shell.CreateFileAndAdd("charlie", "one\n")
		shell.CreateFileAndAdd("delta", "one\n")
		shell.Commit("one")

		shell.UpdateFile("alpha", "two\n")
		shell.UpdateFile("bravo", "two\n")
		shell.UpdateFileAndAdd("charlie", "two\n")
		shell.UpdateFileAndAdd("delta", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M alpha").IsSelected(),
				Equals("M bravo"),
				Equals("─── Staged changes"),
				Equals("M charlie"),
				Equals("M delta"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			SelectNextItem().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M alpha").IsSelected(),
				Equals("M bravo").IsSelected(),
				Equals("─── Staged changes"),
				Equals("M charlie"),
				Equals("M delta"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Universal.RangeSelectUp).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M alpha"),
				Equals("M bravo"),
				Equals("─── Staged changes"),
				Equals("M charlie").IsSelected(),
				Equals("M delta"),
			).
			Press(keys.Universal.RangeSelectDown).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M alpha"),
				Equals("M bravo"),
				Equals("─── Staged changes"),
				Equals("M charlie").IsSelected(),
				Equals("M delta").IsSelected(),
			)
	},
})
