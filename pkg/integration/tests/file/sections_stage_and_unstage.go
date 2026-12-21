package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsStageAndUnstage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, the primary action stages a row of the unstaged section and unstages a row of the staged section",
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
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both").IsSelected(),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
				Equals("M both"),
				Equals("M staged"),
			)

		t.Views().Options().Content(Contains("Stage: <space>"))

		// Unstaging the staged half of a file that has unstaged changes too leaves
		// all of its changes unstaged, rather than staging them
		t.Views().Files().
			NavigateToLine(Equals("M staged")).
			SelectPreviousItem().
			SelectedLine(Contains("both"))

		t.Views().Options().Content(Contains("Unstage: <space>"))

		t.Views().Files().
			PressPrimaryAction().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both"),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
				Equals("M staged").IsSelected(),
			)

		t.Views().Files().
			PressPrimaryAction().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both"),
				Equals("M staged").IsSelected(),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
			)

		t.Views().Files().
			NavigateToLine(Contains("both")).
			PressPrimaryAction().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M staged").IsSelected(),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
				Equals("M both"),
			)
	},
})
