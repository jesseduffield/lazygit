package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardOnlyStagedChangesAllOrNothing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding only the staged changes of several files does nothing if one of them has unstaged changes in the same place",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("fileA", "a\n")
		shell.CreateFileAndAdd("fileB", "b\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("fileA", "a\nstagedA\n")
		shell.UpdateFile("fileA", "a\nstagedA\nunstagedA\n")
		shell.UpdateFileAndAdd("fileB", "b\nstagedB\n")
		shell.UpdateFile("fileB", "b\nstagedB\nunstagedB\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  MM fileA"),
				Equals("  MM fileB"),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Discard changes")).
					Select(Contains("Discard only staged changes")).
					Confirm()

				t.ExpectPopup().Alert().
					Title(Equals("Error")).
					Content(Equals("Can't discard the staged changes of 'fileA', 'fileB', because there are unstaged changes in the same place. Stage or discard those first.")).
					Confirm()
			}).
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  MM fileA"),
				Equals("  MM fileB"),
			)

		t.FileSystem().FileContent("fileA", Equals("a\nstagedA\nunstagedA\n"))
		t.FileSystem().FileContent("fileB", Equals("b\nstagedB\nunstagedB\n"))
	},
})
