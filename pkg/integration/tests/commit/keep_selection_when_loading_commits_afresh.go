package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepSelectionWhenLoadingCommitsAfresh = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When a refresh loads the commits afresh, the selected commit is selected again once it arrives",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNEmptyCommits(350)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			FilterOrSearch("commit-0010").
			SelectedLineIdx(340).
			PressEscape()

		// The new tip is more than 300 commits above the old one, so the
		// commits are loaded afresh. The selected commit isn't among the first
		// 300 of them, and nor is the line it was on.
		t.Shell().CreateNEmptyCommits(400)
		t.Views().Files().
			Focus().
			Press(keys.Universal.Refresh)

		t.Views().Commits().
			Focus().
			Footer(Equals("741 of 750")).
			SelectedLine(Contains("commit-0010"))
	},
})
