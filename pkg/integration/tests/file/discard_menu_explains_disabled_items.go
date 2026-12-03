package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardMenuExplainsDisabledItems = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The discard menu says why discarding only some of the changes isn't offered",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("staged", "original\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("staged", "changed\n")
		shell.CreateFile("untracked", "new\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M  staged"),
				Equals("  ?? untracked"),
			).
			NavigateToLine(Contains("untracked")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Discard changes")).
					Select(Contains("Discard all changes")).
					Tooltip(Contains("Discard all changes in 'untracked', whether they are staged or not.")).
					Select(Contains("Discard only unstaged changes")).
					Tooltip(Contains("Disabled: There are no staged changes, so this would be the same as discarding all changes.")).
					Select(Contains("Discard only staged changes")).
					Tooltip(Contains("Disabled: There are no staged changes to discard.")).
					Cancel()
			}).
			NavigateToLine(Contains("staged")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Discard changes")).
					Select(Contains("Discard only unstaged changes")).
					Tooltip(Contains("Disabled: There are no unstaged changes to discard.")).
					Select(Contains("Discard only staged changes")).
					Tooltip(Contains("Disabled: There are no unstaged changes, so this would be the same as discarding all changes.")).
					Cancel()
			})
	},
})
