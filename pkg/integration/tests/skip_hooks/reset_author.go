package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResetAuthor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Reset the author of a range of WIP commits below the head commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("user.email", "Bill@example.com")
		shell.SetConfig("user.name", "Bill Smith")

		shell.EmptyCommit("WIP one")
		shell.EmptyCommit("WIP two")
		shell.EmptyCommit("head commit")

		shell.SetConfig("user.email", "John@example.com")
		shell.SetConfig("user.name", "John Smith")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("BS").Contains("head commit").IsSelected(),
				Contains("BS").Contains("WIP two"),
				Contains("BS").Contains("WIP one"),
			).
			SelectNextItem().
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Commits.ResetCommitAuthor)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit attribute")).
			Select(Contains("Reset author")).
			Confirm()

		/* EXPECTED:
		t.Views().Commits().
			PressEscape().
			Lines(
				Contains("BS").Contains("head commit"),
				Contains("JS").Contains("WIP two"),
				Contains("JS").Contains("WIP one").IsSelected(),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
