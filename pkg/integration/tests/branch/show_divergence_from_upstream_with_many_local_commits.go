package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowDivergenceFromUpstreamWithManyLocalCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show divergence from upstream when the remote commits come after more than 300 local commits in the log",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2000-01-01T00:00:00Z")
		shell.EmptyCommitWithDate("remote-1", "2000-01-02T00:00:00Z")
		shell.EmptyCommitWithDate("remote-2", "2000-01-03T00:00:00Z")

		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")

		// The local commits are newer than the remote ones, so git log outputs
		// them first
		shell.HardReset("HEAD^^")
		shell.CreateNEmptyCommits(350)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(Contains("master")).
			Press(keys.Branches.SetUpstream)

		t.ExpectPopup().Menu().Title(Contains("Upstream")).Select(Contains("View divergence from upstream")).Confirm()

		t.Views().SubCommits().
			IsFocused().
			TopLines(
				DoesNotContainAnyOf("↓", "↑").Contains("─── Remote"),
				/* EXPECTED:
				Contains("↓").Contains("remote-2"),
				Contains("↓").Contains("remote-1"),
				*/
				DoesNotContainAnyOf("↓", "↑").Contains("─── Local"),
				Contains("↑").Contains("commit-0350"),
			)
	},
})
