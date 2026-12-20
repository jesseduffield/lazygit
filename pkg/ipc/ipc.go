// Package ipc lets one lazygit process send requests to another one, which
// listens for them at a Unix domain socket. A request and the answer to it are
// one line of JSON each.
package ipc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

// Request is what one lazygit process asks another one to do. Exactly one of
// its fields is set. If a listener gets a request with none of the fields that
// it knows, for example from a newer lazygit, it rejects it.
type Request struct {
	Blame  *BlameRequest  `json:"blame,omitempty"`
	Filter *FilterRequest `json:"filter,omitempty"`

	// The time by which the listener has to take the request. If it hasn't
	// started on it by then, it rejects it with ErrTimedOut, and doesn't act
	// on it later: the sender has given up on it. Send sets it.
	Deadline time.Time `json:"deadline,omitzero"`
}

// BlameRequest asks to show where a line of a file came from, as the --blame
// option does: the commit that last changed it, with the line selected in its
// diff.
type BlameRequest struct {
	// The absolute path of the file. The listener's working directory isn't
	// that of the sender.
	Path string `json:"path"`
	Line int    `json:"line"`
}

// FilterRequest asks to filter the commits by a path, as the --filter option
// does
type FilterRequest struct {
	// The absolute path of the file or directory. The listener's working
	// directory isn't that of the sender.
	Path string `json:"path"`
	// The range of lines of the file to filter by, as lines of the file in
	// the working tree, as the --line-range option gives them; nil to filter
	// by the whole file
	Lines *LineRange `json:"lines,omitempty"`
}

// LineRange is a range of lines of a file, counted from 1, with both ends
// included
type LineRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// The answer to a request
type response struct {
	// Why the listener rejected the request, or "" if it accepted it
	Error string `json:"error,omitempty"`
	// Set if the listener rejected the request because it didn't get to it
	// before its deadline
	TimedOut bool `json:"timedOut,omitempty"`
}

// ErrNotListening is what Send returns, wrapped, if no lazygit listens at the
// socket, or if the lazygit there quit before it accepted the request.
var ErrNotListening = errors.New("no lazygit is listening")

// ErrQuitting is what the handler of Serve returns if it can't accept a request
// because lazygit is quitting. Serve then closes the connection without an
// answer, as if lazygit had quit already.
var ErrQuitting = errors.New("lazygit is quitting")

// ErrTimedOut is what the handler of Serve returns if it didn't start on a
// request before its deadline. Send returns it if the listener rejected the
// request for that reason, or didn't answer at all, for example because it
// was stopped.
var ErrTimedOut = errors.New("lazygit didn't take the request in time")

// How long Serve waits for a request after a sender connected. The requests
// are served one at a time, so a sender that doesn't send its request would
// keep the others waiting.
const requestTimeout = 5 * time.Second

// How long Send gives the listener to start on a request
const acceptTimeout = 5 * time.Second

// How long Send waits for the answer after the deadline of a request. The
// listener may have started on the request just before, and have more to do
// before it answers, such as switching to another repo.
const answerGracePeriod = 5 * time.Second

// Listen listens for requests at the socket at path. If a socket is there
// already, but nothing answers at it, a lazygit that didn't quit cleanly left
// it behind; Listen replaces it. Closing the listener removes the socket.
func Listen(path string) (net.Listener, error) {
	listener, err := net.Listen("unix", path)
	if err != nil && isStaleSocket(path) && os.Remove(path) == nil {
		listener, err = net.Listen("unix", path)
	}
	return listener, err
}

// isStaleSocket returns whether the file at path is a socket that nothing
// answers at
func isStaleSocket(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		return false
	}

	conn, err := net.Dial("unix", path)
	if err != nil {
		return true
	}
	conn.Close()
	return false
}

// Serve accepts the requests that come in at listener, one at a time, until
// the listener is closed. It calls handle for each one, and answers the
// sender with the error that handle returns: nil if it accepted the request,
// or one that says why it rejected it.
func Serve(listener net.Listener, handle func(Request) error) {
	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			// Most likely we ran out of file descriptors; give the others time to
			// close some
			time.Sleep(100 * time.Millisecond)
			continue
		}
		serveConnection(conn, handle)
	}
}

func serveConnection(conn net.Conn, handle func(Request) error) {
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(requestTimeout))
	var request Request
	if err := json.NewDecoder(conn).Decode(&request); err != nil {
		answer(conn, response{Error: fmt.Sprintf("invalid request: %v", err)})
		return
	}

	err := handle(request)
	switch {
	case errors.Is(err, ErrQuitting):
	case errors.Is(err, ErrTimedOut):
		answer(conn, response{TimedOut: true})
	case err != nil:
		answer(conn, response{Error: err.Error()})
	default:
		answer(conn, response{})
	}
}

func answer(conn net.Conn, response response) {
	_ = conn.SetWriteDeadline(time.Now().Add(requestTimeout))
	_ = json.NewEncoder(conn).Encode(response)
}

// Send sends request to the lazygit that listens at the socket at path, and
// waits until it has accepted or rejected it. If it rejected it, the error
// says why. If no lazygit listens there, or if it quit before it accepted the
// request, the error wraps ErrNotListening. If it doesn't start on the request
// within acceptTimeout, the error is ErrTimedOut.
func Send(path string, request Request) error {
	return send(path, request, acceptTimeout, answerGracePeriod)
}

func send(path string, request Request, acceptTimeout time.Duration, answerGracePeriod time.Duration) error {
	conn, err := net.Dial("unix", path)
	if err != nil {
		return fmt.Errorf("%w at %s: %w", ErrNotListening, path, err)
	}
	defer conn.Close()

	request.Deadline = time.Now().Add(acceptTimeout)
	_ = conn.SetDeadline(request.Deadline.Add(answerGracePeriod))
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return err
	}

	var response response
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return ErrTimedOut
		}
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w at %s any more", ErrNotListening, path)
		}
		return err
	}

	if response.TimedOut {
		return ErrTimedOut
	}
	if response.Error != "" {
		return errors.New(response.Error)
	}
	return nil
}
