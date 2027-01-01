package config

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var LocalKeySetInConfigWinsOverGlobalUserKey = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "If a config file assigns a key to a global command, and also sets a command of a side panel to that key, the command of the side panel wins when the panel is focused, even if the key is its default key",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "content")
		// c is the default key of commitChanges
		shell.CreateFile(".git/lazygit.yml", `
keybinding:
  universal:
    jumpToBlock: ["1", "c", "3", "4", "5"]
  files:
    commitChanges: c`)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.NextBlock)

		t.Views().Branches().
			IsFocused().
			Press(config.NewKeybinding("c"))

		t.Views().Files().
			IsFocused().
			Press(config.NewKeybinding("c"))

		/* EXPECTED:
		t.ExpectPopup().CommitMessagePanel()
		ACTUAL: */
		t.Views().Files().IsFocused()
	},
})
