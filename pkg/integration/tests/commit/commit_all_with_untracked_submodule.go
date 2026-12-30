package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitAllWithUntrackedSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Committing with nothing staged offers to stage all files while .gitmodules lists a submodule whose directory is untracked",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "modules/sub")
		shell.RunCommand([]string{"git", "rm", "--cached", ".gitmodules", "modules/sub"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("?? .gitmodules").IsSelected(),
				Equals("?? modules/sub (submodule)"),
			).
			Press(keys.Files.CommitChanges).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("No files staged")).
					Content(Equals("You have not staged any files. Commit all files?")).
					Confirm()
				t.ExpectPopup().CommitMessagePanel().
					Type("add submodule").
					Confirm()
			}).
			IsEmpty()

		t.Views().Commits().
			Lines(
				Contains("add submodule"),
				Contains("first commit"),
			)
	},
})
