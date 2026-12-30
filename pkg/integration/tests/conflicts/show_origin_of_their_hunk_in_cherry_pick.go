package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInCherryPick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a cherry-pick: the commit being picked, as the conflict entry in the commits panel, or for lines that it didn't change, the commits that last changed them before it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n")
		shell.CreateFileAndAdd("list.txt", "a\nb\nc\n")
		shell.Commit("add files")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree other\n4\n5\n")
		shell.UpdateFileAndAdd("list.txt", "a\nc\n")
		shell.Commit("change three and delete b")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n")
		shell.UpdateFileAndAdd("list.txt", "A\nB\nC\n")
		shell.Commit("change three and the list on master")
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("─── Pending cherry-picks"),
				Contains("pick").Contains("<-- CONFLICT --- change three and delete b"),
				Contains("─── Commits"),
				Contains("change three and the list on master"),
				Contains("add files"),
			)

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU file.txt")).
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

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- change three and delete b"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three other"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			PressEscape()

		// The commit being picked deleted a line here, but didn't change the
		// lines on their side
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU list.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Equals("a"),
				Equals("c"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("add files"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+a"),
			)
	},
})
