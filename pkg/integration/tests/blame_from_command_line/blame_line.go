package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line of a file given on the command line; jumping back goes to the files panel, with the head commit selected again",
	ExtraCmdArgs: []string{"--blame=dir/file.txt:6"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Line 6 of the working tree is line 5 of the index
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
