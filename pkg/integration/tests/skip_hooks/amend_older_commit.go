package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendOlderCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend a WIP commit below the head commit with the staged changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("WIP commit")
		shell.CreateFileAndAdd("file2", "file2 content")
		shell.Commit("head commit")
		shell.CreateFileAndAdd("file3", "file3 content")
		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("head commit").IsSelected(),
				Contains("WIP commit"),
			).
			NavigateToLine(Contains("WIP commit")).
			Press(keys.Commits.AmendToCommit)

		t.ExpectPopup().Confirmation().
			Title(Equals("Amend commit")).
			Content(AnyString()).
			Confirm()

		/* EXPECTED:
		t.Views().Files().
			IsEmpty()

		t.Views().Commits().
			Lines(
				Contains("head commit"),
				Contains("WIP commit").IsSelected(),
			)

		t.Views().Main().
			Content(Contains("+file3 content"))
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
