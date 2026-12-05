package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInFilesPanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of lines of the unstaged and the staged changes of a file; the commit that last changed a line is selected in the commits panel, whose diff gets the focus",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n4\n5\n6\n7\n8\n9\n")
		shell.Commit("second commit")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("third commit")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n3\n4\n5\n6\n7\neight\n9\n")
		shell.UpdateFile("file.txt", "1\ntwo //\n3\n4\n5\n6\n7\neight //\n9\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("file.txt")).
			Press(keys.Universal.FocusMainView)

		// A line of the unstaged changes is blamed on the index
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
				Contains("+two //"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("third commit"),
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused()

		// The index has a line that no commit has
		t.Views().Files().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
				Contains("+two //"),
			).
			SelectNextItem().
			SelectedLines(
				Contains("-eight"),
				Contains("+eight //"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.ExpectToast(Equals("This line hasn't been committed yet"))

		// A line of the staged changes is blamed on HEAD
		t.Views().Main().
			Press(keys.Universal.TogglePanel)

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-8"),
				Contains("+eight"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("third commit"),
				Contains("second commit"),
				Contains("first commit").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+8"),
			)
	},
})
