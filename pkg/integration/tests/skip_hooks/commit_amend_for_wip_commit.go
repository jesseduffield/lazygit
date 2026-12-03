package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitAmendForWipCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Commit an amend! commit that gives a commit a WIP subject from the commit message panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("commit")
		shell.CreateFileAndAdd("file2", "file2 content")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("amend! commit")

		t.Views().CommitMessage().
			Subtitle(DoesNotContain("(hooks disabled)"))

		t.ExpectPopup().CommitMessagePanel().
			SwitchToDescription().
			Type("WIP commit")

		t.Views().CommitMessage().
			Subtitle(Contains("(hooks disabled)"))

		t.ExpectPopup().CommitDescriptionPanel().
			SwitchToSummary().
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("amend! commit"),
				Contains("commit"),
			)
	},
})
