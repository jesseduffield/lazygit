package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ChooseBranchesOfWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Choose in the log menu which branches the whole git graph shows; this also shows them",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupForWholeGraphBranchesTests(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		chooseBranches := func(current string, label string) {
			t.Views().Commits().
				Press(keys.Commits.OpenLogMenu)

			t.ExpectPopup().Menu().
				Title(Equals("Commit Log Options")).
				Select(Contains("Which other branches to show")).
				Confirm()

			t.ExpectPopup().Menu().
				Title(Equals("Commit Log Options")).
				ContainsLines(Equals("(•) " + current)).
				Select(Equals("( ) " + label)).
				Confirm()
		}

		t.Views().Commits().
			Focus().
			Lines(
				Contains("on feature"),
				Contains("base"),
			)

		chooseBranches("local branches and their upstreams", "local branches")
		t.Views().Commits().
			Lines(
				Contains("on local branch"),
				Contains("on feature"),
				Contains("base"),
			)

		chooseBranches("local branches", "local and remote branches")
		t.Views().Commits().
			Lines(
				Contains("on origin/feature"),
				Contains("on feature"),
				Contains("on remote branch"),
				Contains("on local branch"),
				Contains("base"),
			)

		chooseBranches("local and remote branches", "all branches and tags")
		t.Views().Commits().
			Lines(
				Contains("on origin/feature"),
				Contains("on feature"),
				Contains("tagged"),
				Contains("on remote branch"),
				Contains("on local branch"),
				Contains("base"),
			)

		chooseBranches("all branches and tags", "upstream of the checked-out branch")
		t.Views().Commits().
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
	},
})
