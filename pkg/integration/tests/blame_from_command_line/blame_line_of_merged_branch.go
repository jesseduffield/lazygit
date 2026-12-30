package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineOfMergedBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line, in a file with merge conflicts, where the line came from the branch being merged",
	ExtraCmdArgs: []string{"-b=file.txt:5"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo feature\n3\n")
		shell.Commit("change two on feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo master\n3\n")
		shell.Commit("change two on master")
		// This leaves the file as
		//   1
		//   <<<<<<< HEAD
		//   two master
		//   =======
		//   two feature
		//   >>>>>>> feature
		//   3
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().SubCommits().
			Title(Contains("feature")).
			Lines(
				Contains("unrelated change on feature"),
				Contains("change two on feature").IsSelected(),
				Contains("add file"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two feature"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Universal.JumpForward)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two feature"),
			)
	},
})
