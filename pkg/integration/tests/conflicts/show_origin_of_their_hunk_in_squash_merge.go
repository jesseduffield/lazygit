package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInSquashMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a squash merge: the commit of the merged branch that changed them last, in the sub-commits panel of the branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree feature\n4\n5\n")
		shell.Commit("change three on feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n")
		shell.Commit("change three on master")
		shell.RunCommandExpectError([]string{"git", "merge", "--squash", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU file.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			Title(Contains("feature")).
			SelectedLine(Contains("change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			)
	},
})
