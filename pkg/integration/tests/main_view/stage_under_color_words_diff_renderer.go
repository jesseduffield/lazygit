package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageUnderColorWordsDiffRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage rows of a color words diff, which stand for a deleted and an added line at the same time",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin", DiffType: "colorWords", Name: "color words"},
			{Type: "rawGit"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "start\nthe old text\nindented\nend\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "start\nthe new text\n  indented\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			ContainsLines(
				Equals("file1@1"),
				Equals(""),
				Equals("start"),
				Equals("the oldnew text").IsSelected(),
				Equals("  indented"),
				Equals("end"),
			).
			// Only the indentation of this line changed. The row shows nothing of the old
			// line, but staging it has to remove that one, too.
			NavigateToLine(Equals("  indented")).
			PressPrimaryAction()

		t.Views().Main().
			ContainsLines(
				Equals("start"),
				Equals("the oldnew text"),
				Equals("  indented"),
				Equals("end"),
			).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: (raw git diff) (2 of 2)"))
			}).
			ContainsLines(
				Equals(" start"),
				Equals("-the old text"),
				Equals("+the new text"),
				Equals("   indented"),
				Equals(" end"),
			)
		t.Views().Secondary().
			ContainsLines(
				Equals(" start"),
				Equals(" the old text"),
				Equals("-indented"),
				Equals("+  indented"),
				Equals(" end"),
			)

		t.Views().Main().
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: color words (1 of 2)"))
			}).
			NavigateToLine(Equals("the oldnew text")).
			PressPrimaryAction()

		t.Views().Files().
			Lines(
				Equals("M  file1"),
			)
	},
})
