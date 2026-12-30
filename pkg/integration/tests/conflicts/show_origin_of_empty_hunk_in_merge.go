package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkInMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of an empty hunk of a conflict in a merge: the commit that deleted the lines that the other side changes, with the deleted lines in its diff. On their side, it is in the sub-commits panel of the merged branch; on our side, in the commits panel.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("theirs.txt", "l1\nl2\nfunc old() {\n  body\n}\nl6\n")
		shell.CreateFileAndAdd("ours.txt", "l1\nl2\nfunc other() {\n  body\n}\nl6\n")
		shell.Commit("add files")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("unrelated.txt", "a\n")
		shell.Commit("unrelated change on feature")
		shell.UpdateFileAndAdd("theirs.txt", "l1\nl2\nl6\n")
		shell.Commit("delete old() on feature")
		shell.UpdateFileAndAdd("ours.txt", "l1\nl2\nfunc other() {\n  feature body\n}\nl6\n")
		shell.Commit("change other() on feature")
		shell.UpdateFileAndAdd("unrelated.txt", "b\n")
		shell.Commit("another unrelated change on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("theirs.txt", "l1\nl2\nfunc old() {\n  master body\n}\nl6\n")
		shell.Commit("change old() on master")
		shell.UpdateFileAndAdd("ours.txt", "l1\nl2\nl6\n")
		shell.Commit("delete other() on master")
		shell.CreateFileAndAdd("unrelated2.txt", "a\n")
		shell.Commit("unrelated change on master")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU theirs.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			SelectedLine(Contains("delete old() on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-func old() {"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains(">>>>>>>"),
			).
			PressEscape()

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU ours.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectPreviousItem().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("delete other() on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-func other() {"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			)
	},
})
