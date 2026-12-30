package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var WholeGraphOfLocalBranchesAndUpstreams = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With git.log.wholeGraphBranches set to localAndUpstreams, the whole git graph shows the commits of the local branches and their upstreams, but not those of other remote branches or of tags",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
		cfg.GetUserConfig().Git.Log.WholeGraphBranches = "localAndUpstreams"
	},
	SetupRepo: func(shell *Shell) {
		setupForWholeGraphBranchesTests(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("on origin/feature"),
				Contains("on feature"),
				Contains("on local branch"),
				Contains("base"),
			)
	},
})
