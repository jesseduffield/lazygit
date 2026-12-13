package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackToARewrittenCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going back to a commit that was rewritten since says that it is gone",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-two")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("first commit"))

		t.Views().Main().
			IsFocused().
			PressEscape()

		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("second commit")).
			Press(keys.Commits.RenameCommit)

		t.ExpectPopup().CommitMessagePanel().
			Clear().
			Type("reworded commit").
			Confirm()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("reworded commit").IsSelected(),
				Contains("first commit"),
			).
			Press(keys.Universal.JumpBack)

		t.ExpectToast(MatchesRegexp(`^Commit [0-9a-f]+ is not in the list of commits any more$`))

		t.Views().Commits().
			IsFocused().
			Press(keys.Universal.JumpForward).
			SelectedLine(Contains("first commit"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			)
	},
})
