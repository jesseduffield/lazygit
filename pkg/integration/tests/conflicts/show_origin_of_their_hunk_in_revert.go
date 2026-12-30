package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfTheirHunkInRevert = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of the lines of their side of a conflict in a revert: the conflict entry in the commits panel, whose diff is that of the reverted commit the other way round. From there, the origin of the lines that it replaces is the reverted commit.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "one\ntimeout = 10\nthree\n")
		shell.Commit("add timeout")
		shell.UpdateFileAndAdd("file.txt", "one\ntimeout = 20\nthree\n")
		shell.Commit("raise timeout to 20")
		shell.UpdateFileAndAdd("file.txt", "one\ntimeout = 30\nthree\n")
		shell.Commit("raise timeout to 30")
		shell.RunCommandExpectError([]string{"git", "revert", "--no-edit", "HEAD~1"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file.txt").IsSelected(),
			).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			SelectedLines(
				Contains("======="),
				Contains("timeout = 10"),
				Contains(">>>>>>>"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- raise timeout to 20"))

		t.Views().Main().
			IsFocused().
			Content(Contains("-timeout = 20\n+timeout = 10")).
			SelectedLines(
				Contains("+timeout = 10"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("○ raise timeout to 20"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+timeout = 20"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			SelectedLine(Contains("<-- CONFLICT --- raise timeout to 20"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("======="),
				Contains("timeout = 10"),
				Contains(">>>>>>>"),
			)
	},
})
