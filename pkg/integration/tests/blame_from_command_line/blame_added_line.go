package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameAddedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line that only the working tree has; an error says that it isn't committed",
	ExtraCmdArgs: []string{"--blame=dir/file.txt:4"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("This line hasn't been committed yet")).
			Confirm()

		t.Views().Commits().
			SelectedLine(Contains("03"))

		t.Views().Main().
			IsFocused().
			Content(Contains("03"))
	},
})
