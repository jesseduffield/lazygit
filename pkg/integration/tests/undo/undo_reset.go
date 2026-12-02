package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoReset = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a hard reset",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("base")
		shell.CreateFileAndAdd("file", "content")
		shell.Commit("commit to reset away")
		shell.HardReset("HEAD^")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains("base").IsSelected(),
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
				Contains("commit to reset away").IsSelected(),
				Contains("base"),
			)

		t.Views().Files().
			/* EXPECTED:
			IsEmpty()
			ACTUAL: */
			Lines(
				Equals("D  file"),
			)

		t.Views().Commits().
			Press(keys.Universal.Redo).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Redo")).
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					Confirm()
			}).
			Lines(
				Contains("base").IsSelected(),
			)

		t.Views().Files().
			IsEmpty()
	},
})
