package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MarkBaseCommitInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, only a commit of the current branch can be marked as the base commit for a rebase, and only the commits of the current branch above it are marked as rebased",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first on feature", "2024-01-02T12:00:00")
		shell.EmptyCommitWithDate("second on feature", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("first on master", "2024-01-04T12:00:00")
		shell.EmptyCommitWithDate("second on master", "2024-01-05T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second on master"),
				Contains("first on master"),
				Contains("second on feature"),
				Contains("first on feature"),
				Contains("base"),
			).
			NavigateToLine(Contains("first on feature")).
			Press(keys.Commits.MarkCommitAsBaseForRebase).
			Lines(
				/* EXPECTED:
				Contains("second on master").DoesNotContain("✓"),
				Contains("first on master").DoesNotContain("✓"),
				ACTUAL: */
				Contains("second on master").Contains("✓"),
				Contains("first on master").Contains("✓"),
				Contains("second on feature").Contains("✓"),
				Contains("↑↑↑ Will rebase from here ↑↑↑ first on feature").IsSelected(),
				Contains("base").DoesNotContain("✓"),
			).
			NavigateToLine(Contains("first on master")).
			Press(keys.Commits.MarkCommitAsBaseForRebase)

		/* EXPECTED:
		t.ExpectToast(Equals("Disabled: Only available for commits of the current branch"))

		t.Views().Commits().
			Lines(
				Contains("second on master"),
				Contains("first on master").IsSelected(),
				Contains("second on feature").Contains("✓"),
				Contains("↑↑↑ Will rebase from here ↑↑↑ first on feature"),
				Contains("base").DoesNotContain("✓"),
			)
		ACTUAL: */
		t.Views().Commits().
			Lines(
				Contains("second on master"),
				Contains("↑↑↑ Will rebase from here ↑↑↑ first on master").IsSelected(),
				Contains("second on feature").DoesNotContain("✓"),
				Contains("first on feature").DoesNotContain("✓"),
				Contains("base").DoesNotContain("✓"),
			)
	},
})
