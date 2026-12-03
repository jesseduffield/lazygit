package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MovePatchToNewCommitBefore = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a custom patch to a new WIP commit before the original commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.CreateFileAndAdd("file2", "file2 content")
		shell.Commit("commit")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("file1"),
				Contains("file2"),
			).
			NavigateToLine(Contains("file1")).
			PressPrimaryAction()

		t.Common().SelectPatchOption(Contains("Move patch into new commit before the original commit"))

		t.ExpectPopup().CommitMessagePanel().
			Type("WIP new commit")

		t.Views().CommitMessage().
			/* EXPECTED:
			Subtitle(Contains("(hooks disabled)"))
			ACTUAL: */
			Subtitle(DoesNotContain("(hooks disabled)"))

		t.ExpectPopup().CommitMessagePanel().
			Confirm()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("commit").IsSelected(),
				Contains("WIP new commit"),
				Contains("first commit"),
			)
	},
})
