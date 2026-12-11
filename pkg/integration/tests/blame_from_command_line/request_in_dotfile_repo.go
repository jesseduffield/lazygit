package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// git doesn't find the repo from the file, because the worktree has no .git
var RequestInDotfileRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line of a file in a dotfile repo that lazygit was started in with --git-dir and --work-tree",
	ExtraCmdArgs: []string{"--git-dir={{.actualPath}}/.bare", "--work-tree={{.actualPath}}/repo"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "init", "--bare", "../.bare"})
		gitInBareRepo := []string{"git", "--git-dir=../.bare", "--work-tree=."}
		shell.CreateFile("file.txt", "1\n2\n")
		shell.RunCommand(append(gitInBareRepo, "add", "file.txt"))
		shell.RunCommand(append(gitInBareRepo, "commit", "-m", "01"))
		shell.UpdateFile("file.txt", "1\ntwo\n")
		shell.RunCommand(append(gitInBareRepo, "commit", "-am", "02"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SendBlameRequest("file.txt", 1).
			IsAccepted()

		t.Views().Commits().
			Lines(
				Contains("02"),
				Contains("01").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+1"),
			)
	},
})
