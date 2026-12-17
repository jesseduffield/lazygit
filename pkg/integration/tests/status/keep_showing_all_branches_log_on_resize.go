package status

import (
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
		// The log goes through the diff renderer, so this tells which width it
		// was last rendered for
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: `sed 's/^/width {{width}}: /'`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus()
		t.Views().Main().
			Content(Contains("Copyright"))

		t.Views().Status().
			Press(keys.Status.AllBranchesLogGraph)
		t.Views().Main().
			Content(Contains("width 78: ").Contains("first commit"))

		t.ResizeTerminal(150, 30)

		t.Views().Main().
			/* EXPECTED:
			Content(Contains("width 98: ").Contains("first commit"))
			ACTUAL: */
			Content(Contains("Copyright"))
	},
})
