package gui

import (
	"errors"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/ipc"
)

// handleRequest starts doing what a request from another lazygit process asks
// for, which goes on after it has returned. That process is
// `lazygit --server=<socket>`, and this one runs with --listen=<socket>. It
// returns an error that says why it can't, for example because a popup is
// open. It must not be called on the UI thread.
func (gui *Gui) handleRequest(request ipc.Request) error {
	if request.Blame != nil {
		blame := *request.Blame
		return gui.handleRequestAbout(blame.Path, request.Deadline, func(requests *helpers.RequestsHelper) error {
			return requests.ShowOriginOfFileLine(blame.Path, blame.Line)
		})
	}
	if request.Filter != nil {
		filter := *request.Filter
		var lines *models.LineRange
		if filter.Lines != nil {
			lines = &models.LineRange{Start: filter.Lines.Start, End: filter.Lines.End}
		}
		return gui.handleRequestAbout(filter.Path, request.Deadline, func(requests *helpers.RequestsHelper) error {
			return requests.FilterByPath(filter.Path, lines)
		})
	}

	return gui.onUIThreadForRequest(request.Deadline, func() error {
		return errors.New(gui.c.Tr.UnknownRequest)
	})
}

// handleRequestAbout runs handle on the UI thread for a request with the given
// deadline that is about the file or directory at path, and returns its error,
// unless lazygit can't handle the request (see
// RequestsHelper.PrepareForRequestAbout). If the path is in another repo, it
// switches to that repo first. It must not be called on the UI thread.
func (gui *Gui) handleRequestAbout(
	path string, deadline time.Time, handle func(requests *helpers.RequestsHelper) error,
) error {
	// Ask git now, so that the UI thread doesn't wait for it
	repo := helpers.FindRepoOf(gui.os.Cmd, path)

	return gui.onUIThreadForRequest(deadline, func() error {
		if err := gui.helpers.Requests.PrepareForRequestAbout(repo, path); err != nil {
			return err
		}
		// Switching to another repo replaced the helpers
		return handle(gui.helpers.Requests)
	})
}

// onUIThreadForRequest runs handle on the UI thread for a request with the
// given deadline, waits for it, and returns its error, unless lazygit can't
// handle requests now, or doesn't get to it before the deadline (see
// requestGate). It must not be called on the UI thread.
func (gui *Gui) onUIThreadForRequest(deadline time.Time, handle func() error) error {
	onUIThread := func(f func()) {
		gui.c.OnUIThread(func() error {
			f()
			return nil
		})
	}
	return gui.requestGate.run(onUIThread, gui.stopChan, deadline, handle)
}
