package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineThatReplacesSeveralLines = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line that the working tree changes, and that is similar to none of the lines of the index that the change replaces; the commit that changed one of them most recently is selected",
	ExtraCmdArgs: []string{"-b=file.txt:3"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\n5\n6\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\nfive\n6\n")
		shell.Commit("03")
		shell.UpdateFile("file.txt", "1\n2\n3 to 5\n6\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("03").IsSelected(),
				Contains("02"),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+five"),
			)
	},
})
