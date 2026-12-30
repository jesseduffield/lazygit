package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var LoadCommitsInBackground = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The commits panel shows the first 300 commits right away, and loads the others in the background",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNEmptyCommits(400)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Footer(Equals("1 of 400")).
			SelectedLine(Contains("commit-0400")).
			Press(keys.Universal.GotoBottom).
			SelectedLine(Contains("commit-0001"))
	},
})
