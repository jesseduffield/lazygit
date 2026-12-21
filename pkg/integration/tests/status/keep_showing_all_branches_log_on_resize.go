package status

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepShowingAllBranchesLogOnResize = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The main view of the status panel keeps showing the log of all branches when it is rendered again for a new width",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		// git makes the graph of the diffstat as wide as the main view allows,
		// so it tells which width the log was last rendered for
		cfg.GetUserConfig().Git.AllBranchesLogs = []config.BranchLogConfig{
			{CustomLogCommand: "git log --all --stat"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", strings.Repeat("line\n", 100))
		shell.Commit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus()
		t.Views().Main().
			Content(Contains("Copyright"))

		t.Views().Status().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 65)))

		t.ResizeTerminal(150, 30)

		t.Views().Main().
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 85)))
	},
})
