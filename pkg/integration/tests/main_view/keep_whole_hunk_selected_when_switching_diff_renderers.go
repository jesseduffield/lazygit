package main_view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/samber/lo"
)

var KeepWholeHunkSelectedWhenSwitchingDiffRenderers = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A selected hunk stays selected as a whole when switching to a renderer that shows its lines in a different order",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		// What a renderer says about the text after it: the kind of line it is from,
		// and the line's number in the new and in the old version
		record := func(kind string, newLine string, oldLine string) string {
			return fmt.Sprintf(`\033]1717;1;%s;%s;%s;file1\007`, kind, newLine, oldLine)
		}
		// A renderer that ignores its input and prints a hunk with the given changes
		rendererPrinting := func(changes ...string) config.DiffRendererCommandType {
			contextLines := func(text string, firstLine int) []string {
				return lo.Times(20, func(i int) string {
					return record("c", strconv.Itoa(firstLine+i), "") + text
				})
			}
			rows := slices.Concat(
				[]string{`\033]1717;1\007` + record("h", "1", "") + "@@"},
				contextLines("before", 1),
				changes,
				contextLines("after", 23),
			)
			return config.DiffRendererCommandType(
				`printf '` + strings.Join(rows, `\n`) + `\n'; cat >/dev/null`)
		}

		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffContextSize = 20
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Name: "unified", Command: `printf '\033]1717;1\007'; cat`},
			// The hunk ends with a row that has a deleted line only
			{Name: "columns", Command: rendererPrinting(
				record("d", "21", "21")+"one    "+record("a", "21", "")+"ONE",
				record("d", "21", "22")+"two    "+record("a", "22", "")+"TWO",
				record("d", "21", "23")+"three",
			)},
			// The rows start with the added line
			{Name: "words", Command: rendererPrinting(
				record("a", "21", "")+"ONE "+record("d", "21", "21")+"one",
				record("a", "22", "")+"TWO "+record("d", "22", "22")+"two",
				record("d", "23", "23")+"three",
			)},
		}
	},
	SetupRepo: func(shell *Shell) {
		before, after := strings.Repeat("before\n", 20), strings.Repeat("after\n", 20)
		shell.CreateFileAndAdd("file1", before+"one\ntwo\nthree\n"+after)
		shell.Commit("one")

		shell.UpdateFile("file1", before+"ONE\nTWO\n"+after)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Main.NextHunk).
			Press(keys.Main.ToggleSelectHunk).
			SelectedLines(
				Equals("-one"),
				Equals("-two"),
				Equals("-three"),
				Equals("+ONE"),
				Equals("+TWO"),
			).
			SelectedLineIdx(25).
			OriginY(18).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: columns (2 of 3)"))
			}).
			/* EXPECTED:
			SelectedLines(
				Equals("one    ONE"),
				Equals("two    TWO"),
				Equals("three"),
			).
			ACTUAL: */
			SelectedLines(
				Equals("one    ONE"),
				Equals("two    TWO"),
			).
			SelectedLineIdx(21).
			OriginY(14).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: words (3 of 3)"))
			}).
			/* EXPECTED:
			SelectedLines(
				Equals("ONE one"),
				Equals("TWO two"),
				Equals("three"),
			).
			ACTUAL: */
			SelectedLines(
				Equals("ONE one"),
				Equals("TWO two"),
			).
			SelectedLineIdx(21).
			OriginY(14).
			Press(keys.Universal.CycleDiffRenderers).
			Tap(func() {
				t.ExpectToast(Equals("Diff renderer: unified (1 of 3)"))
			}).
			/* EXPECTED:
			SelectedLines(
				Equals("-one"),
				Equals("-two"),
				Equals("-three"),
				Equals("+ONE"),
				Equals("+TWO"),
			).
			SelectedLineIdx(25).
			OriginY(18)
			ACTUAL: */
			SelectedLines(
				Equals("-two"),
				Equals("-three"),
				Equals("+ONE"),
			).
			SelectedLineIdx(28).
			OriginY(21)
	},
})
