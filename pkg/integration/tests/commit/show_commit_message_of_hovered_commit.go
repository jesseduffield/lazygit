package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowCommitMessageOfHoveredCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While the commit message popup is open, hovering over a commit in the commits or sub-commits panel shows that commit's message, without selecting it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first\n\nBody of first")
		shell.EmptyCommit("second\n\nBody of second")
		shell.NewBranch("feature")
		shell.EmptyCommit("feature commit\n\nBody of feature commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second").IsSelected(),
				Contains("first"),
			).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("Body of second"))

		// A single step of the mouse could be the start of a movement towards
		// the popup, so the popup shows the commit once the mouse rests on it
		t.Views().Commits().
			Hover(5, 1)

		t.Views().CommitMessageOverlay().
			IsFocused().
			ContentEventually(Contains("Body of first"))

		t.Views().Commits().
			Hover(5, 0)

		t.Views().CommitMessageOverlay().
			IsFocused().
			ContentEventually(Contains("Body of second")).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("second").IsSelected(),
				Contains("first"),
			)

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			PressEnter()

		t.Views().SubCommits().
			IsFocused().
			Lines(
				Contains("feature commit").IsSelected(),
				Contains("second"),
				Contains("first"),
			).
			Press(keys.Universal.ShowCommitMessage)

		t.Views().CommitMessageOverlay().
			IsFocused().
			Content(Contains("Body of feature commit"))

		t.Views().SubCommits().
			Hover(5, 2)

		t.Views().CommitMessageOverlay().
			IsFocused().
			ContentEventually(Contains("Body of first")).
			PressEscape()

		t.Views().SubCommits().
			IsFocused().
			Lines(
				Contains("feature commit").IsSelected(),
				Contains("second"),
				Contains("first"),
			)
	},
})
