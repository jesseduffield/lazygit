package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectCommitsOfCurrentBranchAroundOtherBranches = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, selecting the commits of the current branch starts at its head commit, and includes the commits of other branches between its commits",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first on feature", "2024-01-02T12:00:00")
		shell.NewBranch("forked")
		shell.EmptyCommitWithDate("on forked", "2024-01-03T12:00:00")
		shell.Checkout("feature")
		shell.EmptyCommitWithDate("second on feature", "2024-01-04T12:00:00")
		shell.NewBranchFrom("other", "master")
		shell.EmptyCommitWithDate("on other", "2024-01-05T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on other"),
				Contains("second on feature"),
				Contains("on forked"),
				Contains("first on feature"),
				Contains("base"),
			).
			Press(keys.Commits.SelectCommitsOfCurrentBranch).
			Lines(
				Contains("on other"),
				Contains("second on feature").IsSelected(),
				Contains("on forked").IsSelected(),
				Contains("first on feature").IsSelected(),
				Contains("base"),
			)
	},
})
