package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowFirstParentAllBranchesLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log of all branches with firstParent shows the commits of a merged branch that is still there, without a line from the merge commit to them",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.AllBranchesLogs = []config.BranchLogConfig{{FirstParent: true}}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("one", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("two", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("three", "2024-01-03T12:00:00")
		shell.Merge("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			Lines(
				Contains("CI").Contains("◎ (HEAD -> master) Merge branch 'feature'"),
				Contains("02 Jan 24 CI                │ ○ (feature) two"),
				Contains("03 Jan 24 CI                ○ │ three"),
				Contains("01 Jan 24 CI                ○─╯ one"),
			)
	},
})
