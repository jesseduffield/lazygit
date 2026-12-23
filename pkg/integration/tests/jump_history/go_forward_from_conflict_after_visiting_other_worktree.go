package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GoForwardFromConflictAfterVisitingOtherWorktree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Go forward from the merge conflicts view to the commits of the merged branch, after a jump from a conflict in another worktree went to the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo feature\n3\n")
		shell.Commit("change two on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo master\n3\n")
		shell.Commit("change two on master")
		shell.AddWorktree("master", "../linked-worktree", "other")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
		shell.RunCommandExpectError([]string{"git", "-C", "../linked-worktree", "merge", "feature"})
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
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			SelectedLine(Contains("change two on feature"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused()

		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Select).
			Lines(
				Contains("linked-worktree").IsSelected(),
				Contains("(main worktree)"),
			)

		t.Views().Files().
			Focus().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("two master"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change two on master"))

		t.Views().Main().
			IsFocused()

		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("(main worktree)")).
			Press(keys.Universal.Select).
			Lines(
				Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
			)

		t.Views().Files().
			Focus().
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Universal.JumpForward)

		/* EXPECTED:
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two feature"),
			)

		t.Views().SubCommits().
			SelectedLine(Contains("change two on feature"))
		ACTUAL: */
		t.ExpectToast(Equals("Disabled: There is no jump to go forward to"))
	},
})
