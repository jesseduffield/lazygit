package commit

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ScrollCommitMessage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Scroll a commit message that is taller than its popup, and show the popup in the middle of the screen when the commits panel takes the whole screen",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        150,
	Height:       40,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ScrollHeight = 2
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 60)
		for i := range lines {
			lines[i] = fmt.Sprintf("Line %d", i+1)
		}
		shell.EmptyCommit("Long message\n\n" + strings.Join(lines, "\n"))
		shell.EmptyCommit("Short lines\n\n" + strings.Repeat("y", 100))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The message is indented by 4 columns, and the popup leaves the same
		// margin on the right, so it is 100+4+4 columns wide, plus its frame
		t.Views().Commits().
			Focus().
			Press(keys.Universal.NextScreenMode).
			Press(keys.Universal.NextScreenMode).
			SelectedLine(Contains("Short lines")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			HasWidth(110).
			Content(Contains(strings.Repeat("y", 100))).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			Press(keys.Universal.NextScreenMode).
			NavigateToLine(Contains("Long message")).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			OriginY(0).
			Press(keys.Universal.NextItem).
			OriginY(1).
			ScrollWheelDown().
			OriginY(3).
			Press(keys.Universal.PrevItem).
			OriginY(2)
	},
})
