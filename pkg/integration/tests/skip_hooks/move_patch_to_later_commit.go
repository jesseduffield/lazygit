package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MovePatchToLaterCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a custom patch from a WIP commit to a later WIP commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.CreateFileAndAdd("file2", "file2 content")
		shell.Commit("WIP one")
		shell.CreateFileAndAdd("file3", "file3 content")
		shell.Commit("WIP two")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("WIP two").IsSelected(),
				Contains("WIP one"),
			).
			NavigateToLine(Contains("WIP one")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("file1"),
				Contains("file2"),
			).
			NavigateToLine(Contains("file1")).
			PressPrimaryAction().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("WIP two"))

		t.Common().SelectPatchOption(Contains("Move patch to selected commit"))

		/* EXPECTED:
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("WIP two").IsSelected(),
				Contains("WIP one"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("file1"),
				Contains("file3"),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
