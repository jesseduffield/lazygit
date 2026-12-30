package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HashColorsInLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "lazygit's own logs of a branch and of all branches color the hashes of commits as the commits panel does",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("one", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("two", "2024-01-02T12:00:00")
		shell.PushBranchAndSetUpstream("origin", "feature")
		shell.EmptyCommitWithDate("three", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.NewBranch("local")
		shell.EmptyCommitWithDate("four", "2024-01-04T12:00:00")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shortHash := func(ref string) string { return t.Git().GetCommitHash(ref)[:8] }

		// Green for merged commits, yellow for pushed ones, and red for
		// unpushed ones
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature"))
		t.Views().Main().
			Lines(
				Contains("three"),
				Contains("two"),
				Contains("one"),
			).
			ContainsColoredText("#800000", shortHash("feature")).
			ContainsColoredText("#808000", shortHash("feature~1")).
			ContainsColoredText("#008000", shortHash("master"))

		// The log of all branches gives each commit the color that the log of
		// its branch gives it; the local branch has no upstream
		t.Views().Status().
			Focus().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			ContainsLines(
				Contains("four"),
			).
			ContainsColoredText("#808000", shortHash("local")).
			ContainsColoredText("#800000", shortHash("feature")).
			ContainsColoredText("#808000", shortHash("feature~1")).
			ContainsColoredText("#008000", shortHash("master"))
	},
})
