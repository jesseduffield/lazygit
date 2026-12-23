package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfHunksOfRenamedFilesInMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origins of hunks of conflicts in files that one of the sides of a merge renamed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("ours-old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n")
		shell.CreateFileAndAdd("theirs-old.txt", "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\n")
		shell.Commit("add files")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("ours-old.txt", "1\n2\nthree feature\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\nfifteen feature\n16\n17\n18\n")
		shell.Commit("change three and fifteen on feature")
		shell.RunCommand([]string{"git", "mv", "theirs-old.txt", "theirs-new.txt"})
		shell.Commit("rename theirs on feature")
		shell.UpdateFileAndAdd("theirs-new.txt", "a\nb\nd\ne\nf\ng\nh\ni\nj\nk\nl\n")
		shell.Commit("delete c on feature")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "mv", "ours-old.txt", "ours-new.txt"})
		shell.Commit("rename ours on master")
		shell.UpdateFileAndAdd("ours-new.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n16\n17\n18\n")
		shell.Commit("change three and delete fifteen on master")
		shell.UpdateFileAndAdd("theirs-old.txt", "a\nb\nC\nd\ne\nf\ng\nh\ni\nj\nk\nl\n")
		shell.Commit("change c on master")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU ours-new.txt")).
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

		/* EXPECTED:
		t.Views().SubCommits().
			SelectedLine(Contains("change three and fifteen on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+three feature"),
			).
			Press(keys.Universal.JumpBack)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("no such path ours-new.txt in")).
			Confirm()

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Main.NextHunk).
			SelectPreviousItem().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		/* EXPECTED:
		t.Views().Commits().
			SelectedLine(Contains("change three and delete fifteen on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-15"),
			).
			Press(keys.Universal.JumpBack)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("no such path ours-new.txt in")).
			Confirm()

		t.Views().MergeConflicts().
			IsFocused().
			PressEscape()

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU theirs-new.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		/* EXPECTED:
		t.Views().SubCommits().
			SelectedLine(Contains("delete c on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-c"),
			).
			Press(keys.Universal.JumpBack)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("no such path theirs-new.txt in")).
			Confirm()

		t.Views().MergeConflicts().
			IsFocused()
	},
})
