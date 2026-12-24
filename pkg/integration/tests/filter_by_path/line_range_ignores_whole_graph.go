package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var LineRangeIgnoresWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by a range of lines while the whole git graph is configured to show; only the commits of HEAD are shown, and the whole graph can't be turned on",
	ExtraCmdArgs: []string{"-f=file.txt", "--line-range=5,6"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file.txt", numberedLines(nil))
		shell.Commit("add file")
		shell.NewBranch("other")
		shell.UpdateFileAndAdd("file.txt", numberedLines(map[int]string{5: "line 5 changed on other"}))
		shell.Commit("change line 5 on other")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file.txt", numberedLines(map[int]string{6: "line 6 changed"}))
		shell.Commit("change line 6")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("change line 6").IsSelected(),
				Contains("add file"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Show other branches")).
			Tooltip(Contains("Disabled: Can't show the whole git graph while filtering by a range of lines")).
			Select(Contains("Which other branches to show")).
			Tooltip(Contains("Disabled: Can't show the whole git graph while filtering by a range of lines")).
			Cancel()
	},
})
