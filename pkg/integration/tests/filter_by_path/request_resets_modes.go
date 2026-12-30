package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestResetsModes = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to filter by a path replaces a filter by an author, turns off diffing, and switches from the full screen mode to the half one",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.FilteringMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Filtering")).
			Select(Contains("Filter by 'CI <CI@example.com>'")).
			Confirm()

		t.Views().Commits().
			IsFocused().
			Press(keys.Universal.DiffingMenu)

		t.ExpectPopup().Menu().Title(Equals("Diffing")).Select(MatchesRegexp(`Diff \w+`)).Confirm()

		t.Views().Information().
			Content(Contains("Showing output for: git diff"))

		// From the half screen mode that filtering switched to, the commits
		// panel takes all of the 150 columns of the terminal in the full one
		t.Views().Commits().
			Press(keys.Universal.NextScreenMode).
			HasWidth(150)

		t.SendFilterRequest("filterFile").
			IsAccepted()

		t.Views().Information().
			Content(DoesNotContain("Showing output for").Contains("Filtering by 'filterFile'"))

		t.Views().Commits().
			IsFocused().
			HasWidth(75).
			Lines(
				Contains("both files").IsSelected(),
				Contains("only filterFile"),
			)
	},
})
