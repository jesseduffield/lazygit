package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DontOfferToWriteCommitGraphWithRecentGit = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Don't offer to write a commit-graph with git 2.54 and later, because git writes one during its automatic maintenance",
	ExtraEnvVars: map[string]string{
		// Loading the commits of a test repo is never slow
		"LAZYGIT_COMMIT_GRAPH_OFFER_THRESHOLD": "0s",
	},
	GitVersion:  AtLeast("2.54.0"),
	SetupConfig: func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// More commits than lazygit loads in its first batch
		shell.CreateNEmptyCommits(400)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused()
		t.FileSystem().PathNotPresent(".git/objects/info/commit-graph")
	},
})
