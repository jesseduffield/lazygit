package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuildPatchFromASideBySideDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Taking a row of a side-by-side diff into a custom patch moves on to the next change, however many lines and rows the change has",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			// Each row shows both sides of a change, and the change in the third line of the
			// file is too long for a single row. The renderer ignores its input and prints
			// this.
			{Command: `printf '\033]1717;1\007'; ` +
				`printf '\033]1717;1;f;;;file1\007file1\n'; ` +
				`printf '\033]1717;1;h;1;;file1\007@@\n'; ` +
				`printf '\033]1717;1;d;1;1;file1\007one    \033]1717;1;a;1;;file1\007ONE\n'; ` +
				`printf '\033]1717;1;c;2;;file1\007two    two\n'; ` +
				`printf '\033]1717;1;d;3;3;file1\007three  \033]1717;1;a;3;;file1\007THREE\n'; ` +
				`printf '\033]1717;1;d;3;3;file1\007words  \033]1717;1;a;3;;file1\007WORDS\n'; ` +
				`printf '\033]1717;1;c;4;;file1\007four   four\n'; ` +
				`printf '\033]1717;1;d;5;5;file1\007five   \033]1717;1;a;5;;file1\007FIVE\n'; ` +
				`printf '\033]1717;1;c;6;;file1\007six    six\n'; ` +
				`printf '\033]1717;1;d;7;7;file1\007seven  \033]1717;1;a;7;;file1\007SEVEN\n'; ` +
				`cat >/dev/null`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree words\nfour\nfive\nsix\nseven\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "ONE\ntwo\nTHREE WORDS\nfour\nFIVE\nsix\nSEVEN\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Equals("one    ONE"),
			).
			PressPrimaryAction().
			MarkedLines(
				Equals("one    ONE"),
			).
			SelectedLines(
				/* EXPECTED:
				Equals("three  THREE"),
				ACTUAL: */
				Equals("words  WORDS"),
			).
			// Any of the rows of a change can be used to take it into the patch
			NavigateToLine(Equals("words  WORDS")).
			PressPrimaryAction().
			MarkedLines(
				Equals("one    ONE"),
				Equals("three  THREE"),
				Equals("words  WORDS"),
			).
			SelectedLines(
				/* EXPECTED:
				Equals("five   FIVE"),
				ACTUAL: */
				Equals("seven  SEVEN"),
			)
	},
})
