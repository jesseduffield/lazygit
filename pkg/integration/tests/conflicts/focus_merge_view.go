package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FocusMergeView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The key for focusing the main view focuses the merge view of a file with conflicts",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shared.CreateMergeConflictFile(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("UU file").IsSelected(),
			)

		t.Views().MergeConflicts().
			Content(Contains("First Change")).
			/* EXPECTED:
			TitlePrefix(Equals("[0]"))
			ACTUAL: */
			TitlePrefix(Equals(""))

		t.Views().Files().
			Press(keys.Universal.FocusMainView)

		/* EXPECTED:
		t.Views().MergeConflicts().
			IsFocused().
			SelectedLines(
				Contains("<<<<<<< HEAD"),
				Contains("First Change"),
				Contains("======="),
			).
			PressEscape()
		ACTUAL: */
		t.Views().Main().
			IsFocused().
			PressEscape()

		t.Views().Files().
			IsFocused()
	},
})
