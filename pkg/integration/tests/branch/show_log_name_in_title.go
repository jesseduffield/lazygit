package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowLogNameInTitle = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The title of the main view shows the name of the log of the selected branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{
			{Name: "first", CustomLogCommand: `echo "log1"`},
			{CustomLogCommand: `echo "log2"`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus()
		t.Views().Main().
			Title(Equals("Log (first, 1 of 2)")).
			Content(Contains("log1"))

		t.Views().Branches().
			Press(keys.Universal.CycleDiffRenderers)
		t.Views().Main().
			Title(Equals("Log (2 of 2)")).
			Content(Contains("log2"))
	},
})
