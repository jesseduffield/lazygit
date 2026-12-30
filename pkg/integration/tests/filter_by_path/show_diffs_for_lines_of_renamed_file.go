package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowDiffsForLinesOfRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by a range of lines of a file that was renamed, using CLI args; the diff pane shows the changes of the lines in the commit that renamed the file and in the commits before it too",
	ExtraCmdArgs: []string{"-f=newFile.txt", "--line-range=5,6"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("oldFile.txt", numberedLines(nil))
		shell.Commit("add old file")
		shell.UpdateFileAndAdd("oldFile.txt", numberedLines(map[int]string{5: "line 5 changed"}))
		shell.Commit("change line 5")
		shell.RenameFileInGit("oldFile.txt", "newFile.txt")
		shell.UpdateFileAndAdd("newFile.txt", numberedLines(map[int]string{5: "line 5 changed", 6: "line 6 changed"}))
		shell.Commit("rename file and change line 6")
		shell.UpdateFileAndAdd("newFile.txt", numberedLines(map[int]string{5: "line 5 changed", 6: "line 6 changed again"}))
		shell.Commit("change line 6 again")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 6 again").IsSelected(),
				Contains("rename file and change line 6"),
				Contains("change line 5"),
				Contains("add old file"),
			)

		t.Views().Main().
			ContainsLines(
				Equals("--- a/newFile.txt"),
				Equals("+++ b/newFile.txt"),
				Contains("@@ -5,2 +5,2 @@"),
				Equals(" line 5 changed"),
				Equals("-line 6 changed"),
				Equals("+line 6 changed again"),
			)

		t.Views().Commits().
			NavigateToLine(Contains("rename file and change line 6"))

		t.Views().Main().
			ContainsLines(
				Equals("--- a/oldFile.txt"),
				Equals("+++ b/newFile.txt"),
				Contains("@@ -5,2 +5,2 @@"),
				Equals(" line 5 changed"),
				Equals("-line 6"),
				Equals("+line 6 changed"),
			)

		t.Views().Commits().
			NavigateToLine(Contains("change line 5"))

		t.Views().Main().
			ContainsLines(
				Equals("--- a/oldFile.txt"),
				Equals("+++ b/oldFile.txt"),
				Contains("@@ -5,2 +5,2 @@"),
				Equals("-line 5"),
				Equals("+line 5 changed"),
				Equals(" line 6"),
			)
	},
})
