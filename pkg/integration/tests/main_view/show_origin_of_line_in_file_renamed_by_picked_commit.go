package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInFileRenamedByPickedCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of lines of a file with conflicts of a cherry-pick from the diff of its directory, where the commit being picked renamed the file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// A renderer that states which line of the file each row of its diff shows, for
		// the diff of a file with conflicts too. It ignores its input and prints this one.
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: `printf '\033]1717;1\007'; ` +
				`printf '\033]1717;1;f;;;dir/new.txt\007dir/new.txt\n'; ` +
				`printf '\033]1717;1;c;2;;dir/new.txt\007  2\n'; ` +
				`printf '\033]1717;1;a;4;;dir/new.txt\007 +three master\n'; ` +
				`printf '\033]1717;1;a;6;;dir/new.txt\007+ three other\n'; ` +
				`cat >/dev/null`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/old.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
		shell.Commit("add file")
		shell.NewBranch("other")
		shell.RunCommand([]string{"git", "mv", "dir/old.txt", "dir/new.txt"})
		shell.UpdateFileAndAdd("dir/new.txt", "1\n2\nthree other\n4\n5\n6\n7\n8\n")
		shell.Commit("rename the file and change three")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("dir/old.txt", "1\n2\nthree master\n4\n5\n6\n7\n8\n")
		shell.Commit("change three on master")
		// This leaves the file as
		//   1
		//   2
		//   <<<<<<< HEAD:dir/old.txt
		//   three master
		//   =======
		//   three other
		//   >>>>>>> (rename the file and change three):dir/new.txt
		//   4
		//   ...
		shell.RunCommandExpectError([]string{"git", "cherry-pick", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Equals("▼ dir")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("three master")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change three on master"))

		t.Views().Main().
			IsFocused()

		t.Views().Files().
			Focus().
			NavigateToLine(Equals("▼ dir")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("  2")).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("add file"))
	},
})
