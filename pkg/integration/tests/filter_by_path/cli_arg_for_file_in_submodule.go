package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CliArgForFileInSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by the path of a file in a submodule, using a CLI arg; lazygit opens the submodule",
	ExtraCmdArgs: []string{"-f=my_submodule/filterFile"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.CloneIntoSubmodule("my_submodule", "my_submodule")
		shell.Commit("add submodule")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Content(Contains("my_submodule"))

		postFilterTest(t)
	},
})
