package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuildPatchFromDiffOfLineRange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Take lines of the diff of a commit into a custom patch while filtering by a range of lines, where the diff pane shows only the changes of the lines",
	ExtraCmdArgs: []string{"-f=file.txt", "--line-range=6,8"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: lineRangeSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 5").IsSelected(),
				Contains("add file"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-line 5"),
			).
			PressPrimaryAction().
			SelectedLines(
				Contains("+line 5 changed"),
			)

		t.Views().Information().Content(Contains("Building patch"))
		t.Views().Secondary().ContainsLines(
			Contains(" line 4"),
			Contains("-line 5"),
			Contains(" line 6"),
		)
		t.Views().Main().MarkedLines(
			Contains("-line 5"),
		)
	},
})
