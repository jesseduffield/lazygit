package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var WholeGraphOfUpstream = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With git.log.wholeGraphBranches set to upstream, the whole git graph shows the commits of the checked-out branch and of its upstream",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
		cfg.GetUserConfig().Git.Log.WholeGraphBranches = "upstream"
	},
	SetupRepo: func(shell *Shell) {
		setupForWholeGraphBranchesTests(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on origin/feature"),
				Contains("on feature"),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			ContainsLines(Contains("[✓] Show other branches (upstream of the checked-out branch)")).
			Cancel()

		// master has no upstream
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("master")).
			PressPrimaryAction()

		t.Views().Commits().
			Lines(
				Contains("base"),
			)
	},
})
