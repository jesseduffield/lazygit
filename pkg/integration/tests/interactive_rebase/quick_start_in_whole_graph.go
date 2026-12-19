package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var QuickStartInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, quick-start an interactive rebase of a branch that has a commit of the main branch below it in the list",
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
			Press(keys.Commits.StartInteractiveRebase).
			Lines(
				Contains("─── Pending rebase todos"),
				/* EXPECTED:
				Contains("pick").Contains("second on feature").IsSelected(),
				ACTUAL: */
				Contains("pick").Contains("second on feature"),
				Contains("pick").Contains("first on feature"),
				Contains("─── Commits"),
				/* EXPECTED:
				Contains("second on feature"),
				ACTUAL: */
				Contains("second on feature").IsSelected(),
				Contains("first on feature"),
				Contains("on master"),
				Contains("base"),
			)

		t.Common().ContinueRebase()

		// The rebase must start at base, the last commit of the main branch
		// that the feature branch has, so that it doesn't rebase the feature
		// branch onto master
		t.Views().Commits().
			Lines(
				Contains("CI ○ second on feature"),
				Contains("CI ○ first on feature"),
				Contains("CI │ ○ on master"),
				Contains("CI ○─╯ base"),
			)
	},
})
