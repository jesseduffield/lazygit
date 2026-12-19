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
		shell.EmptyCommit("base")
		shell.NewBranch("other")
		shell.EmptyCommit("on other")
		shell.Checkout("master")
		shell.EmptyCommit("on master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master").IsSelected(),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Toggle show whole git graph")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("on master").IsSelected(),
				Contains("on other"),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Toggle show whole git graph")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("on master").IsSelected(),
				Contains("base"),
			)
	},
})
