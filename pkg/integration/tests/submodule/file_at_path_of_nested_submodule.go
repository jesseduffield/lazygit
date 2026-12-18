package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FileAtPathOfNestedSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file whose path is the same as the path of a nested submodule inside its parent submodule is an ordinary file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		setupNestedSubmodules(shell)
		// The nested submodule is at modules/innerSubPath inside the outer
		// submodule, and so at modules/outerSubPath/modules/innerSubPath in
		// this repo
		shell.CreateFile("modules/innerSubPath", "content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Submodules().
			Focus().
			Lines(
				Equals("outerSubName").IsSelected(),
				Equals("  - innerSubName"),
			).
			SelectNextItem()

		t.Views().Main().
			Content(
				Contains("Path: modules/outerSubPath/modules/innerSubPath").
					/* EXPECTED:
					DoesNotContain("+content"),
					ACTUAL: */
					Contains("+content"),
			)

		t.Views().Files().
			Focus().
			Lines(
				/* EXPECTED:
				Equals("?? modules/innerSubPath").IsSelected(),
				ACTUAL: */
				Equals("?? modules/innerSubPath (submodule)").IsSelected(),
			).
			PressPrimaryAction().
			/* EXPECTED:
			Lines(
				Equals("A  modules/innerSubPath").IsSelected(),
			)
			ACTUAL: */
			Tap(func() {
				t.ExpectPopup().Alert().
					Title(Equals("Error")).
					Content(Contains("pathspec 'modules/innerSubPath' did not match any file(s) known to git")).
					Confirm()
			}).
			Lines(
				Equals("?? modules/innerSubPath (submodule)").IsSelected(),
			)
	},
})
