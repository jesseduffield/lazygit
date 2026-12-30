package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CliArgInSubdir = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by file path, using a CLI arg that is relative to the subdirectory that lazygit is started in",
	ExtraCmdArgs: []string{"-f=filterFile"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/filterFile", "original filterFile content")
		shell.Commit("only filterFile")
		shell.CreateFileAndAdd("dir/otherFile", "original otherFile content")
		shell.Commit("only otherFile")
		shell.Chdir("dir")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Information().Content(
			Contains("Filtering by 'dir/filterFile'"),
		)

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains(`only filterFile`).IsSelected(),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ dir"),
				Equals("  A filterFile").IsSelected(),
			)
	},
})
