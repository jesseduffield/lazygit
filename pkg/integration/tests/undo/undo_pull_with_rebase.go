package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoPullWithRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo/redo a pull that rebases the local commits",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("base")
		shell.CreateFileAndAdd("remote-file", "content")
		shell.Commit("remote commit")
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
		shell.HardReset("HEAD^")
		shell.CreateFileAndAdd("local-file-1", "content")
		shell.Commit("local commit 1")
		shell.CreateFileAndAdd("local-file-2", "content")
		shell.Commit("local commit 2")
		shell.SetConfig("pull.rebase", "true")
		shell.Pull()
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
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("base"),
				ACTUAL: */
				Contains("local commit 1").IsSelected(),
				Contains("remote commit"),
				Contains("base"),
			)

		t.Views().Files().
			/* EXPECTED:
			IsEmpty()
			ACTUAL: */
			Lines(
				Equals("A  local-file-2"),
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
				Contains("local commit 2").IsSelected(),
				Contains("local commit 1"),
				Contains("remote commit"),
				Contains("base"),
			)

		t.Views().Files().
			IsEmpty()
	},
})
