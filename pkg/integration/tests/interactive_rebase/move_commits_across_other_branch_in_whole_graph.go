package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveCommitsAcrossOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, move commits of the current branch past each other when a commit of another branch is between them in the list",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first", "2024-01-02T12:00:00")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("on other", "2024-01-03T12:00:00")
		shell.Checkout("feature")
		shell.EmptyCommitWithDate("second", "2024-01-04T12:00:00")
		shell.EmptyCommitWithDate("third", "2024-01-05T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI ○ third").IsSelected(),
				Contains("CI ○ second"),
				Contains("CI │ ○ on other"),
				Contains("CI ○─╯ first"),
				Contains("CI ○ base"),
			).
			NavigateToLine(Contains("second")).
			Press(keys.Commits.MoveDownCommit).
			Lines(
				/* EXPECTED:
				Contains("third"),
				Contains("first"),
				Contains("second").IsSelected(),
				Contains("on other"),
				Contains("first"),
				Contains("base"),
				ACTUAL: */
				Contains("third"),
				Contains("second"),
				Contains("on other").IsSelected(),
				Contains("first"),
				Contains("base"),
			)
	},
})
