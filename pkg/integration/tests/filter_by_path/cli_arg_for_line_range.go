package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CliArgForLineRange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by a range of lines of a file in the working tree, using CLI args; the range is mapped to HEAD",
	ExtraCmdArgs: []string{"-f=file.txt", "--line-range=6,8"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    lineRangeSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Information().
			Content(Contains("Filtering by lines 4-6 of 'file.txt'"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 5").IsSelected(),
				Contains("add file"),
			)

		t.Views().Main().
			ContainsLines(
				Equals(" file.txt | 2 +-"),
			)
	},
})
