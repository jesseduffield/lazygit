package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsDiscardUnstagedChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, discarding in the unstaged section discards the unstaged changes of the selected rows, after asking",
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
		shell.CreateFile("untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both").IsSelected(),
				Equals("M unstaged"),
				Equals("? untracked"),
				Equals("─── Staged changes"),
				Equals("M both"),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Equals("Are you sure you want to discard the unstaged changes in 'both'? This can't be undone.")).
					Confirm()
			}).
			// The staged changes are kept
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M unstaged").IsSelected(),
				Equals("? untracked"),
				Equals("─── Staged changes"),
				Equals("M both"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the unstaged changes")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("M both").IsSelected(),
			)

		t.FileSystem().FileContent("both", Equals("one\nstaged\n"))
		t.FileSystem().FileContent("unstaged", Equals("one\n"))
		t.FileSystem().PathNotPresent("untracked")
	},
})
