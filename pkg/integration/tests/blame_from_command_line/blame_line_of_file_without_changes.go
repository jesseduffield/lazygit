package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineOfFileWithoutChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line of a file without changes; jumping back focuses the files panel, and jumping forward from there shows the origin again",
	ExtraCmdArgs: []string{"--blame=file.txt:2"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("01")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("02")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("02"),
				Contains("01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+2"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("02"))

		t.Views().Files().
			IsFocused().
			IsEmpty().
			Press(keys.Universal.JumpForward)

		t.Views().Commits().
			SelectedLine(Contains("01"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+2"),
			)
	},
})
