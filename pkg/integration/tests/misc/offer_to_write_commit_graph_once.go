package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OfferToWriteCommitGraphOnce = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Offer to write a commit-graph only once per session, even if loading the commits stays slow",
	ExtraEnvVars: map[string]string{
		// Loading the commits of a test repo is never slow
		"LAZYGIT_COMMIT_GRAPH_OFFER_THRESHOLD": "0s",
	},
	GitVersion:  Before("2.54.0"),
	SetupConfig: func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// More commits than lazygit loads in its first batch
		shell.CreateNEmptyCommits(400)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.ExpectPopup().Menu().
			Title(Equals("Load commits faster")).
			Cancel()

		// A new commit, so that lazygit runs git log again rather than reusing
		// the commits that it loaded before
		t.Shell().EmptyCommit("new commit")

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.Refresh)

		t.Views().Commits().
			TopLines(Contains("new commit"))
		t.Views().Files().IsFocused()
		t.FileSystem().PathNotPresent(".git/objects/info/commit-graph")
	},
})
