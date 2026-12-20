package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ChangeLogOrder = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Sort the commits by date instead of topologically from the log menu",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2026-01-01T12:00:00")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("first on other", "2026-01-02T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2026-01-03T12:00:00")
		shell.Checkout("other")
		shell.EmptyCommitWithDate("second on other", "2026-01-04T12:00:00")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second on other").IsSelected(),
				Contains("first on other"),
				Contains("on master"),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Commit sort order")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Equals("( ) date-order")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("second on other").IsSelected(),
				Contains("on master"),
				Contains("first on other"),
				Contains("base"),
			)
	},
})
