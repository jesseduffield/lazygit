package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DragAcrossOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, drag a commit of the current branch past a commit of another branch; dropping it above that commit leaves it in place",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("first", "2024-01-02T12:00:00")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("on other", "2024-01-03T12:00:00")
		shell.Checkout("feature")
		shell.EmptyCommitWithDate("second", "2024-01-04T12:00:00")
		shell.EmptyCommitWithDate("third", "2024-01-05T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			ClickAndHold(1, 1).
			// Below the commit of the other branch is above first, which is
			// where second is already
			MouseMove(1, 2).
			Lines(
				Contains("third"),
				Contains("second").IsSelected(),
				Contains("on other"),
				Contains("first"),
				Contains("base"),
			).
			MouseMove(1, 3).
			Lines(
				Contains("third"),
				Contains("second").IsSelected(),
				Contains("on other"),
				Contains("first"),
				Contains("drop here"),
				Contains("base"),
			).
			MouseRelease().
			Lines(
				Contains("third"),
				Contains("first"),
				Contains("second").IsSelected(),
				Contains("on other"),
				Contains("first"),
				Contains("base"),
			)
	},
})
