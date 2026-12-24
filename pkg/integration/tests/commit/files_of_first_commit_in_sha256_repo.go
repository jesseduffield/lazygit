package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilesOfFirstCommitInSha256Repo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the files of the first commit in a repo that uses sha256 hashes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// Delete the .git dir that all tests start with by default
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "-c", "init.defaultBranch=master", "init", "--object-format=sha256"})

		shell.CreateFileAndAdd("file1", "content of file1\n")
		shell.CreateFileAndAdd("file2", "content of file2\n")
		shell.Commit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("first commit").IsSelected(),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			/* EXPECTED:
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  A file1"),
				Equals("  A file2"),
			).
			NavigateToLine(Contains("file2")).
			Tap(func() {
				t.Views().Main().Content(Contains("+content of file2"))
			})
			ACTUAL: */
			IsEmpty()
	},
})
