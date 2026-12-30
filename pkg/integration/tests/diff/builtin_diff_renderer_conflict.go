package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffRendererConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The builtin diff renderer shows both sides of a conflict as diffs against their common ancestor",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "builtin"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.
			SetConfig("merge.conflictStyle", "diff3").
			CreateFileAndAdd("dir/file", "one\ntwo\nthree\n").
			CreateFileAndAdd("dir/other", "other\n").
			Commit("base").
			NewBranch("theirs").
			UpdateFileAndAdd("dir/file", "one\ntwo, theirs\nthree\n").
			Commit("change by theirs").
			Checkout("master").
			UpdateFileAndAdd("dir/file", "one\ntwo, ours\nthree\n").
			Commit("change by ours").
			RunCommandExpectError([]string{"git", "merge", "theirs"}).
			// So that there is a directory to select
			UpdateFile("dir/other", "changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("dir"))

		t.Views().Main().ContainsLines(
			MatchesRegexp(`^dir/file ─+$`),
			Equals(""),
			Equals("dir/file@1"),
			Equals(""),
			Equals("  one"),
			Equals(" Current changes: HEAD"),
			Equals("  two"),
			Equals("  two, ours"),
			Equals(" Incoming changes: theirs"),
			Equals("  two"),
			Equals("  two, theirs"),
			MatchesRegexp(`^─+$`),
			Equals("  three"),
			Equals(""),
			MatchesRegexp(`^dir/other ─+$`),
		)
	},
})
