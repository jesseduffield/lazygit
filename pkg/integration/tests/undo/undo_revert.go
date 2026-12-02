package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoRevert = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a revert",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("base")
		shell.CreateFileAndAdd("file", "content")
		shell.Commit("commit to revert")
		shell.Revert("HEAD")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains(`Revert "commit to revert"`).IsSelected(),
				Contains("commit to revert"),
				Contains("base"),
			).
			Press(keys.Universal.Undo).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Undo")).
					/* EXPECTED:
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					ACTUAL: */
					Content(MatchesRegexp(`Are you sure you want to soft reset to '.*'\?`)).
					Confirm()
			}).
			Lines(
				/* EXPECTED:
				Contains("commit to revert").IsSelected(),
				Contains("base"),
				ACTUAL: */
				Contains("base").IsSelected(),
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
				/* EXPECTED:
				Contains(`Revert "commit to revert"`).IsSelected(),
				Contains("commit to revert"),
				Contains("base"),
				ACTUAL: */
				Contains("commit to revert").IsSelected(),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()
	},
})
