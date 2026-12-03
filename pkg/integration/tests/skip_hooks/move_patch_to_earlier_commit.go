package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MovePatchToEarlierCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a custom patch to an earlier WIP commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("WIP commit")
		shell.CreateFileAndAdd("file2", "file2 content")
		shell.CreateFileAndAdd("file3", "file3 content")
		shell.Commit("head commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("head commit").IsSelected(),
				Contains("WIP commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("file2"),
				Contains("file3"),
			).
			NavigateToLine(Contains("file2")).
			PressPrimaryAction().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("WIP commit"))

		t.Common().SelectPatchOption(Contains("Move patch to selected commit"))

		/* EXPECTED:
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("head commit"),
				Contains("WIP commit").IsSelected(),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("file1"),
				Contains("file2"),
			)
		ACTUAL: */
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("exit status 1")).
			Confirm()
	},
})
