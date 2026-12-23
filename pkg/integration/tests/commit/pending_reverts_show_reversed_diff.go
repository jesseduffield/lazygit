package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PendingRevertsShowReversedDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While reverting a range of commits, the revert entries show the diff that the revert applies, which is the diff of their commit the other way round",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("myfile", "")
		shell.CreateFileAndAdd("otherfile", "a\nb\nc\n")
		shell.Commit("add files")
		shell.UpdateFileAndAdd("otherfile", "b\nc\n")
		shell.CreateFileAndAdd("newfile", "new\n")
		shell.Commit("remove a")
		shell.UpdateFileAndAdd("myfile", "first line\n")
		shell.Commit("add first line")
		shell.UpdateFileAndAdd("myfile", "first line\nsecond line\n")
		shell.Commit("add second line")
		shell.RunCommandExpectError([]string{"git", "revert", "--no-edit", "HEAD~3..HEAD~1"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("─── Pending reverts"),
				Contains("revert").Contains("CI remove a"),
				Contains("revert").Contains("CI <-- CONFLICT --- add first line"),
				Contains("─── Commits"),
				Contains("CI ○ add second line"),
				Contains("CI ○ add first line"),
				Contains("CI ○ remove a"),
				Contains("CI ○ add files"),
			).
			NavigateToLine(Contains("<-- CONFLICT ---"))

		t.Views().Main().
			Content(Contains("-first line")).
			Content(DoesNotContain("+first line"))

		t.Views().Commits().
			NavigateToLine(Contains("revert").Contains("CI remove a")).
			Press(keys.Universal.FocusMainView)

		// A line is where it is in the file as the revert leaves it, which is
		// as it was before the commit
		t.Views().Main().
			IsFocused().
			Content(Contains("+a\n b\n c")).
			Content(Contains("-new")).
			NavigateToLine(Equals(" c")).
			Press(keys.Universal.Edit).
			PressEscape()

		t.FileSystem().FileContent("edit-command", Contains("otherfile:2\n"))

		t.Views().Commits().
			IsFocused().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("D newfile"),
				Contains("M otherfile"),
			).
			NavigateToLine(Contains("otherfile")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Content(Contains("+a\n b\n c")).
			NavigateToLine(Equals(" b")).
			Press(keys.Universal.Edit)

		t.FileSystem().FileContent("edit-command", Contains("otherfile:1\n"))
	},
})
