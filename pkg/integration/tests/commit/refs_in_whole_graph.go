package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RefsInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The whole git graph shows the commits of all local and remote branches and of all tags, but not those of other refs such as the stash or notes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
		cfg.GetUserConfig().Git.Log.WholeGraphBranches = "all"
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.CloneIntoRemote("origin")

		shell.NewBranch("local")
		shell.EmptyCommitWithDate("on local branch", "2024-01-02T12:00:00")

		shell.NewBranchFrom("remote", "master")
		shell.EmptyCommitWithDate("on remote branch", "2024-01-03T12:00:00")
		shell.PushBranch("origin", "remote")

		shell.NewBranchFrom("tagged", "master")
		shell.EmptyCommitWithDate("tagged", "2024-01-04T12:00:00")
		shell.CreateLightweightTag("v1.0", "HEAD")

		shell.NewBranchFrom("prefetched", "master")
		shell.EmptyCommitWithDate("prefetched", "2024-01-05T12:00:00")
		shell.RunCommand([]string{"git", "update-ref", "refs/prefetch/remotes/origin/prefetched", "HEAD"})

		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "remote", "tagged", "prefetched"})

		shell.RunCommand([]string{"git", "notes", "add", "-m", "a note", "HEAD"})
		shell.CreateFileAndAdd("file", "content")
		shell.Stash("stashed")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("tagged"),
				Contains("on remote branch"),
				Contains("on local branch"),
				Contains("base"),
			)
	},
})
