package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForLineRange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A running lazygit filters the commits by a range of lines on request, as the --line-range option does at startup; a request without lines filters by the whole file again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    lineRangeSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused()

		t.SendFilterRequestForLines("file.txt", 6, 8).
			IsAccepted()

		t.Views().Information().
			Content(Contains("Filtering by lines 4-6 of 'file.txt'"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 5").IsSelected(),
				Contains("add file"),
			)

		t.SendFilterRequest("file.txt").
			IsAccepted()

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
