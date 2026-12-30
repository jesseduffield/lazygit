package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RemoveHandPickedRefs = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stop showing hand-picked branches and tags from the log menu, one by one or all at once",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommitWithDate("base", "2024-01-01T12:00:00")
		shell.NewBranch("one")
		shell.EmptyCommitWithDate("on one", "2024-01-02T12:00:00")
		shell.NewBranchFrom("two", "master")
		shell.EmptyCommitWithDate("on two", "2024-01-03T12:00:00")
		shell.NewBranchFrom("three", "master")
		shell.EmptyCommitWithDate("on three", "2024-01-04T12:00:00")
		shell.CreateLightweightTag("tagged", "HEAD")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Hand-picked branches and tags (0)")).
			Tooltip(Contains("Disabled: You haven't picked any branches or tags for the commits panel to show. Pick them with 'Show/hide in commit graph' in their panels.")).
			Cancel()

		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("three"),
				Contains("two"),
				Contains("one"),
			).
			NavigateToLine(Contains("three")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Branches.ToggleShowInGraph)

		t.Views().Tags().
			Focus().
			Press(keys.Branches.ToggleShowInGraph).
			Lines(
				Contains("◉").Contains("tagged"),
			)

		t.Views().Commits().
			Focus().
			Lines(
				Contains("on three"),
				Contains("on two"),
				Contains("on one"),
				Contains("base"),
			).
			Press(keys.Commits.OpenLogMenu)

		t.ExpectPopup().Menu().
			Title(Equals("Commit Log Options")).
			Select(Contains("Hand-picked branches and tags (4)")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Hand-picked branches and tags")).
			Lines(
				Equals("Choose a branch or tag to stop showing it in the commits panel."),
				Equals(""),
				Contains("one").Contains("local branch").IsSelected(),
				Contains("three").Contains("local branch"),
				Contains("two").Contains("local branch"),
				Contains("tagged").Contains("tag"),
				Contains("d Stop showing all of them"),
				Contains("Cancel"),
			).
			Tap(func() {
				t.Views().Menu().
					ContainsColoredText("#008000", "local branch").
					ContainsColoredText("#808000", "tag")
			}).
			Select(Contains("three")).
			Confirm()

		// The menu opens again with the next one selected. The tag still
		// shows the commit of three.
		t.ExpectPopup().Menu().
			Title(Equals("Hand-picked branches and tags")).
			Lines(
				Equals("Choose a branch or tag to stop showing it in the commits panel."),
				Equals(""),
				Contains("one"),
				Contains("two").IsSelected(),
				Contains("tagged"),
				Contains("d Stop showing all of them"),
				Contains("Cancel"),
			).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Hand-picked branches and tags")).
			Lines(
				Equals("Choose a branch or tag to stop showing it in the commits panel."),
				Equals(""),
				Contains("one"),
				Contains("tagged").IsSelected(),
				Contains("d Stop showing all of them"),
				Contains("Cancel"),
			).
			Confirm()

		// After the last one, the one before it
		t.ExpectPopup().Menu().
			Title(Equals("Hand-picked branches and tags")).
			Lines(
				Equals("Choose a branch or tag to stop showing it in the commits panel."),
				Equals(""),
				Contains("one").IsSelected(),
				Contains("d Stop showing all of them"),
				Contains("Cancel"),
			)

		t.Views().Commits().
			Lines(
				Contains("on one"),
				Contains("base"),
			)

		t.Views().Menu().Press(config.NewKeybinding("d"))

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("base"),
			)

		t.Views().Tags().
			Lines(
				Contains("tagged").DoesNotContain("◉"),
			)
	},
})
