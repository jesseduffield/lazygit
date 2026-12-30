package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BranchNamesInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The whole git graph shows the names of local branches in green and of remote branches in red, except for the checked-out branch and the HEADs of remotes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")
		shell.RunCommand([]string{"git", "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/master"})
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.PushBranchAndSetUpstream("origin", "feature")
		shell.NewBranchFrom("other", "master")
		shell.EmptyCommitWithDate("on other", "2024-01-03T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("other on other"),
				Contains("HEAD origin/feature on feature"),
				Contains("origin/master master base"),
			).
			ContainsColoredText("#008000", "other").
			ContainsColoredText("#800000", "origin/feature").
			ContainsColoredText("#008000", "master").
			ContainsColoredText("#800000", "origin/master")
	},
})
