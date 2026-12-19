package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepSelectionAfterRewordInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, a reworded commit stays selected when the current branch moves to the top of the list",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first on feature", "2024-01-02T12:00:00")
		shell.EmptyCommitWithDate("second on feature", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-04T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master").IsSelected(),
				Contains("second on feature"),
				Contains("first on feature"),
				Contains("base"),
			).
			NavigateToLine(Contains("first on feature")).
			Press(keys.Commits.RenameCommit)

		t.ExpectPopup().CommitMessagePanel().
			InitialText(Equals("first on feature")).
			Clear().
			Type("reworded").
			Confirm()

		// The rebased commits are the newest ones now, so they come first
		t.Views().Commits().
			Lines(
				Contains("second on feature"),
				/* EXPECTED:
				Contains("reworded").IsSelected(),
				Contains("on master"),
				ACTUAL: */
				Contains("reworded"),
				Contains("on master").IsSelected(),
				Contains("base"),
			)
	},
})
