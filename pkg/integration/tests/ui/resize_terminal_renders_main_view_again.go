package ui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResizeTerminalRendersMainViewAgain = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Render the main view again for its new width after the terminal has been resized",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", strings.Repeat("line\n", 100))
		shell.Commit("Add file")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus()

		// git makes the graph of the diffstat as wide as the main view allows
		t.Views().Main().
			HasWidth(80).
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 65)))

		t.ResizeTerminal(150, 30)

		t.Views().Main().
			HasWidth(100).
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 85)))

		// Resizes in quick succession, as when the window is resized with the
		// mouse
		t.ResizeTerminal(180, 30)
		t.ResizeTerminal(135, 30)

		t.Views().Main().
			HasWidth(90).
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 75)))

		t.Views().Commits().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().Title(Equals("Keybindings"))

		t.ResizeTerminal(165, 30)

		t.Views().Main().
			HasWidth(110).
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 95)))

		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Cancel()
	},
})
