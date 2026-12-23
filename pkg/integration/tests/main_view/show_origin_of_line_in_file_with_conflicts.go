package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowOriginOfLineInFileWithConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show the origin of lines of a file with merge conflicts from the diff of its directory. Going back focuses the merge conflicts view.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// A renderer that states which line of the file each row of its diff shows, for
		// the diff of a file with conflicts too. It ignores its input and prints this one.
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: `printf '\033]1717;1\007'; ` +
				`printf '\033]1717;1;f;;;dir/file.txt\007dir/file.txt\n'; ` +
				`printf '\033]1717;1;c;1;;dir/file.txt\007  1\n'; ` +
				`printf '\033]1717;1;a;3;;dir/file.txt\007 +two master\n'; ` +
				`printf '\033]1717;1;a;5;;dir/file.txt\007+ two feature\n'; ` +
				`printf '\033]1717;1;d;7;2;dir/file.txt\007--2\n'; ` +
				`printf '\033]1717;1;c;7;;dir/file.txt\007  three\n'; ` +
				`cat >/dev/null`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/file.txt", "1\n2\n3\n")
		shell.Commit("add file")
		shell.UpdateFileAndAdd("dir/file.txt", "1\n2\nthree\n")
		shell.Commit("change three")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("dir/file.txt", "1\ntwo feature\nthree\n")
		shell.Commit("change two on feature")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("dir/file.txt", "1\ntwo master\nthree\n")
		shell.Commit("change two on master")
		// This leaves the file as
		//   1
		//   <<<<<<< HEAD
		//   two master
		//   =======
		//   two feature
		//   >>>>>>> feature
		//   three
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ dir").IsSelected(),
				Equals("  UU file.txt"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("two master"),
			).
			SelectNextItem().
			SelectedLines(
				Contains("two feature"),
			).
			Press(keys.Main.ShowOriginOfLine).
			Tap(func() {
				// The commits panel doesn't have the commits of the merged branch
				t.ExpectToast(MatchesRegexp(`The commit that last changed this line \([0-9a-f]+\) is not in the list of commits`))
			}).
			SelectNextItem().
			SelectedLines(
				Contains("--2"),
			).
			Press(keys.Main.ShowOriginOfLine).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Not available for deleted lines of a file with merge conflicts"))
			}).
			SelectNextItem().
			SelectedLines(
				Contains("three"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change three"))

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.JumpBack)

		t.Views().Files().
			SelectedLine(Contains("UU file.txt"))

		t.Views().MergeConflicts().
			IsFocused().
			PressEscape()

		t.Views().Files().
			IsFocused().
			NavigateToLine(Equals("▼ dir")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("two master"),
			).
			Press(keys.Main.ShowOriginOfLine)

		t.Views().Commits().
			SelectedLine(Contains("change two on master"))
	},
})
