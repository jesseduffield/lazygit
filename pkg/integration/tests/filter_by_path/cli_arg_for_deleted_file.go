package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CliArgForDeletedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by the path of a file that was deleted together with its directory, using a CLI arg",
	ExtraCmdArgs: []string{"-f=dir/filterFile"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/filterFile", "filterFile content")
		shell.Commit("add filterFile")
		shell.CreateFileAndAdd("otherFile", "otherFile content")
		shell.Commit("add otherFile")
		shell.DeleteFileAndAdd("dir")
		shell.Commit("delete dir")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Information().
			Content(Contains("Filtering by 'dir/filterFile'"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("delete dir").IsSelected(),
				Contains("add filterFile"),
			)
	},
})
