package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffRendererLineNumbers = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Switch on the line numbers of the builtin diff renderer, and click one to edit the file at that line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin"},
			{Type: "builtin", LineNumbers: true, Name: "line numbers"},
		}
		cfg.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\nthree\nFOUR\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused()

		t.Views().Main().ContainsLines(
			Equals("file1@1"),
			Equals(""),
			Equals(" one"),
			Equals("-two"),
			Equals(" three"),
			Equals("-four"),
			Equals("+FOUR"),
		)

		t.Views().Files().
			Press(keys.Universal.CycleDiffRenderers)
		t.ExpectToast(Equals("Diff renderer: line numbers (2 of 2)"))

		t.Views().Main().
			ContainsLines(
				Equals("file1@1"),
				Equals(""),
				Equals("   1    1  one"),
				Equals("   2      -two"),
				Equals("   3    2  three"),
				Equals("   4      -four"),
				Equals("        3 +FOUR"),
			).
			// The new line number of "three"
			Click(8, 6).
			Tap(func() {
				t.FileSystem().FileContent("edit-command", Contains("/repo/file1:2\n"))
			})
	},
})
