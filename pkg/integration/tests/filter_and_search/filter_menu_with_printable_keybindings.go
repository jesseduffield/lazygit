package filter_and_search

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilterMenuWithPrintableKeybindings = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Driving a menu that filters as you type when every key configured for it is printable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Keybinding.Universal.ConfirmMenu = config.NewKeybinding("x")
		cfg.GetUserConfig().Keybinding.Universal.Return = config.NewKeybinding("q")
		cfg.GetUserConfig().Keybinding.Universal.PrevItem = config.NewKeybinding("k")
		cfg.GetUserConfig().Keybinding.Universal.NextItem = config.NewKeybinding("j")
		cfg.GetUserConfig().Keybinding.Universal.PrevPage = config.NewKeybinding("u")
		cfg.GetUserConfig().Keybinding.Universal.NextPage = config.NewKeybinding("d")
		cfg.GetUserConfig().Keybinding.Universal.GotoTop = config.NewKeybinding("g")
		cfg.GetUserConfig().Keybinding.Universal.GotoBottom = config.NewKeybinding("G")
	},
	SetupRepo: func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		navigates := func(forward string, back string) {
			t.GlobalPress(config.NewKeybinding(forward))
			t.Views().Menu().SelectedLineIdxAtLeast(2)
			t.GlobalPress(config.NewKeybinding(back))
			t.Views().Menu().SelectedLineIdx(1)
		}

		t.Views().Files().IsFocused().Press(keys.Universal.OptionMenu)
		t.Views().Menu().IsFocused().SelectedLineIdx(1)

		// Until there is a filter, the configured keys drive the menu
		navigates("j", "k")
		navigates("d", "u")
		navigates("G", "g")

		// Once there is one, they are all filter text. It takes a key that isn't a
		// navigation key to get there.
		t.ExpectPopup().Menu().Filter("a")
		t.GlobalPress(config.NewKeybinding("j"))
		t.GlobalPress(config.NewKeybinding("k"))
		t.GlobalPress(config.NewKeybinding("d"))
		t.GlobalPress(config.NewKeybinding("u"))
		t.Views().MenuFilter().Content(Equals("ajkdu"))
		t.GlobalPress(config.NewKeybinding("<c-u>"))

		// The menu is still navigable, because the physical keys drive it whatever
		// the configuration says
		navigates("<down>", "<up>")
		navigates("<pgdown>", "<pgup>")
		navigates("<end>", "<home>")

		// And so are confirming and cancelling. Escape gives up the filter first.
		t.ExpectPopup().Menu().Filter("Toggle whitespace")
		t.GlobalPress(config.NewKeybinding("<esc>"))
		t.Views().MenuFilter().IsInvisible()
		t.Views().Menu().IsFocused().SelectedLine(Contains("Toggle whitespace"))

		t.ExpectPopup().Menu().Filter("Toggle whitespace")
		t.Views().Menu().SelectedLine(Contains("Toggle whitespace"))
		t.GlobalPress(config.NewKeybinding("<enter>"))
		t.Views().Files().IsFocused()
	},
})
