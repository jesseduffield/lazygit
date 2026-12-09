package config

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RelativeConfigDir = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Switch to a worktree in another directory after starting lazygit with a relative path to the config dir",
	// Relative to the repo, which lazygit starts in. It's the same dir that the
	// test runner passes with an absolute path; the last one wins.
	ExtraCmdArgs: []string{"--use-config-dir=../../used_config"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.EmptyCommit("initial commit")
		// One level deeper than the repo, so that the relative path doesn't
		// lead to the same dir from there
		shell.AddWorktree("mybranch", "../worktrees/linked-worktree", "newbranch")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Select)

		/* EXPECTED:
		t.Views().Worktrees().
			Lines(
				Contains("linked-worktree").IsSelected(),
				Contains("(main worktree)"),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("used_config/config.yml"))
	},
})
