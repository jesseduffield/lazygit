package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RevertWithConflictInReftableRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show a revert of a commit that conflicts in a repo that keeps its refs in a reftable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.45.0"),
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// Delete the .git dir that all tests start with by default
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "-c", "init.defaultBranch=master", "init", "--ref-format=reftable"})

		shell.CreateFileAndAdd("myfile", "")
		shell.Commit("add empty file")
		shell.UpdateFileAndAdd("myfile", "first line\n")
		shell.Commit("add first line")
		shell.UpdateFileAndAdd("myfile", "first line\nsecond line\n")
		shell.Commit("add second line")
		shell.RunCommandExpectError([]string{"git", "revert", "--no-edit", "HEAD^"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			/* EXPECTED:
			Lines(
				Contains("─── Pending reverts"),
				Contains("revert").Contains("CI <-- CONFLICT --- add first line"),
				Contains("─── Commits"),
				Contains("CI ○ add second line"),
				Contains("CI ○ add first line"),
				Contains("CI ○ add empty file"),
			)
			ACTUAL: */
			Lines(
				Contains("CI ○ add second line"),
				Contains("CI ○ add first line"),
				Contains("CI ○ add empty file"),
			)

		/* EXPECTED:
		t.Views().Information().Content(Contains("Reverting (Reset)"))
		ACTUAL: */
		t.Views().Information().Content(DoesNotContain("Reverting"))
	},
})
