package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineDuringBisect = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line while a bisect is in progress",
	ExtraCmdArgs: []string{"-b=file.txt:2"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n")
		shell.Commit("change two")
		shell.EmptyCommit("commit 03")
		shell.EmptyCommit("commit 04")
		shell.EmptyCommit("commit 05")
		shell.RunCommand([]string{"git", "bisect", "start", "HEAD", "HEAD~4"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			SelectedLine(Contains("change two"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			)
	},
})
