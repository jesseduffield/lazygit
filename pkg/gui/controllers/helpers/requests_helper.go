package helpers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// RequestsHelper does what the requests that other lazygit processes send ask
// for (see the --listen and --server options). Handling a request takes two
// steps: PrepareForRequestAbout, and then the method of the request. Its
// methods must be called on the UI thread.
type RequestsHelper struct {
	c *HelperCommon

	lineOriginHelper *LineOriginHelper
}

func NewRequestsHelper(c *HelperCommon, lineOriginHelper *LineOriginHelper) *RequestsHelper {
	return &RequestsHelper{
		c:                c,
		lineOriginHelper: lineOriginHelper,
	}
}

// PrepareForRequestAbout checks that lazygit can handle a request about the
// file at path now. It returns an error that says why it can't, for example
// because a popup is open, or because the file isn't in the repo that lazygit
// has open.
func (self *RequestsHelper) PrepareForRequestAbout(path string) error {
	if len(self.c.Context().CurrentPopup()) > 0 {
		return errors.New(self.c.Tr.CantHandleRequestWhilePopupIsOpen)
	}

	if _, ok := utils.RelPathInside(self.c.Git().RepoPaths.WorktreePath(), path); !ok {
		return errors.New(utils.ResolvePlaceholderString(
			self.c.Tr.FileNotInRepository, map[string]string{"path": path}))
	}
	return nil
}

// ShowOriginOfFileLine starts showing where the given line of the file at path
// came from, as --blame does when lazygit starts
func (self *RequestsHelper) ShowOriginOfFileLine(path string, line int) error {
	return self.lineOriginHelper.ShowOriginOfFileLine(path, line)
}
