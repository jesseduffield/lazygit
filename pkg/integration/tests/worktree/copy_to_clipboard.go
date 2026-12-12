package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyToClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the name of a worktree, then the names of a range of worktrees, to the clipboard",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.EmptyCommit("initial commit")
		shell.AddWorktree("mybranch", "../linked-worktree", "newbranch")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			Lines(
				Contains("repo").Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
			).
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.CopyToClipboard)

		t.ExpectToast(Equals("'linked-worktree' copied to clipboard"))

		t.FileSystem().FileContent("clipboard", Equals("linked-worktree"))

		t.Views().Worktrees().
			Press(keys.Universal.RangeSelectUp).
			Press(keys.Universal.CopyToClipboard)

		t.ExpectToast(Equals("2 items copied to clipboard"))

		t.FileSystem().FileContent("clipboard", Equals("repo\nlinked-worktree\n"))
	},
})
