package helpers

import (
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// BranchLogHelper renders the logs of git.branchLogs, which the main view shows
// for the branch, remote branch or tag that is selected in its panel
type BranchLogHelper struct {
	c *HelperCommon
}

func NewBranchLogHelper(c *HelperCommon) *BranchLogHelper {
	return &BranchLogHelper{
		c: c,
	}
}

// RenderLog renders the log of ref that the user has picked into the main
// view, with the given title and the prefix above the log
func (self *BranchLogHelper) RenderLog(ref models.Ref, title string, prefix types.Prefix) {
	log, index, count := self.c.Git().Branch.BranchLog()

	var task types.UpdateTask
	if log.CustomLogCommand == "" {
		task = self.CommitLogTask(git_commands.CommitLogOptions{
			RefName:            ref.FullRefName(),
			RefForPushedStatus: ref,
			FirstParent:        log.FirstParent,
		}, prefix)
	} else {
		cmd := self.c.Git().Branch.BranchLogCmdObj(log, ref.FullRefName()).GetCmd()
		task = types.NewRunCommandTaskWithPrefix(cmd, prefix)
	}

	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    presentation.LogTitle(self.c.Tr, title, log.Name, index, count),
			Task:     task,
			DontWrap: !log.WrapsLines(),
			Logs: &types.MainViewLogs{
				Count: count,
				Cycle: func(delta int) {
					self.c.Git().Branch.CycleBranchLogs(delta)
					self.c.Context().CurrentSide().HandleRenderToMain()
				},
			},
		},
	})
}

// CommitLogTask returns the task that renders the log of opts as lazygit shows
// it, with the commit graph and the columns of the commits panel
func (self *BranchLogHelper) CommitLogTask(opts git_commands.CommitLogOptions, prefix types.Prefix) types.UpdateTask {
	opts.HashPool = &utils.StringPool{}
	opts.MainBranches = self.c.Model().MainBranches
	// Taken here, on the UI thread, because the task streams the commits on a
	// goroutine of its own
	commitLoader := self.c.Git().Loaders.CommitLoader

	terminalName, terminalVersion := self.c.GocuiGui().Terminal()
	symbolSet := graph.SymbolSetForStyle(self.c.UserConfig().Gui.CommitGraphStyle, terminalName, terminalVersion)
	commitLog := presentation.NewCommitLog(self.c.Common, symbolSet, time.Now(), opts.FirstParent)

	key := "log of " + opts.RefName
	if !opts.OtherRefs.IsEmpty() {
		key = "log of all branches"
	}

	return &types.RenderCommitLogTask{
		StreamCommits: func(stop <-chan struct{}, onCommit func(*models.Commit) bool) error {
			return commitLoader.StreamCommits(opts, stop, onCommit)
		},
		LayOutRows: commitLog.Rows,
		Key:        key,
		Prefix:     prefix,
	}
}
