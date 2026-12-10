package helpers

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// CommitMessageOverlayHelper shows the message of a commit in a popup over the
// main view. The popup leaves the diff and the panel beneath it alone, so that
// closing it returns to them as they were.
type CommitMessageOverlayHelper struct {
	c *HelperCommon
}

func NewCommitMessageOverlayHelper(c *HelperCommon) *CommitMessageOverlayHelper {
	return &CommitMessageOverlayHelper{
		c: c,
	}
}

func (self *CommitMessageOverlayHelper) Show(commit *models.Commit) error {
	text, err := self.c.Git().Commit.GetCommitHeaderAndMessage(commit.Hash())
	if err != nil {
		return err
	}

	view := self.c.Views().CommitMessageOverlay
	view.Title = self.c.Tr.CommitMessageOverlayTitle
	self.c.SetViewContent(view, strings.TrimRight(text, "\n"))
	view.SetOrigin(0, 0)
	self.c.Context().Push(self.c.Contexts().CommitMessageOverlay, types.OnFocusOpts{})
	return nil
}

func (self *CommitMessageOverlayHelper) Close() error {
	self.c.Context().Pop()
	return nil
}
