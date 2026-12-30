package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsTabSelectsRowInOtherSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, tab in the focused main view selects the file's row in the other section, and shows the other side of its diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("both", "one\n")
		shell.CreateFileAndAdd("unstaged", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("both", "one\nstaged\n")
		shell.UpdateFile("both", "one\nstaged\nunstaged\n")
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
			).
			PressEnter()

		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			SelectedLines(Contains("+unstaged")).
			Press(keys.Universal.TogglePanel)

		t.Views().Files().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both"),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
				Equals("M both").IsSelected(),
			)

		t.Views().Main().IsInvisible()
		t.Views().Secondary().
			IsFocused().
			Title(Equals("Staged changes")).
			SelectedLines(Contains("+staged")).
			Press(keys.Universal.TogglePanel)

		t.Views().Files().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both").IsSelected(),
				Equals("M unstaged"),
				Equals("─── Staged changes"),
				Equals("M both"),
			)

		t.Views().Secondary().IsInvisible()
		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			SelectedLines(Contains("+unstaged")).
			PressEscape()

		// A file without staged changes has no row in the staged section, so tab
		// does nothing
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("unstaged")).
			PressEnter()

		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("+unstaged")).
			Press(keys.Universal.TogglePanel).
			IsFocused().
			Title(Equals("Unstaged changes"))

		t.Views().Files().
			SelectedLine(Contains("unstaged"))
	},
})
