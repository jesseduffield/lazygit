package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ReloadHandPickedRefsOnFocus = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When lazygit's window regains focus, it shows the hand-picked refs that another lazygit instance added",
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

		// The other instance adds two to what this one saved
		t.UpdateAppStateFile(func(state *config.AppState) {
			for gitDir, refs := range state.HandPickedRefs {
				state.HandPickedRefs[gitDir] = append(refs, "refs/heads/two")
			}
		})
		t.FocusIn()

		t.Views().Commits().
			Lines(
				Contains("on two"),
				Contains("on one"),
				Contains("base"),
			)

		t.Views().Branches().
			Lines(
				Contains("master").DoesNotContain("◉"),
				Contains("◉").Contains("two"),
				Contains("◉").Contains("one").IsSelected(),
			)
	},
})
