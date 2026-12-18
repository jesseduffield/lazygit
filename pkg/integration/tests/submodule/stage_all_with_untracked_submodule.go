package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageAllWithUntrackedSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage all files while .gitmodules lists a submodule whose directory is untracked",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "modules/sub")
		shell.RunCommand([]string{"git", "rm", "--cached", "modules/sub"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("A  .gitmodules").IsSelected(),
				Equals("?? modules/sub (submodule)"),
			).
			Press(keys.Files.ToggleStagedAll).
			Lines(
				Equals("A  .gitmodules").IsSelected(),
				Equals("A  modules/sub (submodule)"),
			)
	},
})
