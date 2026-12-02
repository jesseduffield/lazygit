package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FastForwardBranchCheckedOutDuringFetch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Fast-forward a branch that is checked out outside of lazygit while its upstream branch is being fetched",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("file2", "two\n")
		shell.Commit("two")
		shell.CreateFileAndAdd("file3", "three\n")
		shell.Commit("three")

		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("feature", "origin/feature")

		// remove the two commits so that there is something to fast-forward to
		shell.HardReset("HEAD~2")
		shell.Checkout("master")

		shell.CreateFile(".git/upload-pack-with-checkout", `#!/bin/sh
git checkout -q feature
exec git upload-pack "$@"
`)
		shell.MakeExecutable(".git/upload-pack-with-checkout")
		shell.SetConfig("remote.origin.uploadpack", ".git/upload-pack-with-checkout")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature ↓2"),
			).
			SelectNextItem().
			Press(keys.Branches.FastForward)

		/* EXPECTED:
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Cannot fast-forward 'feature' because it was checked out or switched away from while its upstream branch was being fetched")).
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("feature ↓2").IsSelected(),
				Contains("master"),
			)

		t.Views().Files().
			Focus().
			Press(keys.Universal.Refresh).
			IsEmpty()
		ACTUAL: */
		t.Views().Branches().
			Lines(
				Contains("feature ✓").IsSelected(),
				Contains("master"),
			)

		t.Views().Files().
			Focus().
			Press(keys.Universal.Refresh).
			Lines(
				Equals("▼ /"),
				Equals("  D  file2"),
				Equals("  D  file3"),
			)
	},
})
