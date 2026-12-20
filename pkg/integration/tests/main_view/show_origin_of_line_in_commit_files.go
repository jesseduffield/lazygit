package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInCommitFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line of the diff of a file in the commit files panel; this goes back to the commits panel, where the commit that last changed the line is selected, and the line in the commit's diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/file.txt", "one\ntwo\nthree\n")
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("first commit")
		shell.CreateFileAndAdd("added.txt", "added\n")
		shell.UpdateFileAndAdd("dir/file.txt", "one\nTWO\nthree\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  A added.txt"),
				Equals("  ▼ dir"),
				Equals("    M file.txt"),
			).
			NavigateToLine(Contains("file.txt")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-two")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("second commit"),
				Contains("first commit").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			Content(Contains("first commit")).
			Content(Contains("other.txt")).
			SelectedLines(
				Contains("+two"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			SelectedLine(Contains("first commit"))
	},
})
