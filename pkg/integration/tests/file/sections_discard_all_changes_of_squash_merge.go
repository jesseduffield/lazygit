package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsDiscardAllChangesOfSquashMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, discarding the last changes of a squash merge that was left uncommitted ends the squash merge",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("original-branch").
			CreateFileAndAdd("file", "original\n").
			Commit("one").
			NewBranch("feature-branch").
			UpdateFileAndAdd("file", "feature\n").
			CreateFileAndAdd("feature-file", "content").
			Commit("feature").
			Checkout("original-branch").
			CreateFile("untracked-file", "content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("original-branch").IsSelected(),
				Contains("feature-branch"),
			).
			SelectNextItem().
			Press(keys.Branches.MergeIntoCurrentBranch)

		t.ExpectPopup().Menu().
			Title(Equals("Merge")).
			Select(Contains("Squash merge and leave uncommitted")).
			Confirm()

		t.Views().Status().Content(Equals("(merging) repo → original-branch"))

		t.Views().Files().
			Focus().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("? untracked-file"),
				Equals("─── Staged changes"),
				Equals("▼ /"),
				Equals("  A feature-file"),
				Equals("  M file"),
			).
			NavigateToLine(Equals("  M file")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the staged changes in 'file'")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("? untracked-file"),
				Equals("─── Staged changes"),
				Equals("A feature-file").IsSelected(),
			)

		// There are still changes left, so the squash merge is still in progress
		t.Views().Status().Content(Equals("(merging) repo → original-branch"))

		t.Views().Files().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Discard changes")).
					Content(Contains("discard the staged changes in 'feature-file'")).
					Confirm()
			}).
			Lines(
				Equals("─── Unstaged changes"),
				Equals("? untracked-file").IsSelected(),
				Equals("─── Staged changes"),
			)

		t.Views().Status().Content(Equals("repo → original-branch"))

		t.FileSystem().PathNotPresent(".git/SQUASH_MSG")
	},
})
