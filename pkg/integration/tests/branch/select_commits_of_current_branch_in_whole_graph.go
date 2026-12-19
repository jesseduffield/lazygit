package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectCommitsOfCurrentBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, select the commits of the current branch when a commit of the main branch is above them",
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
				Contains("on master"),
				Contains("second on feature"),
				Contains("first on feature"),
				Contains("base"),
			).
			Press(keys.Commits.SelectCommitsOfCurrentBranch)

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("second on feature").IsSelected(),
				Contains("first on feature").IsSelected(),
				Contains("base"),
			)
		ACTUAL: */
		t.ExpectToast(Equals("Disabled: No commits for this branch"))
	},
})
