package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendHead = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend a WIP head commit with the staged changes",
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
			Lines(
				Contains("file2"),
			).
			Press(keys.Commits.AmendToCommit)

		t.ExpectPopup().Confirmation().
			Title(Equals("Amend last commit")).
			Content(AnyString()).
			Confirm()

		/* EXPECTED:
		t.Views().Files().
			IsEmpty()

		t.Views().Commits().
			Focus().
			Lines(
				Contains("WIP commit").IsSelected(),
			)

		t.Views().Main().
			Content(Contains("+file2 content"))
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Git command failed")).
			Confirm()
	},
})
