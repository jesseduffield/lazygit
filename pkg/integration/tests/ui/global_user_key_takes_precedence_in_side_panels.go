package ui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GlobalUserKeyTakesPrecedenceInSidePanels = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A key that the user assigns to a global command takes precedence over a command of a side panel that has the key by default",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// <ctrl+f> is the default key of files.findBaseCommitForFixup
		cfg.GetUserConfig().Keybinding.Universal.ScrollDownMain = config.NewKeybinding("<ctrl+f>")
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 40)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")
		shell.UpdateFile("file1", strings.ToUpper(strings.Join(lines, "\n"))+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.ScrollDownMain)

		t.Views().Main().OriginY(2)

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Filter("@<ctrl+f>").
			Lines(
				Contains("─── Global"),
				Contains("<ctrl+f> Scroll down main window").IsSelected(),
			)
	},
})
