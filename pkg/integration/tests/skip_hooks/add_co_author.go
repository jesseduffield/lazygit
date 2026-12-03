package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AddCoAuthor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Add a co-author to a WIP commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("WIP commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("WIP commit").IsSelected(),
			).
			Press(keys.Commits.ResetCommitAuthor)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit attribute")).
			Select(Contains("Add co-author")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Contains("Add co-author")).
			Type("John Smith <jsmith@gmail.com>").
			Confirm()

		/* EXPECTED:
		t.Views().Main().ContainsLines(
			Equals("    WIP commit"),
			Equals("    "),
			Equals("    Co-authored-by: John Smith <jsmith@gmail.com>"),
		)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
