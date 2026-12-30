package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowRemoteBranchesInCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pick remote branches for the commits panel to show, also without the whole git graph",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("prototype")
		shell.EmptyCommitWithDate("on prototype", "2024-01-03T12:00:00")
		shell.PushBranch("origin", "prototype")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "prototype"})
		shell.EmptyCommitWithDate("on master", "2024-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)

		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin").IsSelected(),
			).
			PressEnter()

		t.Views().RemoteBranches().
			IsFocused().
			Lines(
				Contains("prototype").IsSelected(),
				Contains("master"),
			).
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("◉").Contains("prototype").IsSelected(),
				Contains("master").DoesNotContain("◉"),
			)

		t.Views().Commits().
			Lines(
				Contains("on prototype"),
				Contains("on master"),
				Contains("base"),
			)

		t.Views().RemoteBranches().
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("prototype").DoesNotContain("◉").IsSelected(),
				Contains("master"),
			)

		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)
	},
})
