package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RenameHandPickedBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hand-picked branch stays hand-picked when it is renamed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("prototype")
		shell.EmptyCommitWithDate("on prototype", "2024-01-03T12:00:00")
		shell.Checkout("master")
		shell.EmptyCommitWithDate("on master", "2024-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("prototype")).
			Press(keys.Branches.ToggleShowInGraph).
			Press(keys.Branches.RenameBranch)

		t.ExpectPopup().Prompt().
			Title(Contains("Enter new branch name")).
			Clear().
			Type("renamed").
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("master"),
				Contains("◉").Contains("renamed").IsSelected(),
			)

		t.Views().Commits().
			Lines(
				Contains("on prototype"),
				Contains("on master"),
				Contains("base"),
			)
	},
})
