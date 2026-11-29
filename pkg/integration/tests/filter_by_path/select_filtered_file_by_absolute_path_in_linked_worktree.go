package filter_by_path

import (
	"os"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectFilteredFileByAbsolutePathInLinkedWorktree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by the absolute path of a file in a linked worktree, then enter a commit and ensure the file is selected",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "")
		shell.CreateFileAndAdd("dir/file2", "")
		shell.Commit("add files")
		shell.AddWorktree("HEAD", "../linked-worktree", "mybranch")
		shell.Chdir("../linked-worktree")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		worktreeDir, _ := os.Getwd()

		t.GlobalPress(keys.Universal.FilteringMenu)
		t.ExpectPopup().Menu().
			Title(Equals("Filtering")).
			Select(Contains("Enter path to filter by")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Enter path:")).
			Type(filepath.Join(worktreeDir, "dir/file2")).
			Confirm()

		t.Views().Commits().
			Focus().
			Lines(
				Contains("add files").IsSelected(),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				/* EXPECTED:
				Equals("▼ /"),
				Equals("  ▼ dir"),
				Equals("    A file2").IsSelected(),
				Equals("  A file1"),
				ACTUAL: */
				Equals("▼ /").IsSelected(),
				Equals("  ▼ dir"),
				Equals("    A file2"),
				Equals("  A file1"),
			)
	},
})
