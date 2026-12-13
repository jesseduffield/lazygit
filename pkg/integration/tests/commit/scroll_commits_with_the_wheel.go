package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ScrollCommitsWithTheWheel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Scrolling the commits panel with the mouse wheel shows the commits that come into view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        80,
	Height:       20,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(50)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			ScrollWheelDown().
			ScrollWheelDown().
			ScrollWheelDown().
			OriginY(6).
			VisibleLines(
				Contains("commit-44"),
				Contains("commit-43"),
				Contains("commit-42"),
				Contains("commit-41"),
				Contains("commit-40"),
				Contains("commit-39"),
				Contains("commit-38"),
				Contains("commit-37"),
				Contains("commit-36"),
				Contains("commit-35"),
				Contains("commit-34"),
				Contains("commit-33"),
				Contains("commit-32"),
			)
	},
})
