package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowCommitMessage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the whole message of a commit in a popup, from the commits panel, its focused diff, the commit files panel, the diff of a commit file, the sub-commits panel and the reflog panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntwo\nthree\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("file.txt", "one\nTWO\nthree\n")
		shell.Commit("Capitalize two\n\nThe body says why.\n\nIt has two paragraphs.")
		shell.NewBranch("feature")
		shell.EmptyCommit("feature commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("Capitalize two").IsSelected(),
				Contains("first"),
			).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Title(Equals("Commit message")).
			Content(Contains("Capitalize two")).
			Content(Contains("The body says why.")).
			Content(Contains("It has two paragraphs.")).
			PressEscape()

		t.Views().CommitMessageOverlay().IsInvisible()

		t.Views().Commits().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+TWO")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("It has two paragraphs.")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().IsInvisible()

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+TWO"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("file.txt").IsSelected(),
			).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("It has two paragraphs.")).
			PressEscape()

		t.Views().CommitFiles().
			IsFocused().
			PressEnter()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+TWO")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("It has two paragraphs.")).
			PressEscape()

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+TWO"),
			)

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Lines(
				Contains("feature commit").IsSelected(),
				Contains("Capitalize two"),
				Contains("first"),
			).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("feature commit")).
			PressEscape()

		t.Views().SubCommits().
			IsFocused()

		t.Views().ReflogCommits().
			Focus().
			SelectedLine(Contains("checkout: moving from feature to master")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("It has two paragraphs.")).
			PressEscape()

		t.Views().ReflogCommits().
			IsFocused()
	},
})
