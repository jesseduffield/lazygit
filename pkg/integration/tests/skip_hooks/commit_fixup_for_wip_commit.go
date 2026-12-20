package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitFixupForWipCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Commit a fixup! commit for a WIP commit from the commit message panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("WIP commit")
		shell.CreateFileAndAdd("file2", "file2 content")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("fixup! WIP commit")

		t.Views().CommitMessage().
			Subtitle(Contains("(hooks disabled)"))

		t.ExpectPopup().CommitMessagePanel().
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("fixup! WIP commit"),
				Contains("WIP commit"),
			)
	},
})
