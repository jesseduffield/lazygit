package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PushWhileCheckingOutBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Push while another branch is being checked out",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.NewBranch("feature")

		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
		shell.SetBranchUpstream("feature", "origin/feature")

		// add a commit so that there is something to push
		shell.EmptyCommit("two")
		shell.Checkout("master")

		shared.HoldCheckouts(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master ✓").IsSelected(),
				Contains("feature ↑1"),
			).
			SelectNextItem()

		t.PressWithoutWaitingForIdle(keys.Universal.Select)
		shared.WaitUntilCheckoutIsHeld(t)
		t.PressWithoutWaitingForIdle(keys.Universal.Push)

		shared.ReleaseHeldGitCommands(t)

		t.ExpectToast(Equals("Disabled: You cannot push or pull while a branch is being checked out"))

		t.Views().Branches().
			Lines(
				Contains("feature ↑1").IsSelected(),
				Contains("master ✓"),
			)
	},
})
