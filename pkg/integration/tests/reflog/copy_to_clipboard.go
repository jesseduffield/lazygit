package reflog

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyToClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the hash of a reflog commit to the clipboard",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		hash := t.Git().GetCommitHash("HEAD")

		t.Views().ReflogCommits().
			Focus().
			Lines(
				Contains("commit (initial): one").IsSelected(),
			).
			Press(keys.Universal.CopyToClipboard)

		/* EXPECTED:
		t.ExpectToast(Equals("'" + hash[:12] + "' copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals(hash[:12]))
		ACTUAL: */
		t.ExpectToast(Equals("'" + hash + "' copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals(hash))
	},
})
