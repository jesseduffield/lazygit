package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkWithSeveralMergeBases = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show origin of hunk can't find the commit that deleted the lines of an empty hunk in a merge with several merge bases, since the base of the conflicts is a merge of them that no commit has",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "a\nb\nc\n")
		shell.Commit("add file")
		shell.NewBranch("x")
		shell.CreateFileAndAdd("x.txt", "x\n")
		shell.Commit("x1")
		shell.Checkout("master")
		shell.NewBranch("y")
		shell.CreateFileAndAdd("y.txt", "y\n")
		shell.Commit("y1")
		shell.Checkout("x")
		shell.RunCommand([]string{"git", "merge", "--no-edit", "y"})
		shell.Checkout("y")
		shell.RunCommand([]string{"git", "merge", "--no-edit", "x~1"})
		shell.UpdateFileAndAdd("file.txt", "a\nb changed\nc\n")
		shell.Commit("change b on y")
		shell.Checkout("x")
		shell.UpdateFileAndAdd("file.txt", "a\nc\n")
		shell.Commit("delete b on x")
		shell.RunCommandExpectError([]string{"git", "merge", "y"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU file.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("Couldn't find the lines that this side of the conflict deleted"))
	},
})
