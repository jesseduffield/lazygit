package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsStageAllAndUnstageAll = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, the stage-all command stages everything in the unstaged section and unstages everything in the staged section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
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
		// In the staged section, this unstages everything, including the staged
		// changes of the file that has unstaged ones too
		t.Views().Files().
			IsFocused().
			NavigateToLine(Equals("M staged")).
			Press(keys.Files.ToggleStagedAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both"),
				Equals("M staged").IsSelected(),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
			)

		// In the unstaged section, it stages everything
		t.Views().Files().
			Press(keys.Files.ToggleStagedAll).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("M both"),
				Equals("M staged").IsSelected(),
				Equals("M unstaged"),
			)
	},
})
