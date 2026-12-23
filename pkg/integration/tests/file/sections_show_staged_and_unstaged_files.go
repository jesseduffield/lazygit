package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsShowStagedAndUnstagedFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, a file with both appears in both sections, and the main view shows the changes of the selected row's section",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("dir/both", "one\n")
		shell.CreateFileAndAdd("dir/unstaged", "one\n")
		shell.CreateFileAndAdd("staged", "one\n")
		shell.CreateFileAndAdd("deleted", "one\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("dir/both", "one\nstaged\n")
		shell.UpdateFile("dir/both", "one\nstaged\nunstaged\n")
		shell.UpdateFile("dir/unstaged", "one\nunstaged\n")
		shell.UpdateFileAndAdd("staged", "one\nstaged\n")
		shell.DeleteFile("deleted")
		shell.CreateFileAndAdd("added", "added\n")
		shell.CreateFile("untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  D deleted"),
				Equals("  ▼ dir"),
				Equals("    M both"),
				Equals("    M unstaged"),
				Equals("  ? untracked"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  A added"),
				Equals("  ▼ dir"),
				Equals("    M both"),
				Equals("  M staged"),
			).
			NavigateToLine(Contains("deleted")).
			SelectNextItem().
			SelectNextItem().
			SelectedLine(Contains("both"))

		// The main view isn't split for a file that has both
		t.Views().Secondary().IsInvisible()
		t.Views().Main().
			Title(Equals("Unstaged changes")).
			Content(Contains("+unstaged")).
			Content(DoesNotContain("+staged"))

		t.Views().Files().
			NavigateToLine(Contains("added")).
			SelectNextItem().
			SelectNextItem().
			SelectedLine(Contains("both"))

		t.Views().Main().IsInvisible()
		t.Views().Secondary().
			Title(Equals("Staged changes")).
			Content(Contains("+staged")).
			Content(DoesNotContain("+unstaged"))

		// The same goes for a directory
		t.Views().Files().
			SelectPreviousItem().
			SelectedLine(Contains("dir"))

		t.Views().Main().IsInvisible()
		t.Views().Secondary().
			Title(Equals("Staged changes")).
			Content(Contains("+staged")).
			Content(DoesNotContain("+unstaged"))

		t.Views().Files().
			NavigateToLine(Contains("deleted")).
			SelectNextItem().
			SelectedLine(Contains("dir"))

		t.Views().Secondary().IsInvisible()
		t.Views().Main().
			Title(Equals("Unstaged changes")).
			Content(Contains("+unstaged")).
			Content(DoesNotContain("+staged"))
	},
})
