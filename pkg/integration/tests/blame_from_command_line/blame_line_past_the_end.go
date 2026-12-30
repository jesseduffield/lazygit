package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLinePastTheEnd = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line that the file doesn't have; git's error shows in a popup",
	ExtraCmdArgs: []string{"--blame=dir/file.txt:99"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("has only 9 lines")).
			Confirm()

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			Content(Contains("03"))
	},
})
