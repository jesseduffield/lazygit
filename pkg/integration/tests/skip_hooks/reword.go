package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Reword = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Reword a WIP commit below the head commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("WIP commit")
		shell.EmptyCommit("head commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("head commit").IsSelected(),
				Contains("WIP commit"),
			).
			NavigateToLine(Contains("WIP commit")).
			Press(keys.Commits.RenameCommit)

		t.ExpectPopup().CommitMessagePanel().
			Type(" reworded")

		t.Views().CommitMessage().
			/* EXPECTED:
			Subtitle(Contains("(hooks disabled)"))
			ACTUAL: */
			Subtitle(DoesNotContain("(hooks disabled)"))

		t.ExpectPopup().CommitMessagePanel().
			Confirm()

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("head commit"),
				Contains("WIP commit reworded").IsSelected(),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
