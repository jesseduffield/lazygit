package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FastForwardBranchWhileCheckingItOut = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Fast-forward a branch while it is being checked out",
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

		shared.HoldFetches(shell)
		shared.HoldCheckouts(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature ↓2"),
			).
			SelectNextItem()

		t.PressWithoutWaitingForIdle(keys.Universal.Select)
		shared.WaitUntilCheckoutIsHeld(t)
		t.PressWithoutWaitingForIdle(keys.Branches.FastForward)

		shared.ReleaseHeldGitCommands(t)

		/* EXPECTED:
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Cannot fast-forward 'feature' while it is being checked out")).
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("feature ↓2").IsSelected(),
				Contains("master"),
			)

		t.Views().Files().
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
