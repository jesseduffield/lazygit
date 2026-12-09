package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ClearFilterWhileRefreshing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Clear the filter while a refresh that started with the filter is still running; the lists stay unfiltered when that refresh finishes",
	ExtraCmdArgs: []string{"-f=filterFile", "--screen-mode=normal"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
		shell.NewBranch("other")
		shell.Checkout("master")
		shared.PrepareToHoldStatus(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("both files").IsSelected(),
				Contains("only filterFile"),
			)

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("other"))

		// The refresh after the checkout loads the lists with the filter, and
		// shows them only once its git status is done
		shared.HoldNextStatus(t)
		t.PressWithoutWaitingForIdle(keys.Universal.Select)
		shared.WaitUntilStatusIsHeld(t)

		t.PressWithoutWaitingForIdle(keys.Universal.Return)
		t.Views().Commits().
			ContentEventually(Contains("only otherFile"))

		shared.ReleaseHeldGitCommands(t)

		t.Views().Information().
			Content(DoesNotContain("Filtering by"))

		t.Views().Commits().
			Lines(
				/* EXPECTED:
				Contains("none of the two"),
				Contains("both files"),
				Contains("only otherFile"),
				Contains("only filterFile"),
				ACTUAL: */
				Contains("both files"),
				Contains("only filterFile"),
			)

		t.Views().ReflogCommits().
			Focus().
			TopLines(
				/* EXPECTED:
				Contains("checkout: moving from master to other"),
				ACTUAL: */
				Contains("commit: both files"),
			)
	},
})
