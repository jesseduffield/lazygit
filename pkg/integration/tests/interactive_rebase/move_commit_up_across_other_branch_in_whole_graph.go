package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveCommitUpAcrossOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, move a commit of the current branch up past a commit of the current branch that has a commit of another branch between them in the list",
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
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI ○ second").IsSelected(),
				Contains("CI │ ○ on other"),
				Contains("CI ○─╯ first"),
				Contains("CI ○ base"),
			).
			NavigateToLine(Contains("first")).
			Press(keys.Commits.MoveUpCommit)

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("first").IsSelected(),
				Contains("second"),
				Contains("on other"),
				Contains("first"),
				Contains("base"),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("there was a problem with the editor")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("second"),
				Contains("on other"),
				Contains("first").IsSelected(),
				Contains("base"),
			)
	},
})
