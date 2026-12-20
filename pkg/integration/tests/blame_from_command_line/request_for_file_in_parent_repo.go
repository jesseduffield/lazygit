package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInParentRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line of a file in the parent repo of a submodule that the user entered switches to the parent repo; escape doesn't go anywhere from there",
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
		t.Views().Submodules().
			Focus().
			Lines(
				Contains("my_submodule").IsSelected(),
			).
			PressEnter()

		t.Views().Status().
			Content(Contains("my_submodule"))

		t.SendBlameRequest("dir/file.txt", 6).
			IsAccepted()

		t.Views().Status().
			Content(Contains("repo → master"))

		t.Views().Commits().
			Lines(
				Contains("add submodule"),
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
	},
})
