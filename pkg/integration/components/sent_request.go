package components

import (
	"fmt"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/ipc"
)

// SendBlameRequest sends lazygit the request that
// `lazygit --server=<socket> --blame=<path>:<line>` sends to a lazygit that
// runs with --listen=<socket>: to show the origin of the given line of the file
// at path. path is relative to the directory that the test runs in.
func (self *TestDriver) SendBlameRequest(path string, line int) *SentRequest {
	self.SetCaption(fmt.Sprintf("Sending a request to blame %s:%d", path, line))
	sent := self.SendBlameRequestWithoutWaitingForIdle(path, line)
	self.gui.WaitUntilIdle()
	return sent
}

// SendBlameRequestWithoutWaitingForIdle is like SendBlameRequest, but waits only
// until lazygit has accepted or rejected the request, not until it is idle. Use
// it to send a request while lazygit is busy with a git command that the test
// holds (see PressWithoutWaitingForIdle). It doesn't show a caption, because
// that waits until lazygit is idle.
func (self *TestDriver) SendBlameRequestWithoutWaitingForIdle(path string, line int) *SentRequest {
	// Like the --blame option, resolve the symlinks in the directory of the file
	absPath := filepath.Join(self.shell.dir, path)
	if dir, err := filepath.EvalSymlinks(filepath.Dir(absPath)); err == nil {
		absPath = filepath.Join(dir, filepath.Base(absPath))
	}

	err := self.gui.SendRequest(ipc.Request{Blame: &ipc.BlameRequest{Path: absPath, Line: line}})
	self.Wait(self.inputDelay)
	return &SentRequest{t: self, err: err}
}

// SendFilterRequest sends lazygit the request that
// `lazygit --server=<socket> --filter=<path>` sends to a lazygit that runs with
// --listen=<socket>: to filter the commits by path. path is relative to the
// directory that the test runs in.
func (self *TestDriver) SendFilterRequest(path string) *SentRequest {
	self.SetCaption("Sending a request to filter by " + path)
	return self.sendFilterRequest(ipc.FilterRequest{Path: path})
}

// SendFilterRequestForLines sends lazygit the request that
// `lazygit --server=<socket> --filter=<path> --line-range=<start>,<end>`
// sends to a lazygit that runs with --listen=<socket>: to filter the commits
// by a range of lines of the file at path. path is relative to the directory
// that the test runs in.
func (self *TestDriver) SendFilterRequestForLines(path string, start int, end int) *SentRequest {
	self.SetCaption(fmt.Sprintf("Sending a request to filter by lines %d-%d of %s", start, end, path))
	return self.sendFilterRequest(ipc.FilterRequest{Path: path, Lines: &ipc.LineRange{Start: start, End: end}})
}

// sendFilterRequest sends lazygit the given request to filter the commits.
// Its path is relative to the directory that the test runs in.
func (self *TestDriver) sendFilterRequest(request ipc.FilterRequest) *SentRequest {
	// Like the --filter option, resolve the symlinks in the directory that the
	// path is relative to
	dir := self.shell.dir
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	request.Path = filepath.Join(dir, request.Path)

	err := self.gui.SendRequest(ipc.Request{Filter: &request})
	self.gui.WaitUntilIdle()
	self.Wait(self.inputDelay)
	return &SentRequest{t: self, err: err}
}

// SentRequest is a request that a test sent to lazygit, as another lazygit
// process does
type SentRequest struct {
	t *TestDriver
	// The error that the sender got
	err error
}

// IsAccepted asserts that lazygit accepted the request
func (self *SentRequest) IsAccepted() {
	if self.err != nil {
		self.t.Fail(fmt.Sprintf("Expected lazygit to accept the request, but it rejected it: %s", self.err))
	}
}

// IsRejected asserts that lazygit rejected the request, and that its reason
// matches matcher
func (self *SentRequest) IsRejected(matcher *TextMatcher) {
	if self.err == nil {
		self.t.Fail("Expected lazygit to reject the request, but it accepted it")
		return
	}
	self.t.matchString(matcher, "Unexpected reason for rejecting the request", func() string {
		return self.err.Error()
	})
}
