package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyDiffLinesOfRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy diff lines of a file that was renamed, in a commit's diff and in the staged changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// Emulate the clipboard by writing to a file.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
		shell.Commit("add")
		shell.RunCommand([]string{"git", "mv", "old.txt", "new.txt"})
		shell.UpdateFileAndAdd("new.txt", "1\n2\n3\nFOUR\n5\n6\n7\n8\n")
		shell.Commit("rename")

		shell.RunCommand([]string{"git", "mv", "new.txt", "newer.txt"})
		shell.UpdateFileAndAdd("newer.txt", "1\n2\n3\nFOUR\n5\nSIX\n7\n8\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("rename")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Equals(" 3")).
			Press(keys.Universal.ToggleRangeSelect).
			Press(keys.Universal.NextItem).
			Press(keys.Universal.NextItem).
			SelectedLines(
				Equals(" 3"),
				Equals("-4"),
				Equals("+FOUR"),
			).
			Press(keys.Universal.CopyToClipboard)

		/* EXPECTED:
		expectClipboard(t, Equals(" 3\n-4\n+FOUR\n"))
		ACTUAL: */
		expectClipboard(t, Equals("3\nFOUR\n"))

		t.Views().Files().
			Focus().
			NavigateToLine(Contains("newer.txt")).
			Press(keys.Universal.FocusMainView)

		t.Views().Secondary().
			IsFocused().
			NavigateToLine(Equals(" 5")).
			Press(keys.Universal.ToggleRangeSelect).
			Press(keys.Universal.NextItem).
			Press(keys.Universal.NextItem).
			SelectedLines(
				Equals(" 5"),
				Equals("-6"),
				Equals("+SIX"),
			).
			Press(keys.Universal.CopyToClipboard)

		/* EXPECTED:
		expectClipboard(t, Equals(" 5\n-6\n+SIX\n"))
		ACTUAL: */
		expectClipboard(t, Equals("5\nSIX\n"))
	},
})
