package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BlameLineThatReplacesASimilarLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of a line given on the command line that the working tree changes together with others; of the lines of the index that the change replaces, the most similar one is blamed",
	ExtraCmdArgs: []string{"-b=file.txt:4"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", "1\n2\n3\n4\n5\n6\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\n5\n6\n")
		shell.Commit("02")
		shell.UpdateFileAndAdd("file.txt", "1\n2\nthree\n4\nfive\n6\n")
		shell.Commit("03")
		// Line 4 is at the place of line 4 of the index, but it is most
		// similar to line 3
		shell.UpdateFile("file.txt", "1\n2\nfive?\nthree?\n4?\n6\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("03"),
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+three"),
			)
	},
})
