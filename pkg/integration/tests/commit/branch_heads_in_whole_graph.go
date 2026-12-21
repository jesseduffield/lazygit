package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BranchHeadsInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the whole git graph, only the branches stacked below the current one are marked, not the other branches",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("on other", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.NewBranch("bottom")
		shell.EmptyCommitWithDate("on bottom", "2024-01-03T12:00:00")
		shell.NewBranch("top")
		shell.EmptyCommitWithDate("on top", "2024-01-04T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("CI ○ HEAD on top"),
				Contains("CI ○ * bottom on bottom"),
				Contains("CI │ ○ other on other"),
				Contains("CI ○─╯ master base"),
			)
	},
})
