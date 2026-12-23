package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var WriteFocusStateFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Write whether the terminal has the focus to the file in LAZYGIT_FOCUS_STATE_FILE, and don't pass the variable on to subprocesses",
	ExtraCmdArgs: []string{},
	ExtraEnvVars: map[string]string{
		"LAZYGIT_FOCUS_STATE_FILE": "{{actualPath}}/focus-state",
	},
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().CustomCommands = []config.CustomCommand{
			{
				Key:     config.NewKeybinding("X"),
				Context: "files",
				Command: `echo "VAR=$LAZYGIT_FOCUS_STATE_FILE" > output.txt`,
			},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.FileSystem().FileContent("../focus-state", Equals("focused"))

		t.FocusOut()
		t.FileSystem().FileContent("../focus-state", Equals("unfocused"))

		t.FocusIn()
		t.FileSystem().FileContent("../focus-state", Equals("focused"))

		t.Views().Files().
			Focus().
			Press(config.NewKeybinding("X"))
		t.FileSystem().FileContent("output.txt", Equals("VAR=\n"))
	},
})
