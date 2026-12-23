package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SectionsDiscardConflictedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, discarding a conflicted file in the unstaged section discards all of its changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shared.CreateMergeConflictFiles(shell)
		shell.CreateFile("untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  UU file1"),
				Equals("  UU file2"),
				Equals("─── Staged changes"),
			).
			NavigateToLine(Contains("file1")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the unstaged changes in 'file1'")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("UU file2").IsSelected(),
				Equals("─── Staged changes"),
			)

		t.FileSystem().FileContent("file1", Equals(shared.FirstChangeFileContent))

		// A directory with a conflicted file and other files
		t.Views().Files().
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("No filter")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  UU file2"),
				Equals("   ? untracked"),
				Equals("─── Staged changes"),
				Equals("A file3"),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the unstaged changes in '.'")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("─── Staged changes"),
				Equals("A file3").IsSelected(),
			)

		t.FileSystem().FileContent("file2", Equals(shared.FirstChangeFileContent))
		t.FileSystem().PathNotPresent("untracked")
	},
})
