package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowCommitMessageOnlyWhereItApplies = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Showing the commit message is offered only over the diff of a commit, and only for the files of a commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\n")
		shell.Commit("first commit")
		shell.UpdateFile("file.txt", "one\nTWO\n")
		shell.Stash("stash entry")
		shell.UpdateFile("file.txt", "ONE\ntwo\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Over the diff of a commit, the menu lists the command
		t.Views().Commits().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Tap(func() {
				t.Views().Menu().
					Content(Contains("Show commit message"))
			}).
			Cancel()

		t.Views().Files().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Tap(func() {
				// Jumping to a file is offered over any diff, so a menu that lists
				// it would list this command too if it were offered here
				t.Views().Menu().
					Content(Contains("Jump to file")).
					Content(DoesNotContain("Show commit message"))
			}).
			Cancel()

		t.Views().Main().
			Press(keys.Universal.ShowCommitMessage)

		t.ExpectToast(Equals("Disabled: Only available for commits"))

		t.Views().Stash().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Tap(func() {
				t.Views().Menu().
					Content(Contains("Jump to file")).
					Content(DoesNotContain("Show commit message"))
			}).
			Cancel()

		t.Views().Main().
			Press(keys.Universal.ShowCommitMessage)

		t.ExpectToast(Equals("Disabled: Only available for commits"))

		t.Views().Stash().
			Focus().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Tap(func() {
				t.Views().Menu().
					Content(Contains("Toggle file tree view")).
					Content(DoesNotContain("Show commit message"))
			}).
			Cancel()

		t.Views().CommitFiles().
			Press(keys.Universal.ShowCommitMessage)

		t.ExpectToast(Equals("Disabled: Only available for commits"))
	},
})
