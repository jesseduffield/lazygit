package bisect

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var InReftableRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Bisect in a repo that keeps its refs in a reftable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.45.0"),
	SetupRepo: func(shell *Shell) {
		// Delete the .git dir that all tests start with by default
		shell.DeleteFile(".git")
		shell.RunCommand([]string{"git", "-c", "init.defaultBranch=master", "init", "--ref-format=reftable"})

		shell.
			CreateNCommits(6).
			StartBisect("HEAD", "HEAD~4")
	},
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Information().Content(Contains("Bisecting"))

		t.Views().Commits().
			IsFocused().
			/* EXPECTED:
			Lines(
				Contains("CI commit-06").Contains("<-- bad"),
				Contains("CI commit-05"),
				Contains("CI commit-04").Contains("<-- current").IsSelected(),
				Contains("CI commit-03"),
				Contains("CI commit-02").Contains("<-- good"),
				Contains("CI commit-01"),
			)
			ACTUAL: */
			Lines(
				Contains("CI commit-04").DoesNotContain("<--").IsSelected(),
				Contains("CI commit-03"),
				Contains("CI commit-02").DoesNotContain("<--"),
				Contains("CI commit-01"),
			)
	},
})
