package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepAllRowsOfAChangeSelected = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A selected change is selected to its end when switching to a renderer that wraps long lines itself",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = true
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			// Git's own diff, with a row for each line
			{Name: "unified", Command: `printf '\033]1717;1\007'; cat`},
			// A side-by-side rendering in columns that are too narrow for the lines. The
			// view can't wrap each column on its own, so the renderer does it, and says
			// for every row which lines it shows a part of.
			{Name: "columns", Command: `printf '\033]1717;1\007'; ` +
				`printf '\033]1717;1;f;;;file1\007file1\n'; ` +
				`printf '\033]1717;1;h;1;;file1\007@@\n'; ` +
				`printf '\033]1717;1;c;1;;file1\007one    one\n'; ` +
				`printf '\033]1717;1;d;2;2;file1\007two    \033]1717;1;a;2;;file1\007TWO\n'; ` +
				`printf '\033]1717;1;d;2;2;file1\007words  \033]1717;1;a;2;;file1\007WORDS\n'; ` +
				`printf '\033]1717;1;c;3;;file1\007three  three\n'; ` +
				`cat >/dev/null`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo words\nthree\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\nTWO WORDS\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two words"),
				Contains("+TWO WORDS"),
			).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: columns (2 of 2)"))
			}).
			SelectedLines(
				Contains("two    TWO"),
				Contains("words  WORDS"),
			).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: unified (1 of 2)"))
			}).
			SelectedLines(
				Contains("-two words"),
				Contains("+TWO WORDS"),
			)
	},
})
