package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CopyRangeOfHashesToClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the hashes of a range of commits to the clipboard, skipping an update-ref todo",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
		config.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(1).
			NewBranch("branch1").
			CreateNCommitsStartingAt(2, 2).
			NewBranch("branch2").
			CreateNCommitsStartingAt(2, 4)

		shell.SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		hash3 := t.Git().GetCommitHash("HEAD~2")
		hash4 := t.Git().GetCommitHash("HEAD~1")

		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI commit-05").IsSelected(),
				Contains("CI commit-04"),
				Contains("CI * commit-03"),
				Contains("CI commit-02"),
				Contains("CI commit-01"),
			).
			NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.Edit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("CI commit-05"),
				Contains("pick").Contains("CI commit-04"),
				Contains("update-ref").Contains("branch1"),
				Contains("pick").Contains("CI commit-03"),
				Contains("─── Commits"),
				Contains("CI commit-02").IsSelected(),
				Contains("CI commit-01"),
			).
			NavigateToLine(Contains("commit-04")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.RangeSelectDown).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("CI commit-05"),
				Contains("pick").Contains("CI commit-04").IsSelected(),
				Contains("update-ref").Contains("branch1").IsSelected(),
				Contains("pick").Contains("CI commit-03").IsSelected(),
				Contains("─── Commits"),
				Contains("CI commit-02"),
				Contains("CI commit-01"),
			).
			Press(keys.Universal.CopyToClipboard)

		t.ExpectToast(Equals("2 items copied to clipboard"))

		t.FileSystem().FileContent("clipboard", Equals(hash4[:12]+"\n"+hash3[:12]+"\n"))
	},
})
