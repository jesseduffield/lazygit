package git_commands

import (
	"sync"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/sasha-s/go-deadlock"
)

// commitStream is a git log whose commits can be read while git is still
// outputting the rest. Every stream must be read to its end or stopped;
// otherwise git waits for a reader forever.
//
// Git outputs a million commits within seconds, so handing them over one at a
// time would mean a million wake-ups of the reader. Instead, the commits pile
// up in pending, and the reader takes all that are there at once.
type commitStream struct {
	mutex deadlock.Mutex
	// The commits that git output and that nobody took yet
	pending []*models.Commit
	// The error that the log ended with. Read it only after done is closed.
	err error

	// Signaled when commits are added to pending, for a reader that waits
	added chan struct{}
	// Signaled when the reader takes commits, for a writer that waits because
	// too many are pending
	taken chan struct{}
	// Closed when git has output all commits
	done chan struct{}

	stopCh   chan struct{}
	stopOnce sync.Once
}

// git can run ahead of the reader by this many commits
const maxPendingCommits = 50_000

// startCommitStream starts the git log of opts. For a divergence log, it
// outputs the remote commits first, and then the local ones; that's the order
// in which the divergence view shows them. A divergence log can't be continued
// with opts.Skip.
func (self *CommitLoader) startCommitStream(opts CommitLogOptions) *commitStream {
	stream := &commitStream{
		added:  make(chan struct{}, 1),
		taken:  make(chan struct{}, 1),
		done:   make(chan struct{}),
		stopCh: make(chan struct{}),
	}
	cmdObjs := []*oscommands.CmdObj{self.getLogCmd(opts)}
	if opts.RefToShowDivergenceFrom != "" {
		cmdObjs = []*oscommands.CmdObj{self.getLogCmd(opts, "--right-only"), self.getLogCmd(opts, "--left-only")}
	}

	go utils.Safe(func() {
		defer close(stream.done)
		for _, cmdObj := range cmdObjs {
			stream.err = self.streamLog(cmdObj, opts, stream.stopCh, stream.add)
			if stream.err != nil || isClosed(stream.stopCh) {
				return
			}
		}
	})

	return stream
}

// StreamCommits runs the git log of opts, and calls onCommit for each commit as
// soon as git outputs it, until onCommit returns true. The commits have the
// statuses that LoadCommitLog gives them. Closing stop terminates git, also
// before it has output anything, and the rev-lists for the statuses. It can't
// show a divergence.
func (self *CommitLoader) StreamCommits(opts CommitLogOptions, stop <-chan struct{}, onCommit func(*models.Commit) bool) error {
	if opts.OtherRefs.namesRefs() {
		refTargets, err := self.getRefTargets()
		if err != nil {
			return err
		}
		opts.refNames = refTargets.refNames(opts.OtherRefs)
	}

	// Find out the statuses while git log starts, which may take a while too
	var unmergedHashes, unpushedHashes *set.Set[string]
	statusesKnown := make(chan struct{})
	go utils.Safe(func() {
		defer close(statusesKnown)

		var mainBranches []string
		if opts.MainBranches != nil {
			mainBranches = opts.MainBranches.Get()
		}
		wg := sync.WaitGroup{}
		wg.Go(utils.SafeFunc(func() {
			unmergedHashes = self.getUnmergedHashes(opts, mainBranches, stop)
		}))
		unpushedHashes = self.getUnpushedHashes(opts, mainBranches, stop)
		wg.Wait()
	})

	return self.streamLog(self.getLogCmd(opts), opts, stop, func(commit *models.Commit) bool {
		<-statusesKnown
		commit.Status = commitStatus(commit.Hash(), unpushedHashes, unmergedHashes)
		return onCommit(commit)
	})
}

// streamLog runs cmdObj, a git log that getLogCmd made for opts, and calls
// onCommit for each commit as soon as git outputs it, until onCommit returns
// true. Closing stop terminates git, also before it has output anything.
func (self *CommitLoader) streamLog(cmdObj *oscommands.CmdObj, opts CommitLogOptions, stop <-chan struct{}, onCommit func(*models.Commit) bool) error {
	showDivergence := opts.RefToShowDivergenceFrom != ""
	return streamCommits(cmdObj.TerminateWhenClosed(stop), opts.FilterPath, opts.FilterLines != nil, func(line string) (*models.Commit, bool) {
		return self.extractCommitFromLine(opts.HashPool, line, showDivergence), false
	}, onCommit)
}

// add adds a commit that git output. It returns whether git is to stop.
func (self *commitStream) add(commit *models.Commit) bool {
	self.mutex.Lock()
	self.pending = append(self.pending, commit)
	full := len(self.pending) >= maxPendingCommits
	self.mutex.Unlock()

	signal(self.added)
	if full {
		select {
		case <-self.taken:
		case <-self.stopCh:
		}
	}
	return isClosed(self.stopCh)
}

// take takes up to n of the pending commits, or all of them if n is negative
func (self *commitStream) take(n int) []*models.Commit {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if n < 0 || n > len(self.pending) {
		n = len(self.pending)
	}
	result := self.pending[:n:n]
	self.pending = self.pending[n:]
	if len(self.pending) == 0 {
		self.pending = nil
	}
	signal(self.taken)
	return result
}

func (self *commitStream) pendingCount() int {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	return len(self.pending)
}

// waitForCommits waits until at least n commits are pending, git has output all
// commits, or stop is closed. It returns false if stop was closed.
func (self *commitStream) waitForCommits(n int, stop <-chan struct{}) bool {
	for self.pendingCount() < n && !isClosed(self.done) {
		select {
		case <-self.added:
		case <-self.done:
		case <-stop:
			return false
		}
	}
	return true
}

// read returns the next n commits. If the log ends before, it returns fewer,
// and more is false.
func (self *commitStream) read(n int) (commits []*models.Commit, more bool, err error) {
	for len(commits) < n {
		// git can't get more than maxPendingCommits ahead of us
		self.waitForCommits(min(n-len(commits), maxPendingCommits), nil)
		batch := self.take(n - len(commits))
		if len(batch) == 0 {
			return commits, false, self.err
		}
		commits = append(commits, batch...)
	}
	return commits, true, nil
}

// next returns the next commit, or nil if the log has ended
func (self *commitStream) next(stop <-chan struct{}) (*models.Commit, batchStatus, error) {
	if !self.waitForCommits(1, stop) {
		return nil, batchStopped, nil
	}
	if commits := self.take(1); len(commits) > 0 {
		return commits[0], batchMore, nil
	}
	return nil, batchLast, self.err
}

type batchStatus int

const (
	// There may be more commits after the batch
	batchMore batchStatus = iota
	// The batch has the last commits of the log
	batchLast
	// The caller asked to stop; there is no batch
	batchStopped
)

// readBatch waits for the next commit, and returns it together with all
// commits that git outputs until interval has passed
func (self *commitStream) readBatch(interval time.Duration, stop <-chan struct{}) ([]*models.Commit, batchStatus, error) {
	if !self.waitForCommits(1, stop) {
		return nil, batchStopped, nil
	}

	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-self.done:
	case <-stop:
		return nil, batchStopped, nil
	}

	commits := self.take(-1)
	if isClosed(self.done) && self.pendingCount() == 0 {
		return commits, batchLast, self.err
	}
	return commits, batchMore, nil
}

// stop makes git stop outputting commits
func (self *commitStream) stop() {
	self.stopOnce.Do(func() { close(self.stopCh) })
}

// signal wakes whoever waits on ch, if anybody does, without waiting itself
func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
