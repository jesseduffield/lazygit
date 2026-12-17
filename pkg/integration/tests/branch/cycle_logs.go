package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CycleLogs = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cycle through the logs that the main view shows for the selected branch or tag",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.BranchLogs = []config.BranchLogConfig{
			{CustomLogCommand: `echo "log1 of {{branchName}}"`},
			{CustomLogCommand: `echo "log2 of {{branchName}}"`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CreateLightweightTag("tag-a", "HEAD")
		shell.NewBranch("branch-a")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("branch-a").IsSelected(),
				Contains("master"),
			)
		t.Views().Main().
			Title(Equals("Log (1 of 2)")).
			Content(Contains("log1 of").Contains("refs/heads/branch-a"))

		t.Views().Branches().
			Press(keys.Universal.CycleDiffRenderers)
		t.Views().Main().
			Title(Equals("Log (2 of 2)")).
			Content(Contains("log2 of").Contains("refs/heads/branch-a"))

		// The picked log stays when another branch is selected
		t.Views().Branches().
			NavigateToLine(Contains("master"))
		t.Views().Main().
			Title(Equals("Log (2 of 2)")).
			Content(Contains("log2 of").Contains("refs/heads/master"))

		// The tags panel shows the same logs
		t.Views().Tags().
			Focus()
		t.Views().Main().
			Title(Equals("Tag (2 of 2)")).
			Content(Contains("log2 of").Contains("refs/tags/tag-a"))

		t.Views().Tags().
			Press(keys.Universal.CycleDiffRenderersReverse)
		t.Views().Main().
			Title(Equals("Tag (1 of 2)")).
			Content(Contains("log1 of").Contains("refs/tags/tag-a"))

		t.Views().Tags().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(keys.Universal.CycleDiffRenderers).
			Title(Equals("Tag (2 of 2)")).
			Content(Contains("log2 of").Contains("refs/tags/tag-a"))
	},
})
