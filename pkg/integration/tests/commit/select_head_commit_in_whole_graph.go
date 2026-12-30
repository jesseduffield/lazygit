package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectHeadCommitInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the whole git graph, the head commit is selected at startup, and when the selected commit of another branch is gone",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("first on other", "2024-01-03T12:00:00")
		shell.EmptyCommitWithDate("second on other", "2024-01-04T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second on other"),
				Contains("first on other"),
				Contains("HEAD on feature").IsSelected(),
				Contains("base"),
			).
			NavigateToLine(Contains("first on other"))

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("other")).
			Press(keys.Universal.Remove)

		t.ExpectPopup().
			Menu().
			Title(Equals("Delete branch 'other'?")).
			Select(Contains("Delete local branch")).
			Confirm()

		t.ExpectPopup().
			Confirmation().
			Title(Equals("Force delete branch")).
			Content(Equals("'other' is not fully merged. Are you sure you want to delete it?")).
			Confirm()

		// Without commits of other branches, the head commit isn't marked
		t.Views().Commits().
			Lines(
				Contains("on feature").IsSelected(),
				Contains("base"),
			)
	},
})
