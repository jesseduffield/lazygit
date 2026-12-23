package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsGotoTopAndBottom = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, going to the top or the bottom stops at the beginning of the staged section on the way",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("alpha", "one\n")
		shell.CreateFileAndAdd("bravo", "one\n")
		shell.CreateFileAndAdd("charlie", "one\n")
		shell.CreateFileAndAdd("delta", "one\n")
		shell.Commit("one")

		shell.UpdateFile("alpha", "two\n")
		shell.UpdateFile("bravo", "two\n")
		shell.UpdateFileAndAdd("charlie", "two\n")
		shell.UpdateFileAndAdd("delta", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("alpha")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("charlie")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("delta")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("delta")).
			Press(keys.Universal.GotoTop).
			SelectedLine(Contains("charlie")).
			Press(keys.Universal.GotoTop).
			SelectedLine(Contains("alpha"))
	},
})
