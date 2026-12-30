package branch

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/samber/lo"
)

var longLogLine = "start " + strings.Repeat("word ", 40) + "end"

var DontWrapLinesOfLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A log of the selected branch whose config turns wrapping off shows its long lines in one piece",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{
			{CustomLogCommand: `echo "` + longLogLine + `"`, WrapLines: lo.ToPtr(false)},
			{CustomLogCommand: `echo "` + longLogLine + `"`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus()
		t.Views().Main().
			ContainsViewLines(Contains("start").Contains("end"))

		t.Views().Branches().
			Press(keys.Universal.CycleDiffRenderers)
		t.Views().Main().
			Title(Equals("Log (2 of 2)")).
			ContainsViewLines(Contains("end").DoesNotContain("start"))
	},
})
