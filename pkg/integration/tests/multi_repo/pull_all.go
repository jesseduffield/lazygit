package multi_repo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PullAll = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pull all repos: fast-forward those that are behind, report those that can't be, and skip one without an upstream",
	ExtraEnvVars: ceilingEnv,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupWorkspace(shell)

		shell.CreateDir("zeta")
		shell.Chdir("zeta")
		shell.Init()
		shell.EmptyCommit("initial")
		shell.Chdir("..")

		for _, repo := range []struct{ name, branch, remote string }{
			{name: "alpha", branch: "feature", remote: "alpha-remote"},
			{name: "beta", branch: "master", remote: "beta-remote"},
			{name: "org/gamma", branch: "master", remote: "gamma-remote"},
		} {
			shell.Chdir(repo.name)
			shell.CloneIntoRemote(repo.remote)
			shell.SetBranchUpstream(repo.branch, repo.remote+"/"+repo.branch)
			shell.EmptyCommit("second")
			shell.PushBranch(repo.remote, repo.branch)
			shell.HardReset("HEAD~1")
			switch repo.name {
			case "alpha":
				// Only a fetch can tell that alpha is behind
				shell.RunCommand([]string{"git", "update-ref", "refs/remotes/alpha-remote/feature", "HEAD"})
			case "org/gamma":
				// A plain pull would rebase the diverged branch
				shell.SetConfig("pull.rebase", "true")
				shell.EmptyCommit("local")
			}
			shell.Chdir(relativeBack(repo.name))
		}

		// With autostash, a pull would leave conflict markers in eta's file and
		// still report success
		shell.CreateDir("eta")
		shell.Chdir("eta")
		shell.Init()
		shell.CreateFileAndAdd("file", "original\n")
		shell.Commit("initial")
		shell.CloneIntoRemote("eta-remote")
		shell.SetBranchUpstream("master", "eta-remote/master")
		shell.UpdateFileAndAdd("file", "remote\n")
		shell.Commit("second")
		shell.PushBranch("eta-remote", "master")
		shell.HardReset("HEAD~1")
		shell.UpdateFile("file", "local\n")
		shell.SetConfig("merge.autostash", "true")
		shell.Chdir("..")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Lines(
			Contains("initial"),
		)

		t.Views().Repos().
			IsFocused().
			Lines(
				Contains("  *").Contains("alpha").DoesNotContain("↓"),
				MatchesRegexp(`↓1\s+beta\s+master\*`),
				MatchesRegexp(`↓1\s+eta\s+master\*`),
				MatchesRegexp(`↓1↑1\s+org/gamma`),
				Contains("zeta"),
			).
			Press(keys.Repos.PullAll)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Could not fast-forward: eta, org/gamma. See the command log for details.")).
			Confirm()

		t.Views().Repos().
			Lines(
				Contains("  *").Contains("alpha").DoesNotContain("↓"),
				Contains("beta").Contains("master*").DoesNotContain("↓"),
				MatchesRegexp(`↓1\s+eta\s+master\*`),
				MatchesRegexp(`↓1↑1\s+org/gamma`),
				Contains("zeta"),
			)

		// The pull also reloads the panels of the current repo
		t.Views().Commits().Lines(
			Contains("second"),
			Contains("initial"),
		)
	},
})
