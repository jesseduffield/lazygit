package jump_history

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var JumpBackToARevertEntry = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Go back to the diff of a revert entry; this selects the revert entry, not the reverted commit further down, which has the same hash",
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
		t.Views().Commits().
			Focus().
			Lines(
				Contains("─── Pending reverts"),
				Contains("revert").Contains("<-- CONFLICT --- raise timeout to 20"),
				Contains("─── Commits"),
				Contains("○ raise timeout to 30"),
				Contains("○ raise timeout to 20"),
				Contains("○ add timeout"),
			).
			NavigateToLine(Contains("<-- CONFLICT ---")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-timeout = 10")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("○ add timeout"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+timeout = 10"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			/* EXPECTED:
			SelectedLine(Contains("<-- CONFLICT --- raise timeout to 20"))
			ACTUAL: */
			SelectedLine(Contains("○ raise timeout to 20"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-timeout = 10"),
			).
			PressEscape()

		// The same for a jump from the files of the revert entry
		t.Views().Commits().
			IsFocused().
			NavigateToLine(Contains("<-- CONFLICT ---")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("file.txt").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-timeout = 10")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("○ add timeout"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+timeout = 10"),
			).
			Press(keys.Universal.JumpBack)

		t.Views().Commits().
			/* EXPECTED:
			SelectedLine(Contains("<-- CONFLICT --- raise timeout to 20"))
			ACTUAL: */
			SelectedLine(Contains("○ raise timeout to 20"))

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-timeout = 10"),
			)
	},
})
