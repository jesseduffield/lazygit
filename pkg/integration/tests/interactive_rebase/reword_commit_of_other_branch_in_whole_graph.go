package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RewordCommitOfOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, the commits of other branches can't be reworded, not even when one of them is at the top of the list",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-03T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master").IsSelected(),
				Contains("on feature"),
				Contains("base"),
			).
			Press(keys.Commits.RenameCommit)

		/* EXPECTED:
		t.ExpectToast(Equals("Disabled: Only available for commits of the current branch"))

		t.Views().Commits().
			Lines(
				Contains("on master").IsSelected(),
				Contains("on feature"),
				Contains("base"),
			)
		ACTUAL: */
		t.ExpectPopup().CommitMessagePanel().
			InitialText(Equals("on master")).
			Clear().
			Type("reworded").
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("reworded"),
				Contains("on master").IsSelected(),
				Contains("base"),
			)
	},
})
