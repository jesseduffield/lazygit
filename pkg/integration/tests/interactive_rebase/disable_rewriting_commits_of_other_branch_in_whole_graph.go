package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DisableRewritingCommitsOfOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, the commands that rewrite commits are disabled for the commits of other branches",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.CreateFileAndAdd("feature-file", "content\n")
		shell.EmptyCommitWithDate("first on feature", "2024-01-02T12:00:00")
		shell.EmptyCommitWithDate("second on feature", "2024-01-05T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("first on master", "2024-01-03T12:00:00")
		shell.CreateFileAndAdd("master-file", "content\n")
		shell.EmptyCommitWithDate("second on master", "2024-01-04T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		disabled := "Disabled: Only available for commits of the current branch"

		t.Views().Commits().
			Focus().
			Lines(
				Contains("second on feature").IsSelected(),
				Contains("first on feature"),
				Contains("second on master"),
				Contains("first on master"),
				Contains("base"),
			).
			NavigateToLine(Contains("second on master"))

		for _, key := range []config.Keybinding{
			keys.Commits.SquashDown,
			keys.Commits.MarkCommitAsFixup,
			keys.Commits.RenameCommitWithEditor,
			keys.Universal.Remove,
			keys.Universal.Edit,
			keys.Commits.MoveDownCommit,
			keys.Commits.MoveUpCommit,
			keys.Commits.ResetCommitAuthor,
			keys.Commits.CreateFixupCommit,
		} {
			t.Views().Commits().Press(key)
			t.ExpectToast(Equals(disabled))
		}

		t.Views().Commits().
			Press(keys.Commits.SquashAboveCommits)

		t.ExpectPopup().Menu().
			Title(Equals("Apply fixup commits")).
			Select(Contains("Above the selected commit")).
			Tooltip(Contains(disabled)).
			Cancel()

		t.Views().Commits().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("master-file").IsSelected(),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Only available for commits of the current branch")).
			Confirm()

		// A patch from a commit of the current branch can't be moved to a
		// commit of another branch
		t.Views().CommitFiles().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("first on feature")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("feature-file").IsSelected(),
			).
			PressPrimaryAction().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("first on master"))

		t.GlobalPress(keys.Universal.CreatePatchOptionsMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Patch options")).
			Select(Contains("Move patch to selected commit")).
			Tooltip(Contains(disabled)).
			Cancel()
	},
})
