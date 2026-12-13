package blame_from_command_line

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RequestForFileInNestedSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A request to show the origin of a line of a file in a submodule of a submodule enters that submodule; escape goes back to the repo that lazygit was in, like after entering the submodule from the submodules panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		// repo/outer is a submodule of the repo, and repo/outer/inner a submodule
		// of that
		shell.EmptyCommit("initial repo commit")

		shell.Chdir("..")
		shell.CreateDir("inner")
		shell.Chdir("inner")
		shell.Init()
		shell.CreateFileAndAdd("file.txt", "1\n2\n")
		shell.Commit("01")
		shell.UpdateFileAndAdd("file.txt", "1\ntwo\n")
		shell.Commit("02")

		shell.Chdir("..")
		shell.CreateDir("outer")
		shell.Chdir("outer")
		shell.Init()
		shell.EmptyCommit("initial outer commit")
		shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "../inner", "inner"})
		shell.Commit("add inner")

		shell.Chdir("../repo")
		shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "../outer", "outer"})
		shell.Commit("add outer")
		shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "update", "--init", "--recursive"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SendBlameRequest("outer/inner/file.txt", 2).
			IsAccepted()

		t.Views().Status().
			Content(Contains("inner"))

		t.Views().Commits().
			Lines(
				Contains("02").IsSelected(),
				Contains("01"),
			)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+two"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			PressEscape()

		t.Views().Status().
			Content(Contains("repo → master"))

		t.Views().Commits().
			Lines(
				Contains("add outer"),
				Contains("initial repo commit"),
			)
	},
})
