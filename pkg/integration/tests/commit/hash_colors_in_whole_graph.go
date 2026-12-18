package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HashColorsInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the whole git graph, the hashes of the commits of other branches have the colors that the logs of these branches give them",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("one", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("ahead")
		shell.EmptyCommitWithDate("two", "2024-01-02T12:00:00")
		shell.PushBranchAndSetUpstream("origin", "ahead")
		shell.EmptyCommitWithDate("three", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.NewBranch("local")
		shell.EmptyCommitWithDate("four", "2024-01-04T12:00:00")
		shell.Checkout("master")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("five", "2024-01-05T12:00:00")
		shell.PushBranch("origin", "other")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shortHash := func(ref string) string { return t.Git().GetCommitHash(ref)[:8] }

		// Green for merged commits, yellow for pushed ones, and red for
		// unpushed ones. The commits of a branch without an upstream count as
		// pushed, as they do in the log of the branch.
		t.Views().Commits().
			Lines(
				Contains("five"),
				Contains("four"),
				Contains("three"),
				Contains("two"),
				Contains("one"),
			).
			ContainsColoredText("#008000", shortHash("master")).
			/* EXPECTED:
			ContainsColoredText("#808000", shortHash("ahead~1")).
			ContainsColoredText("#800000", shortHash("ahead")).
			ContainsColoredText("#808000", shortHash("local")).
			ContainsColoredText("#808000", shortHash("origin/other"))
			ACTUAL: */
			ContainsColoredText("#008000", shortHash("ahead~1")).
			ContainsColoredText("#008000", shortHash("ahead")).
			ContainsColoredText("#008000", shortHash("local")).
			ContainsColoredText("#008000", shortHash("origin/other"))
	},
})
