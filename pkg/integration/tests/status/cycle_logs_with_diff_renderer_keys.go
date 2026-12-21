package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CycleLogsWithDiffRendererKeys = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The keys that cycle the diff renderers show and cycle the logs of all branches in the status panel, also with the focus in the main view; the keybindings menu lists them as further keys of a and A",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.AllBranchesLogs = []config.BranchLogConfig{
			{CustomLogCommand: `echo "view1"`},
			{CustomLogCommand: `echo "view2"`},
			{CustomLogCommand: `echo "view3"`},
		}
	},
	SetupRepo: func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus()
		t.Views().Main().
			Title(Equals("Status"))

		t.Views().Status().
			Press(keys.Universal.OptionMenu)
		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Select(Contains("Show/cycle all branch logs").DoesNotContain("reverse")).
			Tooltip(Equals("Keybindings: a, |")).
			Select(Contains("Show/cycle all branch logs (reverse)")).
			Tooltip(Equals(`Keybindings: A, \`)).
			Cancel()

		t.Views().Status().
			Press(keys.Universal.CycleDiffRenderers)
		t.Views().Main().
			Title(Equals("Log (1 of 3)")).
			Content(Contains("view1"))

		t.Views().Status().
			Press(keys.Universal.CycleDiffRenderers)
		t.Views().Main().
			Title(Equals("Log (2 of 3)")).
			Content(Contains("view2"))

		t.Views().Status().
			Press(keys.Universal.CycleDiffRenderersReverse)
		t.Views().Main().
			Title(Equals("Log (1 of 3)")).
			Content(Contains("view1"))

		t.Views().Status().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(keys.Universal.CycleDiffRenderersReverse).
			Title(Equals("Log (3 of 3)")).
			Content(Contains("view3")).
			Press(keys.Universal.CycleDiffRenderers).
			Title(Equals("Log (1 of 3)")).
			Content(Contains("view1"))
	},
})
