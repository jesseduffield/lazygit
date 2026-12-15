package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfEmptyHunkInRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of an empty hunk on our side of a conflict in a rebase: the commit of the upstream branch that deleted the lines that the rebased commit changes. The parent of that commit isn't in the history of HEAD, since the rebase rewrote it.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "l1\nl2\nfunc old() {\n  body\n}\nl6\n")
		shell.Commit("add file")
		shell.NewBranch("topic")
		shell.UpdateFileAndAdd("file.txt", "l1 topic\nl2\nfunc old() {\n  body\n}\nl6\n")
		shell.Commit("change l1 on topic")
		shell.UpdateFileAndAdd("file.txt", "l1 topic\nl2\nfunc old() {\n  topic body\n}\nl6\n")
		shell.Commit("change old() on topic")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "l1\nl2\nl6\n")
		shell.Commit("delete old() on master")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on master")
		shell.Checkout("topic")
		shell.RunCommandExpectError([]string{"git", "rebase", "master"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("<-- CONFLICT --- change old() on topic"),
				Contains("─── Commits"),
				Contains("change l1 on topic"),
				Contains("unrelated change on master"),
				Contains("delete old() on master"),
				Contains("add file"),
			)

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<<"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("delete old() on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("-func old() {"),
			)
	},
})
