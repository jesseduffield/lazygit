package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/samber/lo"
)

var KeepOffScreenSelectionWhenSwitchingDiffRenderers = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A selected line that is far below the visible part of the diff stays selected when switching diff renderers",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Gui.ScrollHeight = 200
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin", Name: "plain"},
			{Type: "builtin", Name: "numbers", LineNumbers: true},
		}
	},
	SetupRepo: func(shell *Shell) {
		lines := lo.Times(100, func(i int) string { return fmt.Sprintf("line%03d", i+1) })
		shell.CreateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("line090")).
			Press(keys.Universal.ScrollUpMain).
			OriginY(0).
			SelectedLines(Contains("line090")).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: numbers (2 of 2)"))
			}).
			OriginY(0).
			/* EXPECTED:
			SelectedLines(Contains("line090"))
			ACTUAL: */
			SelectedLines(Contains("line019"))
	},
})
