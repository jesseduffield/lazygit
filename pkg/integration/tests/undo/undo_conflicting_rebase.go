package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoConflictingRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a rebase that was continued after resolving conflicts",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "base content")
		shell.Commit("base")
		shell.NewBranch("topic")
		shell.UpdateFileAndAdd("file", "topic content")
		shell.Commit("topic commit 1")
		shell.CreateFileAndAdd("other-file", "content")
		shell.Commit("topic commit 2")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file", "master content")
		shell.Commit("master commit")
		shell.Checkout("topic")
		shell.RunCommandExpectError([]string{"git", "rebase", "master"})
		shell.UpdateFileAndAdd("file", "resolved content")
		shell.ContinueRebase()
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains("topic commit 2").IsSelected(),
				Contains("topic commit 1"),
				Contains("master commit"),
				Contains("base"),
			).
			Press(keys.Universal.Undo).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Undo")).
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					Confirm()
			}).
			Lines(
				Contains("topic commit 2").IsSelected(),
				Contains("topic commit 1"),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()

		t.Views().Commits().
			Press(keys.Universal.Redo).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Redo")).
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					Confirm()
			}).
			Lines(
				Contains("topic commit 2").IsSelected(),
				Contains("topic commit 1"),
				Contains("master commit"),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()
	},
})
