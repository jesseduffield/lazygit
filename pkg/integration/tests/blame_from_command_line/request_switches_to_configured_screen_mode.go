package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestSwitchesToConfiguredScreenMode = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line switches to the screen mode that lazygit starts in, also when it turns off filtering",
	ExtraCmdArgs: []string{"--filter=other.txt"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().Gui.ScreenMode = "half"
	},
	SetupRepo: commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// From the half screen mode that filtering switched to, through the full
		// one, to the normal one. Outside the normal screen mode, the commits
		// panel shows the branches that point at a commit in parentheses.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("03").Contains("(HEAD -> master)").IsSelected(),
			).
			Press(keys.Universal.NextScreenMode).
			Press(keys.Universal.NextScreenMode).
			Lines(
				Contains("03").DoesNotContain("(HEAD -> master)").IsSelected(),
			)

		t.SendBlameRequest("dir/file.txt", 6).
			IsAccepted()

		t.Views().Commits().
			Lines(
				Contains("03").Contains("(HEAD -> master)"),
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			)
	},
})
