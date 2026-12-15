package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfOurHunk = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of our side of a conflict: the commit that changed them most recently, in the commits panel. Going back selects the hunk again, even after another conflict was resolved.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\n27\n28\n29\n30\n")
		shell.Commit("add file")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree theirs\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\nsixteen theirs\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\ntwenty-seven theirs\n28\n29\n30\n")
		shell.Commit("change three, sixteen and twenty-seven on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree ours\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\ntwenty-seven ours\n28\n29\n30\n")
		shell.Commit("change three and twenty-seven on master")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree ours\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\nfifteen ours\n16\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\ntwenty-seven ours\n28\n29\n30\n")
		shell.Commit("change fifteen on master")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("unrelated change")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree ours\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\nfifteen ours\nsixteen ours\n17\n18\n19\n20\n21\n22\n23\n24\n25\n26\ntwenty-seven ours\n28\n29\n30\n")
		shell.Commit("change sixteen on master")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
			PressEnter()

		// Of the two commits that changed the lines, the one that did so last
		t.Views().MergeConflicts().
			IsFocused().
			Press(keys.Main.NextHunk).
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("fifteen ours"),
				Contains("sixteen ours"),
				Contains("======="),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change sixteen on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+sixteen ours"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Files().
			SelectedLine(Contains("UU file.txt"))

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("fifteen ours"),
				Contains("sixteen ours"),
				Contains("======="),
			).
			// Resolving the first conflict makes the second one the first, and
			// the third one the second
			Press(keys.Main.PrevHunk).
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("three ours"),
				Contains("======="),
			).
			PressPrimaryAction().
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("fifteen ours"),
				Contains("sixteen ours"),
				Contains("======="),
			).
			SelectNextItem().
			Press(keys.Universal.JumpForward)

		t.Views().Commits().
			SelectedLine(Contains("change sixteen on master"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+sixteen ours"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("fifteen ours"),
				Contains("sixteen ours"),
				Contains("======="),
			)
	},
})
