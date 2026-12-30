package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line of a file in a submodule enters the submodule; escape goes back to the parent repo",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.CloneIntoSubmodule("my_submodule", "my_submodule")
		shell.Commit("add submodule")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SendBlameRequest("my_submodule/dir/file.txt", 5).
			IsAccepted()

		t.Views().Status().
			Content(Contains("my_submodule"))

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
			PressEscape()

		t.Views().Commits().
			IsFocused().
			PressEscape()

		t.Views().Status().
			Content(Contains("repo → master"))

		t.Views().Commits().
			Lines(
				Contains("add submodule"),
				Contains("03"),
				Contains("02"),
				Contains("01"),
			)
	},
})
