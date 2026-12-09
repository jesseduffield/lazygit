package helpers

import (
	"errors"
	"slices"
	"sync"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/sasha-s/go-deadlock"
)

// backgroundCommitLoad keeps track of the load of more commits for the commits
// panel that goes on in the background
type backgroundCommitLoad struct {
	mutex deadlock.Mutex
	// Stops the load that goes on; nil if none does
	stop func()
	// The number of the load in commitLoads whose commits the load that goes
	// on continues
	continued int64
}

// stoppable is what backgroundCommitLoad needs of the continuation of a log
type stoppable interface {
	Stop()
}

// start makes the load of more commits that more does the one that goes on,
// and stops the one that went on before, if there was one. load is the number
// of the load whose commits more continues. start returns the channel that is
// closed when more is to stop, and the function that closes it. If the load
// that goes on continues a load that started after load, start stops more
// instead, and returns false.
func (self *backgroundCommitLoad) start(load int64, more stoppable) (<-chan struct{}, func(), bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.stop != nil {
		if self.continued > load {
			more.Stop()
			return nil, nil, false
		}
		self.stop()
	}

	stopCh := make(chan struct{})
	self.stop = sync.OnceFunc(func() { close(stopCh) })
	self.continued = load
	return stopCh, self.stop, true
}

// cancel stops the load that goes on, if there is one, unless it continues a
// load that started after the one with the given number
func (self *backgroundCommitLoad) cancel(load int64) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.stop != nil && self.continued < load {
		self.stop()
		self.stop = nil
	}
}

// loadMoreCommitsInBackground loads the commits that more continues commitLog
// with, and appends them to the commits panel batch by batch. It stops when a
// refresh replaces the commits of commitLog, or the user switches to another
// repo. load is the number of the load in commitLoads that loaded commitLog.
// If the load in the background continues a load that started later,
// loadMoreCommitsInBackground stops more and does nothing else.
func (self *RefreshHelper) loadMoreCommitsInBackground(
	load int64, commitLog *git_commands.CommitLog, more *git_commands.CommitLogContinuation, env refreshEnv,
) {
	stopCh, stop, ok := self.commitsLoad.start(load, more)
	if !ok {
		return
	}

	// Loading more mustn't keep the user from switching repos. If the refresh
	// collects its UI updates to apply them all at once, it still applies
	// those of the first batches along with them, after its own.
	env.background = true

	self.c.OnWorkerBackground(func(gocui.Task) error {
		shown := commitLog
		err := more.Continue(stopCh, func(extended *git_commands.CommitLog) {
			if self.c.State().GetRepoGeneration() != env.generation {
				stop()
				return
			}

			previous := shown
			shown = extended
			self.onUIThreadUnlessRepoChanged(env, func() {
				if self.c.Model().CommitLog != previous {
					// A refresh replaced the commits
					stop()
					return
				}
				self.appendLoadedCommits(previous, extended)
			})
		})
		if errors.Is(err, git_commands.ErrCommitLogChanged) {
			self.onUIThreadUnlessRepoChanged(env, func() {
				if self.c.Model().CommitLog == shown {
					// Load the commits afresh
					self.c.Model().CommitLog = nil
					self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMITS}})
				}
			})
		} else if err != nil {
			self.c.Log.Errorf("Error loading more commits: %v", err)
		}
		return nil
	})
}

// appendLoadedCommits adds the commits of extended that previous doesn't have
// to the commits panel, which shows the commits of previous. It must run on
// the UI thread.
func (self *RefreshHelper) appendLoadedCommits(previous *git_commands.CommitLog, extended *git_commands.CommitLog) {
	model := self.c.Model()
	// The rebase todos come before the commits of the log
	todoCount := len(model.Commits) - previous.CommitCount()
	if todoCount == 0 {
		model.Commits = extended.Commits()
	} else {
		model.Commits = slices.Concat(model.Commits[:todoCount], extended.Commits())
	}
	model.CommitLog = extended
	newCommits := extended.Commits()[previous.CommitCount():]
	self.RefreshAuthors(newCommits)

	context := self.c.Contexts().LocalCommits
	context.HandleRender()
	self.c.AfterLayout(func() error {
		self.searchHelper.ReApplySearch(context)
		return nil
	})
	if self.pendingCommitSelection.selectArrived(context, model.Commits, newCommits) {
		self.c.PostRefreshUpdate(context)
	}
}
