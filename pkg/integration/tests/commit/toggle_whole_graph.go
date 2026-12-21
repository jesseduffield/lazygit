package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ToggleWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the whole git graph from the log menu, then only the commits of HEAD again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2026-01-01T12:00:00")
		shell.NewBranch("other")
		shell.EmptyCommitWithDate("first on other", "2026-01-03T12:00:00")
		shell.EmptyCommitWithDate("second on other", "2026-01-04T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2026-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master").IsSelected(),
				Contains("base"),
			).
			NavigateToLine(Contains("base")).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("[ ] Show other branches")).
			Tooltip(Contains("The default can be changed in the config file with the key 'git.log.showWholeGraph'.")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("second on other"),
				Contains("first on other"),
				Contains("on master"),
				Contains("base").IsSelected(),
			).
			NavigateToLine(Contains("first on other")).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Lines(
				Contains("o [✓] Show other branches").IsSelected(),
				Contains("b     Which other branches to show"),
				Contains("p     Hand-picked branches and tags (0)"),
				Contains("g     Show git graph"),
				Contains("s     Commit sort order"),
				Contains("Cancel"),
			)
		t.Views().Menu().Press(config.NewKeybinding("o"))

		// The selected commit is gone, so the head commit gets selected
		t.Views().Commits().
			Lines(
				Contains("on master").IsSelected(),
				Contains("base"),
			)
	},
})
