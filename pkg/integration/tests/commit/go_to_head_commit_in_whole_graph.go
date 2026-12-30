package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GoToHeadCommitInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the whole git graph, going to the bottom stops at the head commit first, if commits of other branches are above it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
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
			NavigateToLine(Contains("on master")).
			Press(keys.Universal.GotoBottom).
			Lines(
				Contains("on master"),
				Contains("HEAD second on feature").IsSelected(),
				Contains("first on feature"),
				Contains("base"),
			).
			Press(keys.Universal.GotoBottom).
			Lines(
				Contains("on master"),
				Contains("HEAD second on feature"),
				Contains("first on feature").IsSelected(),
				Contains("base"),
			).
			Press(keys.Universal.GotoBottom).
			Lines(
				Contains("on master"),
				Contains("HEAD second on feature"),
				Contains("first on feature"),
				Contains("base").IsSelected(),
			)
	},
})
