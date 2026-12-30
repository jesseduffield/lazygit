package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowLongLogWithCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log without a custom command shows all commits of a log that is longer than the view, down to the first one",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{{}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateNEmptyCommits(350)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus()
		t.Views().Main().
			TopLines(
				Contains("○ (HEAD -> master) commit-0350"),
				Contains("○ commit-0349"),
			)

		t.Views().Branches().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(keys.Universal.GotoBottom).
			LineCount(EqualsInt(350)).
			ContainsLines(
				Contains("○ commit-0251"),
				Contains("○ commit-0250"),
			).
			ContainsLines(
				Contains("○ commit-0002"),
				Contains("○ commit-0001"),
			)
	},
})
