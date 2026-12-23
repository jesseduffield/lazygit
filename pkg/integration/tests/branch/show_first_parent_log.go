package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowFirstParentLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log with firstParent shows the merge commits of the selected branch, but not the commits that they brought in",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{{FirstParent: true}}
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
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature"),
			)
		t.Views().Main().
			Lines(
				Contains("CI").Contains("◎ (HEAD -> master) Merge branch 'feature'"),
				Contains("03 Jan 24 CI                ○ three"),
				Contains("01 Jan 24 CI                ○ one"),
			)
	},
})
