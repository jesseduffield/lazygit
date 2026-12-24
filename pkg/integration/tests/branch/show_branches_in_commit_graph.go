package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowBranchesInCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pick local branches for the commits panel to show, also without the whole git graph. A range of branches is shown unless all of them are shown already; then they are hidden.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("prototype")
		shell.EmptyCommitWithDate("first on prototype", "2024-01-03T12:00:00")
		shell.EmptyCommitWithDate("second on prototype", "2024-01-04T12:00:00")
		shell.NewBranchFrom("other", "master")
		shell.EmptyCommitWithDate("on other", "2024-01-05T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)

		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("other"),
				Contains("prototype"),
			).
			NavigateToLine(Contains("prototype")).
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("master").DoesNotContain("◉"),
				Contains("other").DoesNotContain("◉"),
				Contains("◉").Contains("prototype").IsSelected(),
			)

		t.Views().Commits().
			Lines(
				Contains("second on prototype"),
				Contains("first on prototype"),
				Contains("on master"),
				Contains("base"),
			)

		// One of the two branches is shown already
		t.Views().Branches().
			NavigateToLine(Contains("other")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("master").DoesNotContain("◉"),
				Contains("◉").Contains("other").IsSelected(),
				Contains("◉").Contains("prototype").IsSelected(),
			)

		t.Views().Commits().
			Lines(
				Contains("on other"),
				Contains("second on prototype"),
				Contains("first on prototype"),
				Contains("on master"),
				Contains("base"),
			)

		// Both of them are shown now
		t.Views().Branches().
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("master").DoesNotContain("◉"),
				Contains("other").DoesNotContain("◉").IsSelected(),
				Contains("prototype").DoesNotContain("◉").IsSelected(),
			)

		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)
	},
})
