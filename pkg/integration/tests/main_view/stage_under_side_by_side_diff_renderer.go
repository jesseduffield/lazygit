package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StageUnderSideBySideDiffRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage rows of a side-by-side diff: a changed line that takes two rows, and a line that is on one side only",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// Keep the main view as wide as it is when there are staged changes too
		cfg.GetUserConfig().Gui.MainPanelSplitMode = "vertical"
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin", DiffType: "sideBySide", Name: "side by side"},
			{Type: "rawGit"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "start\ngone\nthe old text needs a second row in its column\nend\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "start\nthe new text needs a second row in its column\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			ContainsLines(
				Equals("file1@1"),
				Equals(""),
				Equals("start                          │start"),
				Equals("gone                           │").IsSelected(),
				Equals("the old text needs a second row│the new text needs a second row"),
				Equals("in its column                  │in its column"),
				Equals("end                            │end"),
			).
			// Each of the two rows stands for the whole change
			NavigateToLine(Equals("in its column                  │in its column")).
			PressPrimaryAction()

		t.Views().Main().
			ContainsLines(
				Equals("start                          │start"),
				Equals("gone                           │"),
				Equals("the new text needs a second row│the new text needs a second row"),
				Equals("in its column                  │in its column"),
				Equals("end                            │end"),
			)
		t.Views().Secondary().
			ContainsLines(
				Equals("start                          │start"),
				Equals("gone                           │gone"),
				Equals("the old text needs a second row│the new text needs a second row"),
				Equals("in its column                  │in its column"),
				Equals("end                            │end"),
			)

		t.Views().Main().
			NavigateToLine(Equals("gone                           │")).
			PressPrimaryAction()

		t.Views().Files().
			Lines(
				Equals("M  file1"),
			)
	},
})
