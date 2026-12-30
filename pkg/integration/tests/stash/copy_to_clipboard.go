package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyToClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the ref of a stash entry to the clipboard",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			EmptyCommit("initial commit").
			CreateFileAndAdd("file-1", "content").
			Stash("foo").
			CreateFileAndAdd("file-2", "content").
			Stash("bar")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Stash().
			Focus().
			Lines(
				Contains("On master: bar").IsSelected(),
				Contains("On master: foo"),
			).
			SelectNextItem().
			Press(keys.Universal.CopyToClipboard)

		t.ExpectToast(Equals("'stash@{1}' copied to clipboard"))

		t.FileSystem().FileContent("clipboard", Equals("stash@{1}"))
	},
})
