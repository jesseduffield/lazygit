package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInOtherRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line of a file in another repo switches to that repo",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.CloneNonBare("other")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Content(Contains("repo → master"))

		t.SendBlameRequest("../other/dir/file.txt", 5).
			IsAccepted()

		t.Views().Status().
			Content(Contains("other → master"))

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
			)
	},
})
