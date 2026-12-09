package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RefreshAfterStagingWhileRefreshing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Refresh after staging a file while a refresh whose git status started before is still running; the file stays staged when that refresh finishes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\n")
		shell.Commit("one")
		shell.UpdateFile("file.txt", "two\n")
		shared.PrepareToHoldStatus(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals(" M file.txt").IsSelected(),
			)

		shared.HoldNextStatus(t)
		t.PressWithoutWaitingForIdle(keys.Universal.Refresh)
		shared.WaitUntilStatusIsHeld(t)

		// Staging in lazygit shows the file as staged right away, before the
		// refresh that follows is done. Stage it outside of lazygit instead, so
		// that only the refresh shows it as staged.
		t.Shell().GitAdd("file.txt")
		t.PressWithoutWaitingForIdle(keys.Universal.Refresh)
		t.Views().Files().
			ContentEventually(Contains("M  file.txt"))

		shared.ReleaseHeldGitCommands(t)

		t.Views().Files().
			Lines(
				/* EXPECTED:
				Equals("M  file.txt").IsSelected(),
				ACTUAL: */
				Equals(" M file.txt").IsSelected(),
			)
	},
})
