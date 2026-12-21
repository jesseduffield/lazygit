package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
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

// RenderLog renders the log of refName that the user has picked into the main
// view, with the given title and the prefix above the log
func (self *BranchLogHelper) RenderLog(refName string, title string, prefix types.Prefix) {
	log, index, count := self.c.Git().Branch.BranchLog()
	cmd := self.c.Git().Branch.BranchLogCmdObj(log, refName).GetCmd()
	task := types.NewRunCommandTaskWithPrefix(cmd, prefix)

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
