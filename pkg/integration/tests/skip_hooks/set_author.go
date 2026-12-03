package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SetAuthor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Set the author of a WIP commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("user.email", "Bill@example.com")
		shell.SetConfig("user.name", "Bill Smith")

		shell.EmptyCommit("WIP commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("BS").Contains("WIP commit").IsSelected(),
			).
			Press(keys.Commits.ResetCommitAuthor)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit attribute")).
			Select(Contains(" Set author")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Contains("Set author")).
			Type("John Smith <John@example.com>").
			Confirm()

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("JS").Contains("WIP commit").IsSelected(),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
