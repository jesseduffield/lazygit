package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageUntrackedSubmodules = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Unstage newly added submodules, so that they show up as untracked directories, and stage them again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		// git keeps the git dir of this submodule in .git/modules
		shell.CloneIntoSubmodule("sub", "modules/sub")
		// This one keeps the .git directory that it had as a repository of
		// its own before it was added as a submodule
		shell.RunCommand([]string{"git", "init", "nested"})
		shell.RunCommand([]string{"git", "-C", "nested", "commit", "--allow-empty", "-m", "nested commit"})
		shell.RunCommand([]string{"git", "submodule", "add", "./nested", "nested"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("A  .gitmodules").IsSelected(),
				Equals("A  modules/sub (submodule)"),
				Equals("A  nested (submodule)"),
			).
			NavigateToLine(Contains("modules/sub")).
			Press(keys.Universal.RangeSelectDown).
			PressPrimaryAction().
			Lines(
				Equals("A  .gitmodules"),
				Equals("?? modules/sub (submodule)").IsSelected(),
				Equals("?? nested (submodule)").IsSelected(),
			).
			PressEscape().
			NavigateToLine(Contains("modules/sub"))

		t.Views().Main().
			Content(
				/* EXPECTED:
				Contains("'modules/sub' is a submodule that .gitmodules lists").
				ACTUAL: */
				Contains("'modules/sub' is left over from a submodule").
					Contains("── Status of 'modules/sub' ─"),
			)

		t.Views().Files().
			NavigateToLine(Contains("nested"))

		t.Views().Main().
			Content(
				/* EXPECTED:
				Contains("'nested' is a submodule that .gitmodules lists").
				ACTUAL: */
				Contains("'nested' is a git repository of its own").
					Contains("── Status of 'nested' ─"),
			)

		t.Views().Files().
			NavigateToLine(Contains("modules/sub")).
			Press(keys.Universal.RangeSelectDown).
			PressPrimaryAction().
			/* EXPECTED:
			Lines(
				Equals("A  .gitmodules"),
				Equals("A  modules/sub (submodule)").IsSelected(),
				Equals("A  nested (submodule)").IsSelected(),
			)
			ACTUAL: */
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Can't stage 'modules/sub' because it is a git repository of its own. Discard it with d, or ignore it with i."))
			}).
			Lines(
				Equals("A  .gitmodules"),
				Equals("?? modules/sub (submodule)").IsSelected(),
				Equals("?? nested (submodule)").IsSelected(),
			)
	},
})
