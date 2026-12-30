package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SectionsShowConflictedFilesInUnstagedSection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With separate sections for staged and unstaged files, a conflicted file is in the unstaged section only, with both letters of its status",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	},
	SetupRepo: func(shell *Shell) {
		shell.RunShellCommand(`echo test > both-deleted.txt`)
		shell.RunShellCommand(`git checkout -b conflict && git add both-deleted.txt`)
		shell.RunShellCommand(`echo haha > deleted-us.txt && git add deleted-us.txt`)
		shell.RunShellCommand(`git commit -m one`)

		shell.RunShellCommand(`git branch conflict_second`)
		shell.RunShellCommand(`git mv both-deleted.txt added-them-changed-us.txt`)
		shell.RunShellCommand(`echo modded > deleted-us.txt && git add deleted-us.txt`)
		shell.RunShellCommand(`git commit -m two`)

		shell.RunShellCommand(`git checkout conflict_second`)
		shell.RunShellCommand(`git mv both-deleted.txt changed-them-added-us.txt`)
		shell.RunShellCommand(`git rm deleted-us.txt`)
		shell.RunShellCommand(`git commit -m three`)
		shell.RunCommandExpectError([]string{"git", "merge", "conflict"})

		shell.CreateFile("untracked.txt", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  UA added-them-changed-us.txt"),
				Equals("  DD both-deleted.txt"),
				Equals("  AU changed-them-added-us.txt"),
				Equals("  DU deleted-us.txt"),
				Equals("─── Staged changes"),
			).
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Filtering")).
					Select(Contains("No filter")).
					Confirm()
			}).
			// The status column of the other files is two wide too, so that the
			// names stay aligned
			Lines(
				Equals("─── Unstaged changes"),
				Equals("▼ /").IsSelected(),
				Equals("  UA added-them-changed-us.txt"),
				Equals("  DD both-deleted.txt"),
				Equals("  AU changed-them-added-us.txt"),
				Equals("  DU deleted-us.txt"),
				Equals("   ? untracked.txt"),
				Equals("─── Staged changes"),
			)
	},
})
