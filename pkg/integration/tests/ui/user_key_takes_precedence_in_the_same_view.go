package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UserKeyTakesPrecedenceInTheSameView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A key that the user assigns to a command takes precedence over another command of the same view that has the key by default",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// k is also a default key of prevItem
		cfg.GetUserConfig().Keybinding.Universal.NextItem = config.NewKeybinding("k", "<down>")
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(3)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("commit-01"),
			).
			Press(config.NewKeybinding("k")).
			Lines(
				Contains("commit-03"),
				Contains("commit-02").IsSelected(),
				Contains("commit-01"),
			)
	},
})
