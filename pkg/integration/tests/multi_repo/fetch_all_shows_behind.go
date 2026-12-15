package multi_repo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FetchAllShowsBehind = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Fetch all repos, see which one is behind its upstream, and show only that one",
	ExtraEnvVars: ceilingEnv,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupWorkspace(shell)

		// The remote gets a commit that beta's remote-tracking branch doesn't
		// know about until a fetch.
		shell.Chdir("beta")
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
		shell.EmptyCommit("second")
		shell.PushBranch("origin", "master")
		shell.RunCommand([]string{"git", "update-ref", "refs/remotes/origin/master", "HEAD~1"})
		shell.HardReset("HEAD~1")
		shell.Chdir("..")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Repos().
			IsFocused().
			Lines(
				Contains("  *").Contains("alpha"),
				Contains("beta").Contains("master*").DoesNotContain("↓"),
				Contains("org/gamma"),
			).
			Press(keys.Repos.FetchAll).
			Lines(
				Contains("  *").Contains("alpha"),
				MatchesRegexp(`↓1\s+beta\s+master\*`),
				Contains("org/gamma"),
			).
			Press(keys.Repos.ToggleOnlyBehind).
			Subtitle(Equals("Behind upstream")).
			Lines(
				Contains("beta").Contains("↓1").IsSelected(),
			).
			Press(keys.Repos.ToggleOnlyBehind).
			Subtitle(Equals("")).
			Lines(
				Contains("  *").Contains("alpha").IsSelected(),
				Contains("beta"),
				Contains("org/gamma"),
			)
	},
})
