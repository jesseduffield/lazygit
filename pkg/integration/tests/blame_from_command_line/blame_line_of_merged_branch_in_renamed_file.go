package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineOfMergedBranchInRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line, in a file with merge conflicts, where the line came from the branch being merged, and the current branch renamed the file",
	ExtraCmdArgs: []string{"-b=new.txt:6"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("old.txt", "1\n2\nthree feature\n4\n5\n6\n7\n8\n")
		shell.Commit("change three on feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "mv", "old.txt", "new.txt"})
		shell.UpdateFileAndAdd("new.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n")
		shell.Commit("rename the file and change three on master")
		// This leaves the file as
		//   1
		//   2
		//   <<<<<<< HEAD:new.txt
		//   three master
		//   =======
		//   three feature
		//   >>>>>>> feature:old.txt
		//   4
		//   ...
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().SubCommits().
			Title(Contains("feature")).
			SelectedLine(Contains("change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			)
	},
})
