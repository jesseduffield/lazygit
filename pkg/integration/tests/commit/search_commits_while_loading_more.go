package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SearchCommitsWhileLoadingMore = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A search in the commits panel counts the commits that are loaded in the background after it started",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNEmptyCommits(100)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			FilterOrSearch("commit-00")

		t.Views().Search().Content(Contains("matches for 'commit-00' (1 of 99)"))

		// The new tip is more than 300 commits above the old one, so the
		// commits are loaded afresh: the first 300 of them right away, and the
		// others in the background
		t.Shell().CreateNEmptyCommits(400)
		t.Views().Files().
			Focus().
			Press(keys.Universal.Refresh)

		t.Views().Commits().
			Focus().
			Footer(Contains("of 500"))

		// The commit that the search selected arrives in the background and
		// is selected again; it is the 100th match now
		t.Views().Search().Content(Contains("matches for 'commit-00' (100 of 198)"))
	},
})
