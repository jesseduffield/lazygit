package ipc

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// socketPath returns the path of a socket in a new temporary directory. It
// doesn't use t.TempDir, because the path of a socket can only be about 100
// bytes long, and t.TempDir's paths contain the name of the test.
func socketPath(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "lg")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return filepath.Join(dir, "socket")
}

// serve listens at path, and serves the requests that come in with handle
// until the test ends
func serve(t *testing.T, path string, handle func(Request) error) net.Listener {
	t.Helper()

	listener, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	go Serve(listener, handle)
	t.Cleanup(func() { listener.Close() })
	return listener
}

// sendRaw sends request to the lazygit that listens at path as it is, and
// returns the connection to read the answer from
func sendRaw(t *testing.T, path string, request string) net.Conn {
	t.Helper()

	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if _, err := conn.Write([]byte(request)); err != nil {
		t.Fatal(err)
	}
	return conn
}

var blameRequest = Request{Blame: &BlameRequest{Path: "/repo/file.txt", Line: 12}}

func TestSendAcceptedRequest(t *testing.T) {
	path := socketPath(t)
	received := make(chan Request, 1)
	serve(t, path, func(request Request) error {
		received <- request
		return nil
	})

	sent := time.Now()
	assert.NoError(t, Send(path, blameRequest))
	request := <-received
	assert.Equal(t, blameRequest.Blame, request.Blame)
	assert.WithinRange(t, request.Deadline, sent, time.Now().Add(acceptTimeout))
}

func TestSendFilterRequestForLines(t *testing.T) {
	path := socketPath(t)
	received := make(chan Request, 1)
	serve(t, path, func(request Request) error {
		received <- request
		return nil
	})

	filterRequest := Request{Filter: &FilterRequest{Path: "/repo/file.txt", Lines: &LineRange{Start: 13, End: 27}}}
	assert.NoError(t, Send(path, filterRequest))
	request := <-received
	assert.Equal(t, filterRequest.Filter, request.Filter)
}

func TestSendRejectedRequest(t *testing.T) {
	path := socketPath(t)
	serve(t, path, func(Request) error {
		return errors.New("A popup is open")
	})

	err := Send(path, blameRequest)
	assert.EqualError(t, err, "A popup is open")
	assert.NotErrorIs(t, err, ErrNotListening)
}

func TestSendWhileQuitting(t *testing.T) {
	path := socketPath(t)
	serve(t, path, func(Request) error {
		return ErrQuitting
	})

	assert.ErrorIs(t, Send(path, blameRequest), ErrNotListening)
}

func TestSendRequestThatListenerDidntTakeInTime(t *testing.T) {
	path := socketPath(t)
	serve(t, path, func(Request) error {
		return ErrTimedOut
	})

	assert.Equal(t, ErrTimedOut, Send(path, blameRequest))
}

func TestSendRequestThatListenerDoesntAnswer(t *testing.T) {
	path := socketPath(t)
	// Like a lazygit that was stopped: the system accepts the connection, but
	// nobody reads the request
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	assert.Equal(t, ErrTimedOut, send(path, blameRequest, 10*time.Millisecond, 10*time.Millisecond))
}

func TestSendRequestsOneAfterTheOther(t *testing.T) {
	path := socketPath(t)
	var count atomic.Int32
	serve(t, path, func(Request) error {
		count.Add(1)
		return nil
	})

	assert.NoError(t, Send(path, blameRequest))
	assert.NoError(t, Send(path, blameRequest))
	assert.Equal(t, int32(2), count.Load())
}

func TestSendUnknownRequest(t *testing.T) {
	path := socketPath(t)
	received := make(chan Request, 1)
	serve(t, path, func(request Request) error {
		received <- request
		return errors.New("unknown request")
	})

	conn := sendRaw(t, path, `{"newRequest":{"what":"ever"}}`+"\n")

	assert.Equal(t, Request{}, <-received)
	answer := make([]byte, 100)
	n, _ := conn.Read(answer)
	assert.Equal(t, `{"error":"unknown request"}`+"\n", string(answer[:n]))
}

func TestSendInvalidRequest(t *testing.T) {
	path := socketPath(t)
	serve(t, path, func(Request) error {
		t.Error("an invalid request was handled")
		return nil
	})

	conn := sendRaw(t, path, "blame file.txt\n")

	answer := make([]byte, 100)
	n, _ := conn.Read(answer)
	assert.Contains(t, string(answer[:n]), `{"error":"invalid request: `)
}

func TestSendWithoutListener(t *testing.T) {
	path := socketPath(t)

	assert.ErrorIs(t, Send(path, blameRequest), ErrNotListening)
}

func TestCloseRemovesSocket(t *testing.T) {
	path := socketPath(t)
	listener := serve(t, path, func(Request) error { return nil })

	listener.Close()

	assert.NoFileExists(t, path)
	assert.ErrorIs(t, Send(path, blameRequest), ErrNotListening)
}

func TestListenReplacesStaleSocket(t *testing.T) {
	path := socketPath(t)
	listener, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	// Like a lazygit that didn't quit cleanly
	listener.(*net.UnixListener).SetUnlinkOnClose(false)
	listener.Close()
	assert.FileExists(t, path)
	assert.ErrorIs(t, Send(path, blameRequest), ErrNotListening)

	serve(t, path, func(Request) error { return nil })

	assert.NoError(t, Send(path, blameRequest))
}

func TestListenWhereAnotherLazygitListens(t *testing.T) {
	path := socketPath(t)
	serve(t, path, func(Request) error { return nil })

	_, err := Listen(path)

	assert.Error(t, err)
	assert.NoError(t, Send(path, blameRequest))
}

func TestListenDoesntReplaceOtherFiles(t *testing.T) {
	path := socketPath(t)
	if err := os.WriteFile(path, []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Listen(path)

	assert.Error(t, err)
	content, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "content", string(content))
}
