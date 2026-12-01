package ui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResizeSidePanelsRendersMainViewAgain = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Render the main view again for its new width after the side panels have been resized",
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
			ContainsLines(Equals(" file | 100 "+strings.Repeat("+", 65))).
			ClickAndHold(-1, 3).
			MouseMove(-21, 3).
			MouseRelease()

		t.Views().Main().
			HasWidth(100).
			ContainsLines(Equals(" file | 100 "+strings.Repeat("+", 85))).
			DoubleClick(-1, 3)

		t.Views().Main().
			HasWidth(80).
			ContainsLines(Equals(" file | 100 " + strings.Repeat("+", 65)))
	},
})
