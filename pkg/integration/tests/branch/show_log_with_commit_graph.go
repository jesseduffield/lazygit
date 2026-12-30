package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowLogWithCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log without a custom command shows the log of the selected branch with the commit graph of the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{{}}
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
			Title(Equals("Log")).
			Lines(
				Contains("CI").Contains("◎─╮ (HEAD -> master) Merge branch 'feature'"),
				Contains("02 Jan 24 CI                │ ○ (feature) two"),
				Contains("03 Jan 24 CI                ○ │ three"),
				Contains("01 Jan 24 CI                ○─╯ one"),
			)

		t.Views().Branches().
			NavigateToLine(Contains("feature"))
		t.Views().Main().
			Lines(
				Contains("02 Jan 24 CI                ○ (feature) two"),
				Contains("01 Jan 24 CI                ○ one"),
			)
	},
})
