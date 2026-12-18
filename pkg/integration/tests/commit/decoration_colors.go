package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DecorationColors = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The expanded commits panel shows the decorations of commits in the colors of git log",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CreateLightweightTag("v1", "HEAD")
		shell.RunCommand([]string{"git", "update-ref", "refs/remotes/origin/master", "HEAD"})
		shell.RunCommand([]string{"git", "branch", "other"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		yellow, cyan, green, red := "#808000", "#008080", "#008000", "#800000"

		t.Views().Commits().
			Focus().
			Press(keys.Universal.NextScreenMode).
			Lines(
				Contains("○ (HEAD -> master, tag: v1, origin/master, other) one"),
			).
			ContainsColoredText(yellow, "(").
			ContainsColoredText(cyan, "HEAD").
			ContainsColoredText(yellow, " -> ").
			ContainsColoredText(green, "master").
			ContainsColoredText(yellow, "tag: v1").
			ContainsColoredText(red, "origin/master").
			ContainsColoredText(green, "other").
			ContainsColoredText(yellow, ")")
	},
})
