package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CreateAmendCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Create an amend! commit when amend! is one of the skip-hook prefixes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.SkipHookPrefixes = []string{"WIP", "amend!"}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit").IsSelected(),
			).
			Press(keys.Commits.CreateFixupCommit)

		t.ExpectPopup().Menu().
			Title(Equals("Create fixup commit")).
			Select(Contains("amend! commit without changes")).
			Confirm()

		t.ExpectPopup().CommitMessagePanel().
			Type(" reworded")

		t.Views().CommitMessage().
			Subtitle(Contains("(hooks disabled)"))

		t.ExpectPopup().CommitMessagePanel().
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("amend! commit"),
				Contains("commit").IsSelected(),
			)
	},
})
