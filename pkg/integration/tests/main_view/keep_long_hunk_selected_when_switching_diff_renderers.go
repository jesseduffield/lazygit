package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/samber/lo"
)

var KeepLongHunkSelectedWhenSwitchingDiffRenderers = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A selected hunk that is longer than the view stays selected as a whole when switching diff renderers",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = true
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin", Name: "plain"},
			{Type: "builtin", Name: "numbers", LineNumbers: true},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "start\n"+strings.Join(linesOfLongHunk("old"), "\n")+"\nend\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "start\n"+strings.Join(linesOfLongHunk("new"), "\n")+"\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		wholeHunk := lo.Map(append(linesOfLongHunk("old"), linesOfLongHunk("new")...),
			func(line string, _ int) *TextMatcher { return Contains(line) })

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(wholeHunk...).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: numbers (2 of 2)"))
			}).
			/* EXPECTED:
			SelectedLines(wholeHunk...)
			ACTUAL: */
			SelectedLines(Contains("old01"))
	},
})

func linesOfLongHunk(text string) []string {
	return lo.Times(50, func(i int) string { return fmt.Sprintf("%s%02d", text, i+1) })
}
