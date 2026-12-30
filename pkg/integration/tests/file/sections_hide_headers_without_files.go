package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsHideHeadersWithoutFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, the section headers are only shown while there are files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			IsEmpty()

		t.Shell().CreateFile("file", "content\n")
		t.GlobalPress(keys.Files.RefreshFiles)

		// An empty section still has its header
		t.Views().Files().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("? file").IsSelected(),
				Equals("─── Staged changes"),
			)
	},
})
