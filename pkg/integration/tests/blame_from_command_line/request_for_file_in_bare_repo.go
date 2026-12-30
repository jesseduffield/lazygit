package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInBareRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A running lazygit rejects a request to show the origin of a line of a file that isn't in the worktree of a repo",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.Clone("bare")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SendBlameRequest("../bare/HEAD", 1).
			IsRejected(MatchesRegexp(`^/.*/bare/HEAD is not in a git repository$`))

		t.Views().Status().
			Content(Contains("repo → master"))

		t.Views().Files().
			IsFocused()
	},
})
