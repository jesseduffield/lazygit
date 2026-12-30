package helpers

import (
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// CommitMessageOverlayHelper shows the message of a commit in a popup over the
// main view. The popup leaves the diff and the panel beneath it alone, so that
// closing it returns to them as they were.
//
// While the popup is open, moving the mouse over a commit in a list of commits
// shows that commit's message instead.
type CommitMessageOverlayHelper struct {
	c *HelperCommon

	// The commit whose message the popup shows, or is about to show once git
	// has output it
	hash string

	// Counts the messages that the popup was asked to show, so that a message
	// that git outputs after a later one was asked for is dropped
	generation int

	// Where the mouse has been while the popup is open
	mouseTrail mouseTrail

	// Counts the movements of the mouse, so that a switch to another commit
	// that waits for the mouse to rest knows whether it has moved since
	mouseMoves int
}

// While the mouse may be heading for the popup, the time that it has to rest on
// a commit before the popup shows that commit's message
const mouseRestDuration = 100 * time.Millisecond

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

	self.hash = commit.Hash()
	self.generation++
	self.mouseTrail.reset()
	self.mouseMoves++
	self.setContent(text)
	self.c.Context().Push(self.c.Contexts().CommitMessageOverlay, types.OnFocusOpts{})
	return nil
}

func (self *CommitMessageOverlayHelper) Close() error {
	self.c.Context().Pop()
	return nil
}

// OnMouseMove shows the message of the commit under the mouse pointer while the
// popup is open. It does nothing when the pointer is anywhere but on a commit,
// so the popup keeps the message of the commit that the pointer was on last.
//
// While the mouse may be heading for the popup, the popup waits for it to rest
// on a commit before it shows that commit's message, so that the user can go to
// the popup, or to the diff below it, to scroll them. Moving on cancels the wait.
// It must be called on the UI thread.
func (self *CommitMessageOverlayHelper) OnMouseMove(x, y int) {
	if !self.c.Context().IsCurrent(self.c.Contexts().CommitMessageOverlay) {
		return
	}
	self.mouseTrail.add(x, y, time.Now())
	self.mouseMoves++
	commit, list := self.commitAt(x, y)
	if commit == nil || commit.Hash() == "" || commit.Hash() == self.hash {
		return
	}

	if self.mayBeHeadingForPopup(list) {
		self.switchToWhenMouseRests(commit)
		return
	}
	self.switchTo(commit)
}

func (self *CommitMessageOverlayHelper) switchToWhenMouseRests(commit *models.Commit) {
	mouseMoves := self.mouseMoves
	repoGeneration := self.c.State().GetRepoGeneration()
	time.AfterFunc(mouseRestDuration, utils.SafeFunc(func() {
		self.c.OnUIThread(func() error {
			if self.c.State().GetRepoGeneration() == repoGeneration &&
				self.mouseMoves == mouseMoves &&
				self.c.Context().IsCurrent(self.c.Contexts().CommitMessageOverlay) {
				self.switchTo(commit)
			}
			return nil
		})
	}))
}

func (self *CommitMessageOverlayHelper) switchTo(commit *models.Commit) {
	self.hash = commit.Hash()
	self.generation++
	generation := self.generation
	repoGeneration := self.c.State().GetRepoGeneration()
	git := self.c.Git()
	hash := commit.Hash()
	self.c.OnWorker(func(gocui.Task) error {
		text, err := git.Commit.GetCommitHeaderAndMessage(hash)
		if err != nil {
			self.c.Log.Error(err)
			return nil
		}
		self.c.OnUIThread(func() error {
			if self.c.State().GetRepoGeneration() != repoGeneration ||
				self.generation != generation ||
				!self.c.Context().IsCurrent(self.c.Contexts().CommitMessageOverlay) {
				return nil
			}
			self.setContent(text)
			return nil
		})
		return nil
	})
}

// A panel that lists commits, one per row, apart from rows such as section
// headers that the panel maps away
type hoverableCommitList interface {
	GetView() *gocui.View
	ViewIndexToModelIndex(int) int
	GetCommits() []*models.Commit
}

// mayBeHeadingForPopup reports whether the mouse may be moving from the view of
// list towards the popup, which is to the right of it.
//
// If the side panels are above the main view, or a side panel takes the whole
// screen and the popup sits over it, the popup isn't to the right of the list.
// The way to it then has the same direction as the way from one commit to the
// next, so the mouse is never taken to be heading for it.
func (self *CommitMessageOverlayHelper) mayBeHeadingForPopup(list *gocui.View) bool {
	popupX0, _, _, _ := self.c.Views().CommitMessageOverlay.Dimensions()
	_, _, listX1, _ := list.Dimensions()
	return popupX0 > listX1 && !self.mouseTrail.isClearlyNotHeadingRight()
}

// commitAt returns the commit in the row of a list of commits at the given
// screen position and the view of that list, or nil if there is none.
func (self *CommitMessageOverlayHelper) commitAt(x, y int) (*models.Commit, *gocui.View) {
	view, err := self.c.GocuiGui().VisibleViewByPosition(x, y)
	if err != nil {
		return nil, nil
	}
	for _, list := range []hoverableCommitList{
		self.c.Contexts().LocalCommits,
		self.c.Contexts().SubCommits,
		self.c.Contexts().ReflogCommits,
	} {
		if list.GetView() != view {
			continue
		}
		x0, y0, x1, y1 := view.Dimensions()
		if x <= x0 || x >= x1 || y <= y0 || y >= y1 {
			// On the frame
			return nil, nil
		}
		index := list.ViewIndexToModelIndex(view.OriginY() + y - y0 - 1)
		commits := list.GetCommits()
		if index < 0 || index >= len(commits) {
			return nil, nil
		}
		return commits[index], view
	}
	return nil, nil
}

func (self *CommitMessageOverlayHelper) setContent(text string) {
	view := self.c.Views().CommitMessageOverlay
	view.Title = self.c.Tr.CommitMessageOverlayTitle
	self.c.SetViewContent(view, strings.TrimRight(text, "\n"))
	view.SetOrigin(0, 0)
}
