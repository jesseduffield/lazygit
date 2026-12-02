package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FastForwardBranchSwitchedAwayFromDuringFetch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Fast-forward the checked-out branch, and switch to another branch outside of lazygit while its upstream branch is being fetched",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.NewBranch("other")
		shell.Checkout("master")
		shell.CreateFileAndAdd("file2", "two\n")
		shell.Commit("two")
		shell.CreateFileAndAdd("file3", "three\n")
		shell.Commit("three")

		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")

		// remove the two commits so that there is something to fast-forward to
		shell.HardReset("HEAD~2")

		shell.CreateFile(".git/upload-pack-with-checkout", `#!/bin/sh
git checkout -q other
exec git upload-pack "$@"
`)
		shell.MakeExecutable(".git/upload-pack-with-checkout")
		shell.SetConfig("remote.origin.uploadpack", ".git/upload-pack-with-checkout")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master ↓2").IsSelected(),
				Contains("other"),
			).
			Press(keys.Branches.FastForward)

		/* EXPECTED:
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Cannot fast-forward 'master' because it was checked out or switched away from while its upstream branch was being fetched")).
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("other"),
				Contains("master ↓2"),
			)

		t.Views().Commits().
			Lines(
				Contains("one"),
			)
		ACTUAL: */
		t.Views().Branches().
			Lines(
				Contains("other"),
				Contains("master ↓2"),
			)

		t.Views().Commits().
			Lines(
				Contains("three"),
				Contains("two"),
				Contains("one"),
			)
	},
})
