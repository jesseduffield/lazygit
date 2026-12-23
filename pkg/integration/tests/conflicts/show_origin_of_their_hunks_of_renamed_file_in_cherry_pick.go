package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunksOfRenamedFileInCherryPick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origins of their hunks of conflicts in a cherry-pick, in a file that was renamed on the current branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n")
		shell.Commit("add file")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("old.txt", "1\n2\nthree other\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n16\n17\n18\n")
		shell.Commit("change three and delete fifteen")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "mv", "old.txt", "new.txt"})
		shell.Commit("rename on master")
		shell.UpdateFileAndAdd("new.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\nfifteen master\n16\n17\n18\n")
		shell.Commit("change three and fifteen on master")
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU new.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("three other"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		/* EXPECTED:
		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- change three and delete fifteen"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+three other"),
			).
			Press(keys.Universal.JumpBack)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("no such path new.txt in")).
			Confirm()

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Main.NextHunk).
			SelectedLines(
				Contains("======="),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		/* EXPECTED:
		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- change three and delete fifteen"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-15"),
			).
			Press(keys.Universal.JumpBack)
		ACTUAL: */
		t.ExpectToast(Equals("Couldn't find the lines that this side of the conflict deleted"))

		t.Views().MergeConflicts().
			IsFocused()
	},
})
