package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowAllBranchesLogWithCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log of all branches without a custom command shows the log with the commit graph of the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.AllBranchesLogs = []config.BranchLogConfig{{}}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("one", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("two", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("three", "2024-01-03T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			Title(Equals("Log")).
			Lines(
				Contains("03 Jan 24 CI                ○ (HEAD -> master) three"),
				Contains("02 Jan 24 CI                │ ○ (feature) two"),
				Contains("01 Jan 24 CI                ○─╯ one"),
			)
	},
})
