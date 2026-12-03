package skip_hooks

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CreateFixupCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Create a fixup! commit when fixup! is one of the skip-hook prefixes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.SkipHookPrefixes = []string{"WIP", "fixup!"}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("commit")
		shell.CreateFileAndAdd("file2", "file2 content")

		addFailingPreCommitHook(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit").IsSelected(),
			).
			Press(keys.Commits.CreateFixupCommit)

		t.ExpectPopup().Menu().
			Title(Equals("Create fixup commit")).
			Select(Contains("fixup! commit")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("fixup! commit"),
				Contains("commit").IsSelected(),
			)
	},
})
