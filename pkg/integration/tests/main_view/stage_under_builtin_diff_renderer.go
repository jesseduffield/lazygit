package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageUnderBuiltinDiffRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage lines of a diff that is rendered by the builtin diff renderer",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "builtin"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\ntwo\nTHREE\nfour\nfive\nsix\nseven\neight\nNINE\nten\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			// The diff that you act on is the same one that you saw before focusing the
			// view, because the renderer says which line each row shows
			ContainsLines(
				MatchesRegexp(`^file1 ─+$`),
				Equals(""),
				Equals("file1@1"),
				Equals(""),
				Equals(" one"),
				Equals(" two"),
				Equals("-three").IsSelected(),
				Equals("+THREE"),
				Equals(" four"),
				Equals(" five"),
				Equals(" six"),
				Equals(" seven"),
				Equals(" eight"),
				Equals("-nine"),
				Equals("+NINE"),
				Equals(" ten"),
			).
			Press(keys.Main.ToggleSelectHunk).
			SelectedLines(
				Equals("-three"),
				Equals("+THREE"),
			).
			PressPrimaryAction()

		t.Views().Secondary().ContainsLines(
			Equals(" two"),
			Equals("-three"),
			Equals("+THREE"),
			Equals(" four"),
		)
		t.Views().Main().
			Content(DoesNotContain("three")).
			SelectedLines(
				Equals("-nine"),
				Equals("+NINE"),
			)
	},
})
