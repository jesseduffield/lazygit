package shared

import (
	"fmt"
	"os"
	"time"

	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// These helpers let a test press keys (with PressWithoutWaitingForIdle) while
// lazygit is busy with a git command. HoldFetches, HoldCheckouts and
// HoldCommits make the command wait until the test calls
// ReleaseHeldGitCommands, so that it can't finish before the test has pressed
// its keys. Install them at the end of the setup, because they would hold the
// setup's own git commands too. HoldNextStatus holds a single git status
// instead (see PrepareToHoldStatus).
//
// A held command creates a file in .git to say that it is being held, and then
// waits until ReleaseHeldGitCommands creates another one.

const (
	releaseFile      = ".git/release-held-git-commands"
	fetchHeldFile    = ".git/fetch-held"
	checkoutHeldFile = ".git/checkout-held"
	commitHeldFile   = ".git/commit-held"

	holdNextStatusFile = ".git/hold-next-status"
	statusHeldFile     = ".git/status-held"
)

// Returns the part of a script that creates heldFile and then waits until
// ReleaseHeldGitCommands has been called. It gives up after half a minute, so
// that a test that fails before releasing the command doesn't hang.
func holdScript(heldFile string) string {
	return fmt.Sprintf(`touch %s
i=0
while [ ! -e %s ] && [ $i -lt 3000 ]; do
	sleep 0.01
	i=$((i+1))
done
`, heldFile, releaseFile)
}

// HoldFetches makes fetches from origin, including the ones that pulls make,
// wait until ReleaseHeldGitCommands is called. They are held after they have
// decided what to fetch.
func HoldFetches(shell *Shell) {
	shell.CreateFile(".git/held-upload-pack",
		"#!/bin/sh\n"+holdScript(fetchHeldFile)+"exec git upload-pack \"$@\"\n")
	shell.MakeExecutable(".git/held-upload-pack")
	shell.SetConfig("remote.origin.uploadpack", ".git/held-upload-pack")
}

// HoldCheckouts makes checkouts wait until ReleaseHeldGitCommands is called.
// They are held after they have updated HEAD, the index, and the files, but
// before the git command has finished.
func HoldCheckouts(shell *Shell) {
	shell.CreateFile(".git/hooks/post-checkout", "#!/bin/sh\n"+holdScript(checkoutHeldFile))
	shell.MakeExecutable(".git/hooks/post-checkout")
}

// HoldCommits makes the git commands that make commits, such as revert, wait
// until ReleaseHeldGitCommands is called. They are held after they have made
// the commit, but before the git command has finished.
func HoldCommits(shell *Shell) {
	shell.CreateFile(".git/hooks/post-commit", "#!/bin/sh\n"+holdScript(commitHeldFile))
	shell.MakeExecutable(".git/hooks/post-commit")
}

// PrepareToHoldStatus lets HoldNextStatus hold a git status. Git asks the
// fsmonitor hook which files have changed after it has read the index, so a
// held status reports the index as it was when the status started, even if a
// command that runs meanwhile changes it. The hook holds only a git status, not
// the other commands that ask it, such as checkout. It tells them apart by the
// command line of its parent process, so this doesn't work on Windows. It reads
// the command line from /proc if there is one, because minimal Linux systems,
// such as the build roots of Linux distributions, often don't have ps. It uses
// ps on systems without /proc, such as macOS.
func PrepareToHoldStatus(shell *Shell) {
	shell.CreateFile(".git/hold-status", fmt.Sprintf(`#!/bin/sh
if [ -r /proc/$PPID/cmdline ]; then
	parent=$(tr '\0' ' ' </proc/$PPID/cmdline)
else
	parent=$(ps -o args= -p $PPID)
fi
case "$parent" in
*" status "*)
	if mv %s %s.claimed 2>/dev/null; then
%s	fi
	;;
esac
# Let git find the changed files itself
exit 1
`, holdNextStatusFile, holdNextStatusFile, holdScript(statusHeldFile)))
	shell.MakeExecutable(".git/hold-status")
	shell.SetConfig("core.fsmonitor", ".git/hold-status")
}

// HoldNextStatus makes the next git status wait until ReleaseHeldGitCommands
// is called. The setup must have called PrepareToHoldStatus.
func HoldNextStatus(t *TestDriver) {
	t.Shell().CreateFile(holdNextStatusFile, "")
}

// WaitUntilStatusIsHeld waits until a git status that HoldNextStatus holds has
// read the index.
func WaitUntilStatusIsHeld(t *TestDriver) {
	waitUntilFileExists(t, statusHeldFile)
}

// WaitUntilFetchIsHeld waits until a fetch that HoldFetches holds has started.
func WaitUntilFetchIsHeld(t *TestDriver) {
	waitUntilFileExists(t, fetchHeldFile)
}

// WaitUntilCheckoutIsHeld waits until a checkout that HoldCheckouts holds has
// updated HEAD.
func WaitUntilCheckoutIsHeld(t *TestDriver) {
	waitUntilFileExists(t, checkoutHeldFile)
}

// WaitUntilCommitIsHeld waits until a command that HoldCommits holds has made
// its commit.
func WaitUntilCommitIsHeld(t *TestDriver) {
	waitUntilFileExists(t, commitHeldFile)
}

// ReleaseHeldGitCommands lets the commands that HoldFetches, HoldCheckouts,
// HoldCommits and HoldNextStatus hold go on, and waits until lazygit is idle.
func ReleaseHeldGitCommands(t *TestDriver) {
	t.Shell().CreateFile(releaseFile, "")
	t.WaitUntilIdle()
}

func waitUntilFileExists(t *TestDriver, path string) {
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fail("Timed out waiting for " + path)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
