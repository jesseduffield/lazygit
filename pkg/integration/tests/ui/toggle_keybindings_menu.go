package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ToggleKeybindingsMenu = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The key that opens the keybindings menu closes it again, unless the user is typing a filter",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Keybindings"))

		t.GlobalPress(keys.Universal.OptionMenu)
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		// While there is a filter, the key is filter text, so that it is possible
		// to look up what it is bound to
		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Filter("@?").
			Lines(
				Contains("─── Global"),
				Contains("? Open keybindings menu").IsSelected(),
			)

		// Once the filter is gone, the key closes the menu again
		t.GlobalPress(keys.Universal.Return)
		t.Views().MenuFilter().IsInvisible()
		t.Views().Menu().IsFocused()

		t.GlobalPress(keys.Universal.OptionMenu)
		t.Views().Files().IsFocused()
	},
})
