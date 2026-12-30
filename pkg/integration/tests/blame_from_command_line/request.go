package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Request = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ask a running lazygit to show the origin of a line of a file, as --server and --blame do; jumping back goes to the files panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus()

		// Line 6 of the working tree is line 5 of the index
		t.SendBlameRequest("dir/file.txt", 6).
			IsAccepted()

		t.Views().Commits().
			Lines(
				Contains("03"),
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Files().
			SelectedLine(Contains("file.txt"))

		t.Views().Main().
			IsFocused().
			Title(Equals("Unstaged changes")).
			SelectedLines(
				Equals(" five"),
			)
	},
})
