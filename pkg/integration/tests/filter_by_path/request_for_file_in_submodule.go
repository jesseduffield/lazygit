package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to filter by the path of a file in a submodule enters the submodule; escape goes back to the parent repo after leaving filter mode",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.CloneIntoSubmodule("my_submodule", "my_submodule")
		shell.Commit("add submodule")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SendFilterRequest("my_submodule/filterFile").
			IsAccepted()

		t.Views().Status().
			Content(Contains("my_submodule"))

		t.Views().Information().
			Content(Contains("Filtering by 'filterFile'"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("both files").IsSelected(),
				Contains("only filterFile"),
			).
			PressEscape()

		t.Views().Information().
			Content(DoesNotContain("Filtering by"))

		t.Views().Commits().
			IsFocused().
			PressEscape()

		t.Views().Status().
			Content(Contains("repo → master"))

		t.Views().Commits().
			Lines(
				Contains("add submodule"),
				Contains("none of the two"),
				Contains("both files"),
				Contains("only otherFile"),
				Contains("only filterFile"),
			)
	},
})
