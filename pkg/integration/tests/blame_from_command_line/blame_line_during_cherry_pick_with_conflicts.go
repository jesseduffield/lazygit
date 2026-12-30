package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineDuringCherryPickWithConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line while a cherry-pick is stopped at conflicts",
	ExtraCmdArgs: []string{"-b=file.txt:3"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo other\n3\n")
		shell.Commit("change two on other")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo master\n3\n")
		shell.Commit("change two on master")
		// This leaves the file as
		//   1
		//   <<<<<<< HEAD
		//   two master
		//   =======
		//   two other
		//   >>>>>>> (change two on other)
		//   3
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("─── Pending cherry-picks"),
				Contains("pick").Contains("<-- CONFLICT --- change two on other"),
				Contains("─── Commits"),
				Contains("change two on master").IsSelected(),
				Contains("add file"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two master"),
			)
	},
})
