package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameModifiedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line that the working tree modifies; the line of the index that it replaces is blamed",
	ExtraCmdArgs: []string{"-b=dir/file.txt:2"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("03"),
				Contains("02"),
				Contains("01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+2"),
			)
	},
})
