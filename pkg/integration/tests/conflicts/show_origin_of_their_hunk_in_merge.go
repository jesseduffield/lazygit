package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a merge: the commit of the merged branch that changed them last, in the sub-commits panel of the branch. Going back and forward works from the merge conflicts view too.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree feature\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("change three on feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree feature\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\ntwenty feature\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("change twenty on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("change three on master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\ntwenty master\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("change twenty on master")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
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
			).
			Press(keys.Universal.JumpForward)

		t.Views().SubCommits().
			SelectedLine(Contains("change three on feature"))

		// Go to another hunk without going back; the jump from there keeps the
		// history of the sub-commits panel
		t.Views().Files().
			Focus().
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Main.NextHunk).
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("twenty feature"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			SelectedLine(Contains("change twenty on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+twenty feature"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains("twenty feature"),
				Contains(">>>>>>>"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().SubCommits().
			SelectedLine(Contains("change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			)
	},
})
