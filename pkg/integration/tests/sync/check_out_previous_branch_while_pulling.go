package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CheckOutPreviousBranchWhilePulling = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Check out the previous branch while the current one is being pulled",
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

		// remove the two commits so that there is something to pull
		shell.HardReset("HEAD~2")

		shared.HoldFetches(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master ↓2").IsSelected(),
				Contains("other"),
			)

		t.PressWithoutWaitingForIdle(keys.Universal.Pull)
		// Wait until the pull has decided which branch it pulls
		shared.WaitUntilFetchIsHeld(t)
		t.PressWithoutWaitingForIdle(keys.Branches.CheckoutPreviousBranch)

		shared.ReleaseHeldGitCommands(t)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("You cannot checkout another branch while pulling the current branch")).
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("master ✓").IsSelected(),
				Contains("other"),
			)
	},
})
