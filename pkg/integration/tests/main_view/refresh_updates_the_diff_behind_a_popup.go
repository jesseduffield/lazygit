package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RefreshUpdatesTheDiffBehindAPopup = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh while a popup is open over the focused diff of a file updates the diff behind the popup",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "one\n")
		shell.Commit("one")
		shell.UpdateFile("file", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Content(Contains("+two")).
			Press(keys.Universal.OptionMenu)

		t.ExpectPopup().Menu().Title(Equals("Keybindings"))

		t.Shell().UpdateFile("file", "three\n")
		t.RefreshInBackground()

		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Cancel()

		t.Views().Main().
			IsFocused().
			/* EXPECTED:
			Content(Contains("+three"))
			ACTUAL: */
			Content(Contains("+two"))
	},
})
