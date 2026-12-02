package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CheckForUpdateInDevBuild = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Checking for an update in a dev build that isn't based on a release explains why it isn't possible",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(keys.Status.CheckForUpdate)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(
				Contains("lazygit can't check for updates, because it doesn't know which release this development build (").
					Contains(") is based on."),
			).
			Confirm()
	},
})
