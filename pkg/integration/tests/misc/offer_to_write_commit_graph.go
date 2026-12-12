package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OfferToWriteCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Offer to write a commit-graph when loading the commits is slow and the repo doesn't have one",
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
		t.FileSystem().PathNotPresent(".git/objects/info/commit-graph")

		t.ExpectPopup().Menu().
			Title(Equals("Load commits faster")).
			ContainsLines(
				Contains("Write commit-graph"),
				Contains("Don't ask again for this repository"),
			).
			Select(Contains("Write commit-graph")).
			Confirm()

		t.ExpectToast(Equals("Commit-graph written"))
		t.FileSystem().PathPresent(".git/objects/info/commit-graph")
	},
})
