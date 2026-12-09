package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowSubCommitsOfBranchSharingCommitsWithHead = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the commits of a branch that has most of its commits in common with the checked out branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNEmptyCommits(400)
		shell.NewBranchFrom("feature", "HEAD~5")
		shell.EmptyCommit("feature commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Footer(Equals("1 of 400"))

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Footer(Equals("1 of 396")).
			TopLines(
				Contains("feature commit"),
				Contains("commit-0395"),
				Contains("commit-0394"),
			)
	},
})
