package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DontOfferToWriteCommitGraphForShortLog = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Don't offer to write a commit-graph if the first batch of commits has the whole log, because git then doesn't read more of the history than it outputs",
	ExtraEnvVars: map[string]string{
		// Loading the commits of a test repo is never slow
		"LAZYGIT_COMMIT_GRAPH_OFFER_THRESHOLD": "0s",
	},
	GitVersion:  Before("2.54.0"),
	SetupConfig: func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(3)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused()
		t.FileSystem().PathNotPresent(".git/objects/info/commit-graph")
	},
})
