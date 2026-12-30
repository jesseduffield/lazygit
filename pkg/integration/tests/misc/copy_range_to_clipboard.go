package misc

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyRangeToClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the names of a range of branches to the clipboard",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
		config.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.NewBranch("branch-a")
		shell.NewBranch("branch-b")
		shell.NewBranch("branch-c")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("branch-a"),
				Contains("branch-b"),
				Contains("branch-c"),
			).
			SelectNextItem().
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.CopyToClipboard)

		t.ExpectToast(Equals("3 items copied to clipboard"))

		t.FileSystem().FileContent("clipboard", Equals("branch-a\nbranch-b\nbranch-c\n"))
	},
})
