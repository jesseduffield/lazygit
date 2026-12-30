package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

func setupForAmendTests(shell *Shell) {
	shell.EmptyCommit("base commit")
	shell.NewBranch("branch")
	shell.Checkout("master")
	shell.CreateFileAndAdd("file1", "master")
	shell.Commit("file1 changed in master")
	shell.Checkout("branch")
	shell.UpdateFileAndAdd("file2", "two")
	shell.Commit("commit two")
	shell.CreateFileAndAdd("file1", "branch")
	shell.Commit("file1 changed in branch")
	shell.UpdateFileAndAdd("file3", "three")
	shell.Commit("commit three")
}

func doTheRebaseForAmendTests(t *TestDriver, keys config.KeybindingConfig) {
	t.Views().Commits().
		Focus().
		Lines(
			Contains("commit three").IsSelected(),
			Contains("file1 changed in branch"),
			Contains("commit two"),
			Contains("base commit"),
		)
	t.Views().Branches().
		Focus().
		NavigateToLine(Contains("master")).
		Press(keys.Branches.RebaseBranch).
		Tap(func() {
			t.ExpectPopup().Menu().
				Title(Equals("Rebase 'branch'")).
				Select(Contains("Simple rebase")).
				Confirm()
			t.Common().AcknowledgeConflicts()
		})

	t.Views().Commits().
		Lines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit three"),
			Contains("pick").Contains("<-- CONFLICT --- file1 changed in branch").IsSelected(),
			Contains("─── Commits"),
			Contains("commit two"),
			Contains("file1 changed in master"),
			Contains("base commit"),
		)

	t.Views().Files().
		Focus().
		PressEnter()

	t.Views().MergeConflicts().
		IsFocused().
		SelectNextItem(). // choose "incoming"
		PressPrimaryAction()

	t.ExpectPopup().Confirmation().
		Title(Equals("Continue")).
		Content(Contains("All merge conflicts resolved. Continue the rebase?")).
		Cancel()
}

func checkCommitContainsChange(t *TestDriver, commitSubject string, change string) {
	t.Views().Commits().
		Focus().
		NavigateToLine(Contains(commitSubject))
	t.Views().Main().
		Content(Contains(change))
}

func checkBlockingHook(t *TestDriver, keys config.KeybindingConfig) {
	// Shared function for tests using the blockingHook pre-commit hook for testing hook skipping
	// Stage first file
	t.Views().Files().
		IsFocused().
		PressPrimaryAction().
		Press(keys.Files.CommitChanges)

	// Try to commit with hook
	t.ExpectPopup().CommitMessagePanel().
		Title(Equals("Commit summary")).
		Type("Commit should fail").
		Confirm()

	t.ExpectPopup().Alert().
		Title(Equals("Error")).
		Content(Contains("Git command failed.")).
		Confirm()

	// Clear the message
	t.Views().Files().
		IsFocused().
		Press(keys.Files.CommitChanges)

	t.ExpectPopup().CommitMessagePanel().
		Title(Equals("Commit summary")).
		Clear().
		Cancel()

	// Unstage the file
	t.Views().Files().
		IsFocused().
		PressPrimaryAction()
}

// setupForWholeGraphBranchesTests makes a repo in which each value of
// git.log.wholeGraphBranches shows other commits. feature is checked out; its
// upstream origin/feature has a commit that feature doesn't have. The branch
// local has no upstream, the remote branch origin/remote no local branch, and
// the tag v1.0 no branch at all.
func setupForWholeGraphBranchesTests(shell *Shell) {
	shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
	shell.CloneIntoRemote("origin")

	shell.NewBranch("feature")
	shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
	shell.EmptyCommitWithDate("on origin/feature", "2024-01-06T12:00:00")
	shell.PushBranchAndSetUpstream("origin", "feature")
	shell.HardReset("HEAD^")

	shell.NewBranchFrom("local", "master")
	shell.EmptyCommitWithDate("on local branch", "2024-01-03T12:00:00")

	shell.NewBranchFrom("remote", "master")
	shell.EmptyCommitWithDate("on remote branch", "2024-01-04T12:00:00")
	shell.PushBranch("origin", "remote")

	shell.NewBranchFrom("tagged", "master")
	shell.EmptyCommitWithDate("tagged", "2024-01-05T12:00:00")
	shell.CreateLightweightTag("v1.0", "HEAD")

	shell.Checkout("feature")
	shell.RunCommand([]string{"git", "branch", "-D", "remote", "tagged"})
}
