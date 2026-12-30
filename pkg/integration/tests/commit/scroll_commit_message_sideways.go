package commit

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ScrollCommitMessageSideways = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Scroll a commit message that is wider than its popup sideways, because the popup doesn't wrap it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ScrollHeight = 2
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("Wide message\n\n" + strings.Repeat("x", 300))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.ShowCommitMessage)

		// One event of the horizontal wheel scrolls by twice the scroll height
		t.Views().CommitMessageOverlay().
			IsFocused().
			OriginX(0).
			ScrollWheelRight().
			OriginX(4).
			Press(keys.Universal.ScrollLeft).
			OriginX(0)
	},
})
