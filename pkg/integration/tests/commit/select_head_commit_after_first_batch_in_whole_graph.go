package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectHeadCommitAfterFirstBatchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the whole git graph, the head commit is selected at startup when it arrives, if it doesn't come with the first commits that are loaded",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2023-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2023-01-02T12:00:00")
		// More than the first batch of commits, all newer than the head
		// commit, so they come first
		shell.NewBranchFrom("other", "master")
		shell.CreateNEmptyCommits(400)
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("HEAD on feature"))
	},
})
