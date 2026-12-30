package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsLeaveMainViewAfterLastChange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, staging or unstaging the last change of a row in the focused main view goes back to the files panel, which selects the next row of the section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		cfg.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("both", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n")
		shell.CreateFileAndAdd("other", "one\n")
		shell.CreateFileAndAdd("staged", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("both", "1\n2\n3\n4\n5\n6\n7\n8\n9\nten\n")
		shell.UpdateFile("both", "one\n2\n3\n4\n5\n6\n7\n8\n9\nten\neleven\n")
		shell.UpdateFile("other", "two\n")
		shell.UpdateFileAndAdd("staged", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M both").IsSelected(),
				Equals("M other"),
				Equals("─── Staged changes"),
				Equals("M both"),
				Equals("M staged"),
			).
			PressEnter()

		// While the row has changes left, the main view stays focused
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-1"),
				Contains("+one"),
			).
			PressPrimaryAction().
			IsFocused().
			SelectedLines(
				Contains("+eleven"),
			).
			PressPrimaryAction()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M other").IsSelected(),
				Equals("─── Staged changes"),
				Equals("M both"),
				Equals("M staged"),
			).
			NavigateToLine(Equals("M staged")).
			PressEnter()

		// Unstaging works the same way
		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-one"),
				Contains("+two"),
			).
			PressPrimaryAction()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("M other"),
				Equals("M staged"),
				Equals("─── Staged changes"),
				Equals("M both").IsSelected(),
			)
	},
})
