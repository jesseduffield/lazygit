package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RequestRejectedWhileInputIsBlocked = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A running lazygit rejects a request to show the origin of a line while an operation that blocks input is in progress",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\n")
		shell.Commit("one")
		shell.CreateFileAndAdd("other.txt", "two\n")
		shell.Commit("two")

		shared.HoldCommits(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("two").IsSelected(),
				Contains("one"),
			).
			Press(keys.Commits.RevertCommit)

		t.ExpectPopup().Confirmation().
			Title(Equals("Revert commit"))

		t.PressWithoutWaitingForIdle(keys.Universal.Confirm)
		shared.WaitUntilCommitIsHeld(t)

		t.SendBlameRequestWithoutWaitingForIdle("file.txt", 1).
			IsRejected(Equals("Can't do this while an operation is in progress in lazygit"))

		shared.ReleaseHeldGitCommands(t)

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains(`Revert "two"`),
				Contains("two").IsSelected(),
				Contains("one"),
			)
	},
})
