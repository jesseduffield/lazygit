package cherry_pick

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CherryPickConflictsInReftableRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Resolve the conflicts of a cherry-pick of several commits in a repo that keeps its refs in a reftable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.45.0"),
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// Delete the .git dir that all tests start with by default
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "-c", "init.defaultBranch=master", "init", "--ref-format=reftable"})

		shell.CreateFileAndAdd("file", "original\n")
		shell.Commit("original")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("file", "other\n")
		shell.Commit("change file on other")
		shell.CreateFileAndAdd("file2", "file2\n")
		shell.Commit("add file2 on other")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file", "master\n")
		shell.Commit("change file on master")
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "master..other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Information().Content(Contains("Cherry-picking (Reset)"))

		t.Views().Commits().
			Lines(
				Contains("─── Pending cherry-picks"),
				Contains("pick").Contains("add file2 on other"),
				/* EXPECTED:
				Contains("pick").Contains("<-- CONFLICT --- change file on other"),
				ACTUAL: */
				Contains("pick").Contains("change file on other").DoesNotContain("CONFLICT"),
				Contains("─── Commits"),
				Contains("change file on master"),
				Contains("original"),
			)

		t.Views().Files().
			Focus().
			SelectedLine(Contains("UU file")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Main.PickBothHunks)

		t.GlobalPress(keys.Universal.CreateRebaseOptionsMenu)
		t.ExpectPopup().Menu().
			Title(Equals("Cherry-pick options")).
			Select(Contains("continue")).
			Confirm()

		/* EXPECTED:
		t.Views().Commits().
			Lines(
				Contains("add file2 on other"),
				Contains("change file on other"),
				Contains("change file on master"),
				Contains("original"),
			)
		ACTUAL: */
		// Git applies the commit whose conflicts we have resolved again
		t.Common().AcknowledgeConflicts()
	},
})
