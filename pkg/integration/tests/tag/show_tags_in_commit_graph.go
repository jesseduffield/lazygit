package tag

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowTagsInCommitGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pick lightweight and annotated tags for the commits panel to show, also without the whole git graph",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("backup")
		shell.EmptyCommitWithDate("lightweight", "2024-01-03T12:00:00")
		shell.CreateLightweightTag("lightweight-tag", "HEAD")
		shell.EmptyCommitWithDate("annotated", "2024-01-04T12:00:00")
		shell.CreateAnnotatedTag("annotated-tag", "message", "HEAD")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "backup"})
		shell.EmptyCommitWithDate("on master", "2024-01-02T12:00:00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Lines(
				Contains("on master"),
				Contains("base"),
			)

		t.Views().Tags().
			Focus().
			Lines(
				Contains("annotated-tag").IsSelected(),
				Contains("lightweight-tag"),
			).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("◉").Contains("annotated-tag").IsSelected(),
				Contains("◉").Contains("lightweight-tag").IsSelected(),
			)

		t.Views().Commits().
			Lines(
				Contains("annotated"),
				Contains("lightweight"),
				Contains("on master"),
				Contains("base"),
			)
	},
})
