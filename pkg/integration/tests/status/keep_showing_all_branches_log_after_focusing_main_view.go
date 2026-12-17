package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepShowingAllBranchesLogAfterFocusingMainView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The main view of the status panel keeps showing the log of all branches when the focus comes back from it, and shows the dashboard again after another side panel was focused",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			Content(Contains("first commit"))

		t.Views().Status().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			PressEscape()
		t.Views().Status().
			IsFocused()
		t.Views().Main().
			/* EXPECTED:
			Content(Contains("first commit"))
			ACTUAL: */
			Content(Contains("Copyright"))

		t.Views().Files().
			Focus()
		t.Views().Status().
			Focus()
		t.Views().Main().
			Content(Contains("Copyright"))
	},
})
