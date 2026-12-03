package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SwitchToEditorWhenRewording = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Reword a WIP commit in the commit message panel, then switch to the editor",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("WIP commit")
		shell.SetConfig("core.editor", "true")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("WIP commit").IsSelected(),
			).
			Press(keys.Commits.RenameCommit)

		t.ExpectPopup().CommitMessagePanel().
			Type(" reworded").
			SwitchToEditor()

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("WIP commit reworded"),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
