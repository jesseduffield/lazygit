package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FocusDiffOfFileWithoutConflictMarkers = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pressing enter on a file whose conflicts were resolved in an editor, but that isn't staged yet, focuses its diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = false
	},
	SetupRepo: func(shell *Shell) {
		shared.CreateMergeConflictFile(shell)
		shell.UpdateFile("file", "\nThis\nIs\nThe\nResolved Change\nFile\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Main().
			Content(Contains("Resolved Change"))

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("UU file").IsSelected(),
			).
			PressEnter()

		/* EXPECTED:
		t.Views().Main().
			IsFocused().
			PressEscape()
		*/

		t.Views().Files().
			IsFocused()
	},
})
