package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// CommitMessageOverlayController handles the keys of the popup that shows a
// commit's message over the main view: closing it, and scrolling a message that
// is taller or wider than the popup.
type CommitMessageOverlayController struct {
	baseController
	c *ControllerCommon
}

var _ types.IController = &CommitMessageOverlayController{}

func NewCommitMessageOverlayController(c *ControllerCommon) *CommitMessageOverlayController {
	return &CommitMessageOverlayController{
		baseController: baseController{},
		c:              c,
	}
}

func (self *CommitMessageOverlayController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	close := self.c.Helpers().CommitMessageOverlay.Close
	return []*types.Binding{
		{
			Keys:            opts.GetKeys(opts.Config.Universal.Return),
			Handler:         close,
			Description:     self.c.Tr.Close,
			DisplayOnScreen: true,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.ShowCommitMessage),
			Handler:     close,
			Description: self.c.Tr.Close,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.PrevItem),
			Handler:     func() error { return self.scrollUp(1) },
			Description: self.c.Tr.ScrollUp,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.NextItem),
			Handler:     func() error { return self.scrollDown(1) },
			Description: self.c.Tr.ScrollDown,
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.PrevPage),
			Handler: self.pageUp,
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.NextPage),
			Handler: self.pageDown,
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.ScrollUpMain),
			Handler: self.pageUp,
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.ScrollDownMain),
			Handler: self.pageDown,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.ScrollLeft),
			Handler:     self.scrollLeft,
			Description: self.c.Tr.ScrollLeft,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.ScrollRight),
			Handler:     self.scrollRight,
			Description: self.c.Tr.ScrollRight,
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.GotoTop),
			Handler: func() error { return self.scrollUp(self.view().ViewLinesHeight()) },
		},
		{
			Keys:    opts.GetKeys(opts.Config.Universal.GotoBottom),
			Handler: func() error { return self.scrollDown(self.view().ViewLinesHeight()) },
		},
	}
}

func (self *CommitMessageOverlayController) GetMouseKeybindings(opts types.KeybindingsOpts) []*gocui.ViewMouseBinding {
	return []*gocui.ViewMouseBinding{
		{
			ViewName: self.view().Name(),
			Key:      gocui.MouseWheelUp,
			Handler: func(gocui.ViewMouseBindingOpts) error {
				return self.scrollUp(self.c.UserConfig().Gui.ScrollHeight)
			},
		},
		{
			ViewName: self.view().Name(),
			Key:      gocui.MouseWheelDown,
			Handler: func(gocui.ViewMouseBindingOpts) error {
				return self.scrollDown(self.c.UserConfig().Gui.ScrollHeight)
			},
		},
	}
}

func (self *CommitMessageOverlayController) Context() types.Context {
	return self.c.Contexts().CommitMessageOverlay
}

func (self *CommitMessageOverlayController) view() *gocui.View {
	return self.c.Views().CommitMessageOverlay
}

func (self *CommitMessageOverlayController) scrollUp(lines int) error {
	self.view().ScrollUp(lines)
	return nil
}

func (self *CommitMessageOverlayController) scrollDown(lines int) error {
	self.view().ScrollDown(lines)
	return nil
}

func (self *CommitMessageOverlayController) scrollLeft() error {
	self.Context().GetViewTrait().ScrollLeft()
	afterScrollingSideways(self.Context())
	return nil
}

func (self *CommitMessageOverlayController) scrollRight() error {
	self.Context().GetViewTrait().ScrollRight()
	afterScrollingSideways(self.Context())
	return nil
}

func (self *CommitMessageOverlayController) pageUp() error {
	return self.scrollUp(self.view().InnerHeight())
}

func (self *CommitMessageOverlayController) pageDown() error {
	return self.scrollDown(self.view().InnerHeight())
}
