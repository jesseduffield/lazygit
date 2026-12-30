package custom_commands

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GlobalKeyTakesPrecedenceOutsidePopups = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The key of a global custom command takes precedence over a command of a side panel that has the key by default, but not over one of a popup",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "content")
	},
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().CustomCommands = []config.CustomCommand{
			{
				// <ctrl+o> is the default key of copyToClipboard in the files panel,
				// and of commitMessage.commitMenu
				Key:     config.NewKeybinding("<ctrl+o>"),
				Context: "global",
				Command: "touch myfile",
			},
		}
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(config.NewKeybinding("<ctrl+o>")).
			Lines(
				Equals("▼ /"),
				Equals("  A  file1"),
				Equals("  ?? myfile"),
			).
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			OpenCommitMenu()

		t.ExpectPopup().Menu().
			Title(Equals("Commit Menu"))
	},
})
