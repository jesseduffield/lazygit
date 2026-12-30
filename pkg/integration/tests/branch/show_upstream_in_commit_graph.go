package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowUpstreamInCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pick the upstream of a branch for the commits panel to show from the upstream menu",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.EmptyCommitWithDate("on origin/feature", "2024-01-03T12:00:00")
		shell.PushBranchAndSetUpstream("origin", "feature")
		shell.HardReset("HEAD^")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("base"),
			)

		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature"),
			).
			Press(keys.Branches.SetUpstream)

		t.ExpectPopup().Menu().
			Title(Equals("Upstream options")).
			Select(Contains("Show upstream of selected branch in commit graph")).
			Tooltip(Contains("Disabled: The selected branch has no upstream")).
			Cancel()

		t.Views().Branches().
			NavigateToLine(Contains("feature")).
			Press(keys.Branches.SetUpstream)

		t.ExpectPopup().Menu().
			Title(Equals("Upstream options")).
			ContainsLines(Contains("e [ ] Show origin/feature in commit graph"))
		t.Views().Menu().Press(config.NewKeybinding("e"))

		t.Views().Commits().
			Lines(
				Contains("on origin/feature"),
				Contains("on feature"),
				Contains("base"),
			)

		t.Views().Branches().
			Press(keys.Branches.SetUpstream)

		t.ExpectPopup().Menu().
			Title(Equals("Upstream options")).
			Select(Contains("e [✓] Show origin/feature in commit graph")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("base"),
			)
	},
})
