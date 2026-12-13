package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PullWhileCheckingOutBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pull while another branch is being checked out",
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
		shell.SetBranchUpstream("master", "origin/master")
		shell.SetBranchUpstream("feature", "origin/feature")

		// remove the two commits so that there is something to pull
		shell.HardReset("HEAD~2")
		shell.Checkout("master")

		shared.HoldCheckouts(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master ✓").IsSelected(),
				Contains("feature ↓2"),
			).
			SelectNextItem()

		t.PressWithoutWaitingForIdle(keys.Universal.Select)
		shared.WaitUntilCheckoutIsHeld(t)
		t.PressWithoutWaitingForIdle(keys.Universal.Pull)

		shared.ReleaseHeldGitCommands(t)

		t.ExpectToast(Equals("Disabled: You cannot push or pull while a branch is being checked out"))

		t.Views().Branches().
			Lines(
				Contains("feature ↓2").IsSelected(),
				Contains("master ✓"),
			)
	},
})
