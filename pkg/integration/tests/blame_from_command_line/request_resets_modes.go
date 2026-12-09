package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestResetsModes = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line turns off filtering and diffing, and switches to the normal screen mode",
	ExtraCmdArgs: []string{"--filter=other.txt"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("03").IsSelected(),
			).
			Press(keys.Universal.DiffingMenu)

		t.ExpectPopup().Menu().Title(Equals("Diffing")).Select(MatchesRegexp(`Diff \w+`)).Confirm()

		t.Views().Information().
			Content(Contains("Showing output for: git diff"))

		// From the half screen mode that filtering switched to. Outside the
		// normal screen mode, the commits panel shows the branches that point
		// at a commit in parentheses.
		t.Views().Commits().
			Press(keys.Universal.NextScreenMode).
			Lines(
				Contains("03").Contains("(HEAD -> master)").IsSelected(),
			)

		t.SendBlameRequest("dir/file.txt", 6).
			IsAccepted()

		t.Views().Information().
			Content(DoesNotContain("Showing output for").DoesNotContain("Filtering by"))

		t.Views().Commits().
			Lines(
				Contains("03").DoesNotContain("(HEAD -> master)"),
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
