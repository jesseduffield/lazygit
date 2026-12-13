package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CliArgForUncommittedLines = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by a range of lines that only the working tree has, using CLI args; an error says so, and the commits are filtered by the whole file",
	ExtraCmdArgs: []string{"-f=file.txt", "--line-range=1,2"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    lineRangeSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Lines 1-2 of file.txt haven't been committed yet. Showing the history of the whole file instead.")).
			Confirm()

		t.Views().Information().
			Content(Contains("Filtering by 'file.txt'"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 5").IsSelected(),
				Contains("change line 8"),
				Contains("change line 2"),
				Contains("add file"),
			)
	},
})
