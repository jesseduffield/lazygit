//go:build !windows

package cleanup

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The test runs this as a process of its own, which a signal can terminate
const (
	helperProcessEnvVar = "LAZYGIT_CLEANUP_HELPER_PROCESS"
	// Set if the helper process is to stop handling SIGINT, as lazygit does
	// once its UI has started
	stopHandlingInterruptsEnvVar = "LAZYGIT_CLEANUP_STOP_HANDLING_INTERRUPTS"
)

func TestMain(m *testing.M) {
	if dir := os.Getenv(helperProcessEnvVar); dir != "" {
		runHelperProcess(dir, os.Getenv(stopHandlingInterruptsEnvVar) != "")
		return
	}
	os.Exit(m.Run())
}

// runHelperProcess registers cleanups that remove two files in dir, says that
// it is ready, and waits for a signal
func runHelperProcess(dir string, stopHandlingInterrupts bool) {
	order := []string{}
	for _, name := range []string{"first", "second"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			panic(err)
		}
		OnTermination(func() {
			order = append(order, name)
			_ = os.WriteFile(filepath.Join(dir, "order"), []byte(strings.Join(order, " ")), 0o644)
			_ = os.Remove(path)
		})
	}
	HandleTerminationSignals()
	if stopHandlingInterrupts {
		StopHandlingInterrupts()
	}
	os.Stdout.WriteString("ready\n")
	select {}
}

// startHelperProcess starts runHelperProcess with dir, and waits until it is
// ready
func startHelperProcess(t *testing.T, dir string, stopHandlingInterrupts bool) *exec.Cmd {
	t.Helper()

	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helperProcessEnvVar+"="+dir)
	if stopHandlingInterrupts {
		cmd.Env = append(cmd.Env, stopHandlingInterruptsEnvVar+"=1")
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	return cmd
}

// assertTerminatedBy asserts that sig terminated the process of cmd
func assertTerminatedBy(t *testing.T, cmd *exec.Cmd, sig syscall.Signal) {
	t.Helper()

	var exitErr *exec.ExitError
	if assert.True(t, errors.As(cmd.Wait(), &exitErr)) {
		status := exitErr.Sys().(syscall.WaitStatus)
		assert.True(t, status.Signaled())
		assert.Equal(t, sig, status.Signal())
	}
}

func TestCleanupOnTermination(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			dir := t.TempDir()
			cmd := startHelperProcess(t, dir, false)

			assert.NoError(t, cmd.Process.Signal(sig))

			assertTerminatedBy(t, cmd, sig)
			assert.NoFileExists(t, filepath.Join(dir, "first"))
			assert.NoFileExists(t, filepath.Join(dir, "second"))
			order, err := os.ReadFile(filepath.Join(dir, "order"))
			assert.NoError(t, err)
			assert.Equal(t, "second first", string(order))
		})
	}
}

func TestNoCleanupOnInterruptAfterStopHandlingInterrupts(t *testing.T) {
	dir := t.TempDir()
	cmd := startHelperProcess(t, dir, true)

	assert.NoError(t, cmd.Process.Signal(syscall.SIGINT))

	// Nothing handles SIGINT in the helper process any more
	assertTerminatedBy(t, cmd, syscall.SIGINT)
	assert.FileExists(t, filepath.Join(dir, "first"))
	assert.FileExists(t, filepath.Join(dir, "second"))
}
