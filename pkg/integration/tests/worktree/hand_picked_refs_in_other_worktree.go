package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HandPickedRefsInOtherWorktree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The worktrees of a repo share the hand-picked refs, also when switching back to a worktree that lazygit showed before",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("one")
		shell.EmptyCommitWithDate("on one", "2024-01-02T12:00:00")
		shell.NewBranchFrom("two", "master")
		shell.EmptyCommitWithDate("on two", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.AddWorktree("master", "../linked-worktree", "linked")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("one")).
			Press(keys.Branches.ToggleShowInGraph)

		t.Views().Commits().
			Lines(
				Contains("on one"),
				Contains("base"),
			)

		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("linked-worktree")).
			PressPrimaryAction()

		t.Views().Commits().
			Lines(
				Contains("on one"),
				Contains("base"),
			)

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("two")).
			Press(keys.Branches.ToggleShowInGraph)

		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("(main worktree)")).
			PressPrimaryAction()

		t.Views().Commits().
			Lines(
				Contains("on two"),
				Contains("on one"),
				Contains("base"),
			)
	},
})
