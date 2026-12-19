package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RewordCommitBelowOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, reword a commit of the current branch that has a commit of another branch below it in the list",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first on feature", "2024-01-02T12:00:00")
		shell.EmptyCommitWithDate("second on feature", "2024-01-04T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-03T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI ○ second on feature").IsSelected(),
				Contains("CI ○ first on feature"),
				Contains("CI │ ○ on master"),
				Contains("CI ○─╯ base"),
			).
			NavigateToLine(Contains("first on feature")).
			Press(keys.Commits.RenameCommit)

		t.ExpectPopup().CommitMessagePanel().
			InitialText(Equals("first on feature")).
			Clear().
			Type("reworded").
			Confirm()

		// The feature branch must still branch off from base, not be rebased
		// onto master
		t.Views().Commits().
			Lines(
				Contains("CI ○ second on feature"),
				Contains("CI ○ reworded").IsSelected(),
				/* EXPECTED:
				Contains("CI │ ○ on master"),
				Contains("CI ○─╯ base"),
				ACTUAL: */
				Contains("CI ○ on master"),
				Contains("CI ○ base"),
			)
	},
})
