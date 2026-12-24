package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForgetDeletedHandPickedBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hand-picked branch is forgotten when it is deleted; a new branch of the same name isn't shown in the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("prototype")
		shell.EmptyCommitWithDate("on prototype", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("prototype")).
			Press(keys.Branches.ToggleShowInGraph)

		t.Views().Commits().
			Lines(
				Contains("on prototype"),
				Contains("on master"),
				Contains("base"),
			)

		// The files panel doesn't use the key of the global refresh for
		// anything else
		t.Views().Files().Focus()
		t.Shell().RunCommand([]string{"git", "branch", "-D", "prototype"})
		t.GlobalPress(keys.Universal.Refresh)

		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)

		t.Shell().
			NewBranchFrom("prototype", "master^").
			EmptyCommit("on new prototype").
			Checkout("master")
		t.GlobalPress(keys.Universal.Refresh)

		t.Views().Branches().
			Lines(
				Contains("master"),
				Contains("prototype").DoesNotContain("◉"),
			)

		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master"),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			ContainsLines(Contains("Hand-picked branches and tags (0)")).
			Cancel()
	},
})
