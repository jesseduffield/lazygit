package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineOfCommitFarDown = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line whose commit is below the visible part of the commits panel; the commits panel scrolls to it",
	ExtraCmdArgs: []string{"--blame=file.txt:1"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n")
		shell.Commit("blamed")
		shell.CreateNCommits(60)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			SelectedLine(Contains("blamed")).
			SelectedLineIsVisible()

		t.Views().Main().
			IsFocused()
	},
})
