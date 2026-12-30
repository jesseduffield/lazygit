package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInSquashMergeStartedInLazygit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a squash merge that lazygit started. Its message replaces the list of commits that git writes, so lazygit records the merged commit in a file of its own, which it removes once the squash merge is committed.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().Git.Merging.SquashMergeMessage = "[SQUASHED] {{selectedRef}}"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree feature\n4\n5\n")
		shell.Commit("change three on feature")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree master\n4\n5\n")
		shell.Commit("change three on master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("feature"),
			).
			SelectNextItem().
			Press(keys.Branches.MergeIntoCurrentBranch)

		t.ExpectPopup().Menu().
			Title(Equals("Merge")).
			Select(Contains("Squash merge and commit")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Conflicts!")).
			Select(Contains("View conflicts")).
			Confirm()

		t.FileSystem().FileContent(".git/SQUASH_MSG", Equals("[SQUASHED] feature\n"))

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("UU file.txt")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().SubCommits().
			Title(Contains("feature")).
			SelectedLine(Contains("change three on feature"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three feature"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains("three feature"),
				Contains(">>>>>>>"),
			).
			PressPrimaryAction()

		t.Common().ContinueOnConflictsResolved("merge")

		t.Views().Commits().
			Lines(
				Contains("[SQUASHED] feature"),
				Contains("change three on master"),
				Contains("add file"),
			)

		t.FileSystem().PathNotPresent(".git/SQUASH_MSG")
		t.FileSystem().PathNotPresent(".git/LAZYGIT_SQUASH_MERGE_HEAD")
	},
})
