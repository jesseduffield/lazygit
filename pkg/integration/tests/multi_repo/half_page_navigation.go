package multi_repo

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HalfPageNavigation = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move the selection in the repos panel by half a page",
	ExtraEnvVars: ceilingEnv,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupWorkspace(shell)

		// More repos than the panel has lines
		for i := range 40 {
			name := fmt.Sprintf("repo%02d", i)
			shell.CreateDir(name)
			shell.Chdir(name)
			shell.Init()
			shell.Chdir("..")
		}
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Repos().
			IsFocused().
			SelectedLineIdx(0).
			Press(keys.Repos.HalfPageDown).
			SelectedLineIdxAtLeast(2).
			Press(keys.Repos.HalfPageUp).
			SelectedLineIdx(0)
	},
})
