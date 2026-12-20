package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInMergeOfTag = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a merge of a tag: the sub-commits panel shows the commits of the tag",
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
		shell.CreateAnnotatedTag("v1.0", "release", "HEAD")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "feature"})
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n")
		shell.Commit("change three on master")
		shell.RunCommandExpectError([]string{"git", "merge", "--no-edit", "v1.0"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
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
			Title(Contains("v1.0")).
			SelectedLine(Contains("change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			)
	},
})
