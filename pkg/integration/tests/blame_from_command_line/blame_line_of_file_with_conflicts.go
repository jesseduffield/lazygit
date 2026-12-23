package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineOfFileWithConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line, in a file with merge conflicts; the line is blamed as it is in the working tree",
	ExtraCmdArgs: []string{"-b=file.txt:7"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n")
		shell.Commit("change three")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo feature\nthree\n")
		shell.Commit("change two on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo master\nthree\n")
		shell.Commit("change two on master")
		// This leaves the file as
		//   1
		//   <<<<<<< HEAD
		//   two master
		//   =======
		//   two feature
		//   >>>>>>> feature
		//   three
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("change two on master"),
				Contains("change three").IsSelected(),
				Contains("add file"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused()
	},
})
