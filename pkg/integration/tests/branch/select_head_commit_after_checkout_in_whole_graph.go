package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectHeadCommitAfterCheckoutInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, checking out a branch selects its head commit in the commits panel, even if commits of other branches are above it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-03T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("on master").IsSelected(),
				Contains("on feature"),
				Contains("base"),
			)

		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature"),
			).
			NavigateToLine(Contains("feature")).
			PressPrimaryAction()

		t.Views().Branches().
			Lines(
				Contains("feature").IsSelected(),
				Contains("master"),
			)

		t.Views().Commits().
			Lines(
				/* EXPECTED:
				Contains("on master"),
				Contains("on feature").IsSelected(),
				ACTUAL: */
				Contains("on master").IsSelected(),
				Contains("on feature"),
				Contains("base"),
			)
	},
})
