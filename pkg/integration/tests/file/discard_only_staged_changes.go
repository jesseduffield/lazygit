package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardOnlyStagedChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discard only the staged changes of the files in a directory, keeping the unstaged ones",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/staged", "one\n")
		shell.CreateFileAndAdd("dir/both", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n")
		shell.CreateFileAndAdd("dir/unstaged", "one\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("dir/staged", "one\nstaged\n")
		shell.CreateFileAndAdd("dir/added", "added\n")
		shell.UpdateFileAndAdd("dir/both", "1\nSTAGED\n2\n3\n4\n5\n6\n7\n8\n9\n10\n")
		shell.UpdateFile("dir/both", "1\nSTAGED\n2\n3\n4\n5\n6\n7\n8\n9\nUNSTAGED\n10\n")
		shell.UpdateFile("dir/unstaged", "one\nunstaged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ dir").IsSelected(),
				Equals("  A  added"),
				Equals("  MM both"),
				Equals("  M  staged"),
				Equals("   M unstaged"),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Discard changes")).
					Select(Contains("Discard only staged changes")).
					Tooltip(Contains("Discard the staged changes in 'dir' from both the index and the working tree, and keep the unstaged ones.")).
					Confirm()
			}).
			Lines(
				Equals("▼ dir").IsSelected(),
				Equals("   M both"),
				Equals("   M unstaged"),
			)

		t.FileSystem().PathNotPresent("dir/added")
		t.FileSystem().FileContent("dir/staged", Equals("one\n"))
		t.FileSystem().FileContent("dir/both", Equals("1\n2\n3\n4\n5\n6\n7\n8\n9\nUNSTAGED\n10\n"))
		t.FileSystem().FileContent("dir/unstaged", Equals("one\nunstaged\n"))
	},
})
