package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CycleLogsDisabledWithOnlyOneLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With only one log of all branches, the keys that cycle the logs are disabled while the main view shows that log, even if there are several diff renderers",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.AllBranchesLogs = []config.BranchLogConfig{
			{CustomLogCommand: `echo "view1"`},
		}
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Name: "first", Command: "cat"},
			{Name: "second", Command: "cat"},
		}
	},
	SetupRepo: func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Status.AllBranchesLogGraph).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Title(Equals("Log")).
			Content(Contains("view1")).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: No other logs configured"))
			}).
			Content(Contains("view1"))
	},
})
