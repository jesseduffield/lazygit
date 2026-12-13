package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Request = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A running lazygit filters the commits by a path on request, as the --filter option does at startup",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused()

		t.SendFilterRequest("filterFile").
			IsAccepted()

		// In the half screen mode, the commits panel takes half of the 150
		// columns of the terminal
		t.Views().Commits().
			HasWidth(75)

		postFilterTest(t)
	},
})
