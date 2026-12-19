package patch_building

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuildPatchFromCommitOfOtherBranchInWholeGraph = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With the whole git graph shown, a patch built from a commit of another branch can be applied, but not moved out of that commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("feature")
		shell.EmptyCommitWithDate("on feature", "2024-01-02T12:00:00")
		shell.Checkout("master")
		shell.CreateFileAndAdd("file", "content\n")
		shell.EmptyCommitWithDate("on master", "2024-01-03T12:00:00")
		shell.Checkout("feature")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("on master").IsSelected(),
				Contains("on feature"),
				Contains("base"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("file").IsSelected(),
			).
			PressPrimaryAction()

		t.Views().Information().Content(Contains("Building patch"))

		t.Views().CommitFiles().
			Press(keys.Universal.CreatePatchOptionsMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Patch options")).
			/* EXPECTED:
			Lines(
				Contains("Reset patch"),
				Contains("Apply patch"),
				Contains("Apply patch in reverse"),
				Contains("Copy patch to clipboard"),
				Contains("Cancel"),
			)
			ACTUAL: */
			Lines(
				Contains("Reset patch"),
				Contains("Apply patch"),
				Contains("Apply patch in reverse"),
				Contains("Remove patch from original commit"),
				Contains("Move patch out into index"),
				Contains("Move patch into new commit after the original commit"),
				Contains("Move patch into new commit before the original commit"),
				Contains("Copy patch to clipboard"),
				Contains("Cancel"),
			)
	},
})
