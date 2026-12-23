package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// JumpHistoryController lets the user go back and forward through the jumps to
// the origins of lines that a list of commits made. It is attached to the
// lists, to the files panel and the merge conflicts view, whose jumps the lists
// record, and to the main view, for the diff of one of them.
type JumpHistoryController struct {
	baseController
	c *ControllerCommon

	context types.Context
}

var _ types.IController = &JumpHistoryController{}

func NewJumpHistoryController(c *ControllerCommon, context types.Context) *JumpHistoryController {
	return &JumpHistoryController{
		baseController: baseController{},
		c:              c,
		context:        context,
	}
}

func (self *JumpHistoryController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	describe := func(description string) func() string {
		return func() string {
			if self.list() == nil {
				return ""
			}
			return description
		}
	}

	return []*types.Binding{
		{
			Keys: opts.GetKeys(opts.Config.Universal.JumpBack),
			Handler: func() error {
				if list := self.list(); list != nil {
					self.c.Helpers().CommitJump.GoBackInJumpHistory(list)
				}
				return nil
			},
			Description:     self.c.Tr.JumpBack,
			DescriptionFunc: describe(self.c.Tr.JumpBack),
			GetDisabledReason: func() *types.DisabledReason {
				if list := self.list(); list != nil && !self.c.Helpers().CommitJump.JumpHistoryOf(list).CanGoBack() {
					return &types.DisabledReason{Text: self.c.Tr.NoJumpToGoBackTo}
				}
				return nil
			},
			Tooltip: self.c.Tr.JumpBackTooltip,
		},
		{
			Keys: opts.GetKeys(opts.Config.Universal.JumpForward),
			Handler: func() error {
				if list := self.list(); list != nil {
					self.c.Helpers().CommitJump.GoForwardInJumpHistory(list)
				}
				return nil
			},
			Description:     self.c.Tr.JumpForward,
			DescriptionFunc: describe(self.c.Tr.JumpForward),
			GetDisabledReason: func() *types.DisabledReason {
				if list := self.list(); list != nil && !self.c.Helpers().CommitJump.JumpHistoryOf(list).CanGoForward() {
					return &types.DisabledReason{Text: self.c.Tr.NoJumpToGoForwardTo}
				}
				return nil
			},
			Tooltip: self.c.Tr.JumpForwardTooltip,
		},
	}
}

func (self *JumpHistoryController) Context() types.Context {
	return self.context
}

// list returns the list of commits whose jump history the keys go through, or
// nil if there is none. The files panel goes through the history of the
// commits panel, which records its jumps. For a line of a file with conflicts,
// the sub-commits panel may do that instead, but going back from there leads to
// the merge conflicts view. That view goes through the history of the list that
// the last jump went to. The main view goes through the history of the panel
// whose diff it shows.
func (self *JumpHistoryController) list() types.Context {
	panel := self.context
	if panel.GetKey() == context.MERGE_CONFLICTS_CONTEXT_KEY {
		return self.c.Helpers().ConflictOrigin.JumpHistoryList()
	}
	if panel.GetKind() == types.MAIN_CONTEXT {
		// NextInStack panics for a context that isn't in the stack
		if !self.c.Context().IsInStack(panel) {
			return nil
		}
		panel = self.c.Context().NextInStack(panel)
		if panel == nil {
			return nil
		}
	}

	switch panel.GetKey() {
	case context.LOCAL_COMMITS_CONTEXT_KEY, context.SUB_COMMITS_CONTEXT_KEY:
		return panel
	case context.FILES_CONTEXT_KEY:
		return self.c.Contexts().LocalCommits
	default:
		return nil
	}
}
