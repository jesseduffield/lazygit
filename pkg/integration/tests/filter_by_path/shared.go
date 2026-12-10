package filter_by_path

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

func commonSetup(shell *Shell) {
	shell.CreateFileAndAdd("filterFile", "original filterFile content")
	shell.Commit("only filterFile")
	shell.CreateFileAndAdd("otherFile", "original otherFile content")
	shell.Commit("only otherFile")

	shell.UpdateFileAndAdd("otherFile", "new otherFile content")
	shell.UpdateFileAndAdd("filterFile", "new filterFile content")
	shell.Commit("both files")

	shell.EmptyCommit("none of the two")
}

func filterByFilterFile(t *TestDriver, keys config.KeybindingConfig) {
	t.Views().Commits().
		Focus().
		Lines(
			Contains(`none of the two`).IsSelected(),
			Contains(`both files`),
			Contains(`only otherFile`),
			Contains(`only filterFile`),
		).
		Press(keys.Universal.FilteringMenu)

	t.ExpectPopup().Menu().
		Title(Equals("Filtering")).
		Select(Contains("Enter path to filter by")).
		Confirm()
	t.ExpectPopup().Prompt().
		Title(Equals("Enter path:")).
		Type("filterF").
		SuggestionLines(Equals("filterFile")).
		ConfirmFirstSuggestion()
}

func postFilterTest(t *TestDriver) {
	t.Views().Information().Content(Contains("Filtering by 'filterFile'"))

	t.Views().Commits().
		IsFocused().
		Lines(
			Contains(`both files`).IsSelected(),
			Contains(`only filterFile`),
		)

	// we only show the filtered file's changes in the main view
	t.Views().Main().
		ContainsLines(
			Equals("    both files"),
			Equals("---"),
			Equals(" filterFile | 2 +-"),
			Equals(" 1 file changed, 1 insertion(+), 1 deletion(-)"),
		)

	t.Views().Commits().
		PressEnter()

	// when you click into the commit itself, you see all files from that commit
	t.Views().CommitFiles().
		IsFocused().
		Lines(
			Equals("▼ /"),
			Contains(`filterFile`),
			Contains(`otherFile`),
		)
}

// lineRangeSetup commits a file of ten lines, and then changes three of them,
// each in a commit of its own. The working tree has two more lines at the
// start of the file, so its lines 6-8 are lines 4-6 of HEAD.
func lineRangeSetup(shell *Shell) {
	shell.CreateFileAndAdd("file.txt", numberedLines(nil))
	shell.Commit("add file")
	shell.UpdateFileAndAdd("file.txt", numberedLines(map[int]string{2: "line 2 changed"}))
	shell.Commit("change line 2")
	shell.UpdateFileAndAdd("file.txt", numberedLines(map[int]string{2: "line 2 changed", 8: "line 8 changed"}))
	shell.Commit("change line 8")
	shell.UpdateFileAndAdd("file.txt", numberedLines(map[int]string{2: "line 2 changed", 5: "line 5 changed", 8: "line 8 changed"}))
	shell.Commit("change line 5")
	shell.CreateFileAndAdd("otherFile.txt", "other")
	shell.Commit("add other file")

	shell.UpdateFile("file.txt", "new line 1\nnew line 2\n"+
		numberedLines(map[int]string{2: "line 2 changed", 5: "line 5 changed", 8: "line 8 changed"}))
}

// numberedLines returns ten lines "line 1" to "line 10", with the lines in
// changes replaced
func numberedLines(changes map[int]string) string {
	lines := make([]string, 10)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
		if change, ok := changes[i+1]; ok {
			lines[i] = change
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
