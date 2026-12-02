package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a merge",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("base")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("feature-file", "feature content")
		shell.Commit("feature commit")
		shell.Checkout("master")
		shell.CreateFileAndAdd("master-file", "master content")
		shell.Commit("master commit")
		shell.Merge("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains("Merge branch 'feature'").IsSelected(),
				Contains("feature commit"),
				Contains("master commit"),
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
				Contains("master commit").IsSelected(),
				Contains("base"),
				ACTUAL: */
				Contains("base").IsSelected(),
			)

		t.Views().Files().
			/* EXPECTED:
			IsEmpty()
			ACTUAL: */
			Lines(
				Equals("▼ /"),
				Equals("  A  feature-file"),
				Equals("  A  master-file"),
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
				/* EXPECTED:
				Contains("Merge branch 'feature'").IsSelected(),
				Contains("feature commit"),
				Contains("master commit"),
				Contains("base"),
				ACTUAL: */
				Contains("master commit").IsSelected(),
				Contains("base"),
			)

		t.Views().Files().
			/* EXPECTED:
			IsEmpty()
			ACTUAL: */
			Lines(
				Equals("A  feature-file"),
			)
	},
})
