package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestRejectedWhilePopupIsOpen = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A running lazygit rejects a request to show the origin of a line while the user types a commit message",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo:    commonSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			NavigateToLine(Contains("file.txt")).
			PressPrimaryAction().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("my commit")

		t.SendBlameRequest("dir/file.txt", 6).
			IsRejected(Equals("Can't do this while a popup is open in lazygit"))

		t.ExpectPopup().CommitMessagePanel().
			Content(Equals("my commit"))
	},
})
