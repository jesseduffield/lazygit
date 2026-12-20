package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var LoadSubCommitsInBackground = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The sub-commits panel shows the first 300 commits of a branch right away, and loads the others in the background",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first")
		shell.NewBranch("feature")
		shell.CreateNEmptyCommits(400)
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Footer(Equals("1 of 401")).
			SelectedLine(Contains("commit-0400")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("commit-0001")).
			PressEscape()

		// Entering the branch again, before or after all of its commits
		// arrived, shows all of them too
		t.Views().Branches().
			IsFocused().
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Footer(Equals("1 of 401")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("commit-0001"))
	},
})
