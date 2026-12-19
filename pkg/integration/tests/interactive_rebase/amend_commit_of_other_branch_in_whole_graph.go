package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendCommitOfOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, the staged changes can't be amended to a commit of another branch",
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
		shell.CreateFileAndAdd("file", "content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second on feature").IsSelected(),
				Contains("first on feature"),
				Contains("on master"),
				Contains("base"),
			).
			NavigateToLine(Contains("on master")).
			Press(keys.Commits.AmendToCommit)

		/* EXPECTED:
		t.ExpectToast(Equals("Disabled: Only available for commits of the current branch"))

		t.Views().Commits().
			Lines(
				Contains("second on feature"),
				Contains("first on feature"),
				Contains("on master").IsSelected(),
				Contains("base"),
			)
		ACTUAL: */
		t.ExpectPopup().Confirmation().
			Title(Equals("Amend commit")).
			Content(Contains("Are you sure you want to amend this commit with your staged files?")).
			Confirm()

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("there was a problem with the editor")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("fixup! on master"),
				Contains("second on feature"),
				Contains("first on feature"),
				Contains("on master").IsSelected(),
				Contains("base"),
			)
	},
})
