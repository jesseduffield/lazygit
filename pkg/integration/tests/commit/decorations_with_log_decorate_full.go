package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DecorationsWithLogDecorateFull = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The commits panel shows the names of branches and tags without their refs/ prefixes, even if git's log.decorate config is 'full'",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("log.decorate", "full")
		shell.EmptyCommit("one")
		shell.CreateLightweightTag("v1", "HEAD")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("○ v1 one"),
			).
			Press(keys.Universal.NextScreenMode).
			Lines(
				Contains("○ (HEAD -> master, tag: v1) one"),
			)
	},
})
