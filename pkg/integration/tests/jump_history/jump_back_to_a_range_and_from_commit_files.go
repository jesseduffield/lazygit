package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackToARangeAndFromCommitFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going back to a jump from the diff of a range of commits selects the range again; going back to a jump from the commit files panel selects the commit in the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("commit-01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n")
		shell.Commit("commit-02")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("commit-03")
		shell.UpdateFileAndAdd("file.txt", "1\n2\n3\n4\nFIVE\n6\n7\n8\n9\n")
		shell.Commit("commit-04")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("commit-04")).
			Press(keys.Universal.RangeSelectDown).
			Lines(
				Contains("commit-04").IsSelected(),
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("commit-01"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-five")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("commit-04"),
				Contains("commit-03"),
				Contains("commit-02").IsSelected(),
				Contains("commit-01"),
			)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			Lines(
				Contains("commit-04").IsSelected(),
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("commit-01"),
			)

		t.Views().Main().
			IsFocused().
			Content(Contains("other.txt")).
			SelectedLines(
				Contains("-five"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			PressEscape().
			NavigateToLine(Contains("commit-04")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file.txt")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-five")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("commit-02"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			Lines(
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-five"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused()
	},
})
