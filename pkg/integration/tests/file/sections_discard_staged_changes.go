package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsDiscardStagedChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, discarding in the staged section discards the staged changes of the selected rows from both the index and the working tree, after asking, and says so first if it can't",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("blocked", "one\n")
		shell.CreateFileAndAdd("both", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.CreateFileAndAdd("staged", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("blocked", "one\nstaged\n")
		shell.UpdateFile("blocked", "one\nstaged\nunstaged\n")
		shell.UpdateFileAndAdd("both", "staged\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.UpdateFile("both", "staged\n2\n3\n4\n5\n6\n7\n8\nunstaged\n")
		shell.UpdateFileAndAdd("staged", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M blocked").IsSelected(),
				Equals("M both"),
				Equals("─── Staged changes"),
				Equals("M blocked"),
				Equals("M both"),
				Equals("M staged"),
			).
			// The staged changes of this file can't be discarded without its
			// unstaged ones, which it says before asking
			NavigateToLine(Equals("M staged")).
			SelectPreviousItem().
			SelectPreviousItem().
			SelectedLine(Contains("blocked")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Alert().
					Title(Equals("Error")).
					Content(Equals("Can't discard the staged changes of 'blocked', because there are unstaged changes in the same place. Stage or discard those first.")).
					Confirm()
			}).
			SelectNextItem().
			SelectedLine(Contains("both")).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the staged changes in 'both, staged' from both the index and the working tree?")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M blocked"),
				Equals("M both"),
				Equals("─── Staged changes"),
				Equals("M blocked").IsSelected(),
			)

		// The unstaged changes are kept
		t.FileSystem().FileContent("both", Equals("1\n2\n3\n4\n5\n6\n7\n8\nunstaged\n"))
		t.FileSystem().FileContent("staged", Equals("one\n"))
		t.FileSystem().FileContent("blocked", Equals("one\nstaged\nunstaged\n"))
	},
})
