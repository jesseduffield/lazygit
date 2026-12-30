package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInLineRange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of lines of the diff of a commit while filtering by a range of lines; the diff pane shows only the changes of the lines, and a jump selects the line in such a diff",
	ExtraCmdArgs: []string{"-f=file.txt", "--line-range=6,8"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    lineRangeSetup,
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
				Contains("+line 5 changed"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			Lines(
				Contains("change line 5"),
				Contains("add file").IsSelected(),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("+line 5"),
			)
	},
})
