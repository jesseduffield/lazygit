package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoPullWithConflictingRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a pull whose rebase was continued after resolving conflicts",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.39.0"),
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "base content")
		shell.Commit("base")
		shell.UpdateFileAndAdd("file", "remote content")
		shell.Commit("remote commit")
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
		shell.HardReset("HEAD^")
		shell.UpdateFileAndAdd("file", "local content")
		shell.Commit("local commit 1")
		shell.CreateFileAndAdd("other-file", "content")
		shell.Commit("local commit 2")
		shell.SetConfig("pull.rebase", "true")
		shell.RunCommandExpectError([]string{"git", "pull", "--no-edit"})
		shell.UpdateFileAndAdd("file", "resolved content")
		shell.ContinueRebase()
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("remote commit"),
				Contains("base"),
			).
			Press(keys.Universal.Undo).
			/* EXPECTED:
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Undo")).
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					Confirm()
			}).
			*/
			Lines(
				/* EXPECTED:
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("base"),
				ACTUAL: */
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("remote commit"),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()

		t.Views().Commits().
			Press(keys.Universal.Redo).
			/* EXPECTED:
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Redo")).
					Content(MatchesRegexp(`Are you sure you want to hard reset to '.*'\? An auto-stash will be performed if necessary\.`)).
					Confirm()
			}).
			*/
			Lines(
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("remote commit"),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()
	},
})
