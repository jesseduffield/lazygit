package helpers

import (
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/hosting_service"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeconflicts"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
)

type RefreshHelper struct {
	c                    *HelperCommon
	refsHelper           *RefsHelper
	mergeAndRebaseHelper *MergeAndRebaseHelper
	mergeConflictsHelper *MergeConflictsHelper
	worktreeHelper       *WorktreeHelper
	searchHelper         *SearchHelper
	commitGraphHelper    *CommitGraphHelper
	handPickedRefsHelper *HandPickedRefsHelper

	// The commits panel. The sequence of its loads includes those of only the
	// commits of a rebase.
	localCommits *commitList
	// The sub-commits panel. Opening the panel loads its commits outside of a
	// refresh.
	subCommits *commitList

	// Tracks repos for which the user has dismissed the "select base GitHub remote"
	// prompt, to avoid re-prompting on every subsequent refresh within the same session.
	// Keyed by repo path so that switching to a different repo while lazygit is running
	// still triggers the prompt there.
	githubBaseRemotePromptDismissed map[string]bool

	// Last observed refs+HEAD fingerprint, used by the background poller to
	// decide whether a real refresh is needed. Written at the end of every
	// refresh that re-read refs/commits, read by the poller.
	refsSnapshotMutex deadlock.Mutex
	refsSnapshot      string

	// Keeps concurrent branch loads from clobbering each other out of order. A
	// branch load takes its number on the worker.
	branchLoads loadSequence
	// The same for the loads of the reflog
	reflogLoads loadSequence
	// The same for the loads of the files and the submodules
	fileLoads loadSequence
	// fileRefreshToken is a monotonically increasing token used to cancel
	// stale file refreshes in SVN repos. Each staging operation (press,
	// toggleStagedAll) calls NextFilesRefreshToken() to get a new value and
	// passes it via RefreshOptions.FilesRefreshToken. When a file refresh's
	// UI-thread bounce is about to write Model().Files, it compares the token
	// it was issued against the current value: a mismatch means a newer staging
	// operation has superseded this one, so the bounce is dropped.
	//
	// A value of 0 means "no staging operation in flight " -- background timer
	// refreshes (token=0) apply normally when no staging is active.
	filesRefreshToken atomic.Int64
	// The same for the loads of the stash entries
	stashLoads loadSequence
	// The same for the loads of the files of a commit
	commitFileLoads loadSequence
	// The same for the loads of the remotes and their branches
	remoteLoads loadSequence
	// The same for the loads of the tags and the worktrees. They have no inputs
	// to capture, so they take their numbers when the refresh dispatches them.
	tagLoads      loadSequence
	worktreeLoads loadSequence
	// The same for the status panel and the pull requests, whose loads take
	// their numbers when they start
	statusLoads      loadSequence
	pullRequestLoads loadSequence
}

func NewRefreshHelper(
	c *HelperCommon,
	refsHelper *RefsHelper,
	mergeAndRebaseHelper *MergeAndRebaseHelper,
	mergeConflictsHelper *MergeConflictsHelper,
	worktreeHelper *WorktreeHelper,
	searchHelper *SearchHelper,
	commitGraphHelper *CommitGraphHelper,
	handPickedRefsHelper *HandPickedRefsHelper,
) *RefreshHelper {
	return &RefreshHelper{
		c:                    c,
		refsHelper:           refsHelper,
		mergeAndRebaseHelper: mergeAndRebaseHelper,
		mergeConflictsHelper: mergeConflictsHelper,
		worktreeHelper:       worktreeHelper,
		searchHelper:         searchHelper,
		commitGraphHelper:    commitGraphHelper,
		handPickedRefsHelper: handPickedRefsHelper,
		localCommits:         newCommitList(c, commitsPanel{c}),
		subCommits:           newCommitList(c, subCommitsPanel{c}),
	}
}

// commitListFor returns the commitList of list, which is the commits panel or
// the sub-commits panel
func (self *RefreshHelper) commitListFor(list types.Context) *commitList {
	if list.GetKey() == self.c.Contexts().SubCommits.GetKey() {
		return self.subCommits
	}
	return self.localCommits
}

// HasMoreToLoad returns whether more items of the list of context are still to
// come. Only the commits panel and the sub-commits panel load their items in
// the background. It must be called on the UI thread.
func (self *RefreshHelper) HasMoreToLoad(context types.Context) bool {
	switch context.GetKey() {
	case self.c.Contexts().LocalCommits.GetKey():
		return self.localCommits.hasMoreToLoad()
	case self.c.Contexts().SubCommits.GetKey():
		return self.subCommits.hasMoreToLoad()
	default:
		return false
	}
}

func (self *RefreshHelper) Refresh(options types.RefreshOptions) {
	self.performRefresh(options, false, false)
}

// RefreshBlockingInput is Refresh for handlers whose next keypress may depend
// on the state the refresh produces. See IGuiCommon.RefreshBlockingInput.
func (self *RefreshHelper) RefreshBlockingInput(options types.RefreshOptions) {
	self.performRefresh(options, false, true)
}

// RefreshFromWorker is Refresh for callers already running on a worker
// goroutine (e.g. inside a WithWaitingStatus handler) rather than the UI
// thread. See IGuiCommon.RefreshFromWorker.
func (self *RefreshHelper) RefreshFromWorker(options types.RefreshOptions) {
	self.performRefresh(options, true, false)
}

// NextFilesRefreshToken atomically increments and returns the files refresh
// token. Called by file-staging operations in SVN repos to supersede any
// in-flight file refresh: a refresh whose token doesn't match the current
// value is dropped before writing Model().Files.
func (self *RefreshHelper) NextFilesRefreshToken() int64 {
	return self.filesRefreshToken.Add(1)
}

// ResetFilesRefreshToken sets the token back to 0 so that subsequent background
// timer refreshes (token=0) apply normally, but only if the token still equals
// `token`; otherwise a newer staging operation has superseded this one.
func (self *RefreshHelper) ResetFilesRefreshToken(token int64) {
	self.filesRefreshToken.CompareAndSwap(token, 0)
}

type refreshEnv struct {
	// Whether everything this refresh dispatches uses the background task
	// variants, which don't count towards lazygit being busy — so the refresh
	// doesn't block switching repos. Set for refreshes initiated by a
	// background routine, and for foreground ones that opted in via
	// RefreshOptions.DontBlockRepoSwitch.
	background bool

	// Whether the refresh was initiated by an unattended background routine
	// (RefreshOptions.Background) rather than by user activity. The files
	// refresh uses this to decide whether git may take optional locks and
	// persist its refreshed stat cache.
	backgroundRoutine bool

	// Whether the views this refresh updates must keep the scroll position they
	// have. Focusing a list scrolls its selection into view, which is what a
	// user action should do — but a refresh that no user action is behind must
	// leave the viewport wherever the user last scrolled it to. That's the case
	// for the unattended background routines, and for the refreshes that merely
	// reload state (see RefreshOptions.DontBlockRepoSwitch).
	keepScrollPosition bool

	// Whether refreshing a side context should leave the main view unchanged.
	skipMainViewUpdate bool

	// the repo generation captured when the refresh started
	generation int

	// the git command instance captured when the refresh started. The refresh
	// workers run their git commands through this rather than reading the live
	// instance: a repo switch mid-refresh replaces the live instance (and the
	// process cwd), while this one keeps addressing the repo the refresh was
	// started for (its commands are pinned to that repo's directory).
	git *commands.GitCommand

	// When non-nil, each scope's UI-thread bounce is collected here instead of
	// being dispatched as it's produced, so they can all be applied in a single
	// frame once the whole refresh is done (see RefreshOptions.BatchUIUpdates).
	// Held by pointer so the copies of env that flow through the scope functions
	// all share the one batch.
	batch *refreshBounceBatch

	// filesRefreshToken carries the token from RefreshOptions.FilesRefreshToken.
	// See RefreshHelper.filesRefreshToken for the cancellation protocol.
	filesRefreshToken int64
}

// focusOpts returns the options for re-rendering the views this refresh updates.
func (env refreshEnv) focusOpts() types.OnFocusOpts {
	return types.OnFocusOpts{
		KeepScrollPosition: env.keepScrollPosition,
		SkipMainViewUpdate: env.skipMainViewUpdate,
	}
}

// refreshBounceBatch collects the UI-thread bounces of a batched refresh so they
// can be applied together in one frame rather than one scope at a time. The
// scopes run on separate worker goroutines and add concurrently, hence the
// mutex. Once the refresh starts flushing it closes the batch, so that any
// bounces enqueued afterwards — the nested ones a flushed bounce produces in
// turn, e.g. scrolling the selection into view — are dispatched immediately as
// ordinary follow-ups instead of being collected into a batch that nothing
// will drain.
type refreshBounceBatch struct {
	mutex  deadlock.Mutex
	funcs  []func()
	closed bool
}

// add collects f and returns true. Once the batch is closed it collects nothing
// and returns false, telling the caller to dispatch f immediately instead.
func (self *refreshBounceBatch) add(f func()) bool {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.closed {
		return false
	}
	self.funcs = append(self.funcs, f)
	return true
}

// close marks the batch flushed and returns everything collected so far.
func (self *refreshBounceBatch) close() []func() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.closed = true
	return self.funcs
}

func (self *RefreshHelper) performRefresh(options types.RefreshOptions, calledFromWorker bool, blockInput bool) {
	startTime := time.Now()

	// A refresh from a worker blocks that worker until it's done; one from the
	// UI thread returns immediately and finishes in the background.
	syncOrAsync := "async"
	if calledFromWorker {
		syncOrAsync = "sync"
	}
	if options.Scope == nil {
		self.c.Log.Infof("refreshing all scopes (%s)", syncOrAsync)
	} else {
		self.c.Log.Infof(
			"refreshing the following scopes (%s): %s",
			syncOrAsync,
			strings.Join(getScopeNames(options.Scope), ","),
		)
	}

	// Debug-only guard: every refresh must be issued from the entry point that
	// matches its goroutine — Refresh on the UI thread, RefreshFromWorker on a
	// worker. goid stays out of production control flow (debug only).
	if self.c.GetConfig().GetDebug() && self.c.GocuiGui().IsUIThread() == calledFromWorker {
		panic("Refresh called from a worker, or RefreshFromWorker called from the UI thread")
	}

	if options.Then != nil && options.DontBlockRepoSwitch {
		// Then is not generation-guarded, so if a switch crossed the refresh it
		// would run against the newly switched-to repo. A refresh carrying a
		// Then must keep blocking switches.
		panic("a refresh with a Then callback must not set DontBlockRepoSwitch")
	}

	// Capture the refresh's baseline once, here at the start: the repo
	// generation that every scope's bounce is guarded against, and the git
	// command instance the scopes run their commands through. The two are
	// captured together on the UI thread so that they can't straddle a repo
	// switch (which runs on the UI thread): pairing the old repo's instance
	// with the new repo's generation would let a refresh compute data from
	// the old repo and write it into the new repo's model unguarded. With a
	// consistent pair, a switch-crossing refresh keeps running its commands
	// against the repo it started in, and the generation guard drops its
	// writes.
	env := refreshEnv{
		background:         options.Background || options.DontBlockRepoSwitch,
		backgroundRoutine:  options.Background,
		keepScrollPosition: options.Background || options.DontBlockRepoSwitch,
		skipMainViewUpdate: options.SkipMainViewUpdate,
		filesRefreshToken: options.FilesRefreshToken,
	}
	if !self.captureOnUIThread(calledFromWorker, env.background, func() {
		env.generation = self.c.State().GetRepoGeneration()
		env.git = self.c.Git()
	}) {
		return
	}

	// If the repo or worktree was deleted, there's nothing we can show any
	// more, and every git command would fail.
	if path, missing := env.git.RepoPaths.MissingDir(); missing {
		self.c.OnUIThread(func() error {
			if self.c.State().GetRepoGeneration() != env.generation {
				// We have switched away from the deleted worktree
				return nil
			}

			return &types.ErrQuitWithMessage{
				Message: utils.ResolvePlaceholderString(
					self.c.Tr.RepoDirNoLongerExists, map[string]string{"path": path},
				),
			}
		})
		return
	}

	// A RefreshBlockingInput caller wants keyboard input withheld until the
	// refreshed state is in place (see IGuiCommon.RefreshBlockingInput). Begin
	// the block synchronously here in the calling handler, so that no keypress
	// can slip through before it; the finishing step ends it from a callback
	// queued behind the refresh's own updates (see waitAndFinalize). Demos
	// take the blocking inline path below and need none of this.
	blockInputUntilDone := blockInput && !self.c.InDemo()
	if blockInputUntilDone {
		self.c.GocuiGui().BeginBlockingEvents()
	}

	if options.BatchUIUpdates {
		env.batch = &refreshBounceBatch{}
	}

	var scopeSet *set.Set[types.RefreshableView]
	if len(options.Scope) == 0 {
		scopeSet = set.NewFromSlice([]types.RefreshableView{
			types.COMMITS,
			types.BRANCHES,
			types.FILES,
			types.STASH,
			types.REFLOG,
			types.TAGS,
			types.REMOTES,
			types.WORKTREES,
			types.STATUS,
			types.BISECT_INFO,
			types.PULL_REQUESTS,
		})
	} else {
		scopeSet = set.NewFromSlice(options.Scope)
	}

	// Expand co-refreshing scopes up front so downstream conditions can be
	// simple single-scope checks. The relationships are:
	//   - whenever the reflog or bisect info changes, commits and branches
	//     can change too (e.g. switching branches updates the reflog and
	//     can move HEAD), so refresh commits + branches alongside
	//   - submodules are refreshed as part of the files refresh
	//   - merge conflicts are part of what the files refresh produces
	//   - pull requests are fetched for the tracking branches against the
	//     remotes, so refresh both alongside to fetch against fresh data
	//   - commits and branches always go together: changing commits changes
	//     the branches' upstream/downstream counts, and changing branches
	//     (e.g. checking one out) changes the commits we show. This one comes
	//     last, so that it also covers the branches the rules above add.
	if scopeSet.Includes(types.REFLOG) || scopeSet.Includes(types.BISECT_INFO) {
		scopeSet.Add(types.COMMITS, types.BRANCHES)
	}
	if scopeSet.Includes(types.SUBMODULES) {
		scopeSet.Add(types.FILES)
	}
	if scopeSet.Includes(types.FILES) {
		scopeSet.Add(types.MERGE_CONFLICTS)
	}
	if scopeSet.Includes(types.PULL_REQUESTS) {
		scopeSet.Add(types.BRANCHES, types.REMOTES)
	}
	if scopeSet.Includes(types.COMMITS) || scopeSet.Includes(types.BRANCHES) {
		scopeSet.Add(types.COMMITS, types.BRANCHES)
	}

	// Capture the refs snapshot now, before we start reading git's state
	// below, rather than after. This is important to guard against the race
	// of git's state changing externally while (or right after) we are
	// refreshing; the risk is one potential extra refresh, but capturing the
	// snapshot at the end would risk missing one, which is worse.
	self.updateRefsSnapshotIfRelevant(scopeSet, env)

	wg := sync.WaitGroup{}
	refresh := func(name string, f func()) {
		wg.Add(1)
		// Each scope runs on its own goroutine, joined by the wg.Wait in
		// waitAndFinalize. They don't need to be registered as gocui tasks for
		// repo-switch safety: performRefresh always runs under a task that stays
		// busy until that wg.Wait returns — the calling worker's task when
		// called from a worker, or the waitAndFinalize worker task when called
		// from the UI thread (created before the triggering event's task ends,
		// so there's no gap) — and that task already covers the whole refresh.
		go utils.Safe(func() {
			t := time.Now()
			defer wg.Done()
			f()
			self.c.Log.Infof("refreshed %s in %s", name, time.Since(t))
		})
	}

	// The branches view shows worktrees against branches, so a branches render
	// that happens before the refreshed worktrees have landed in the model shows
	// stale ones, and rendering again once they land makes the view flicker.
	// Refresh the worktrees first, then, and let the branches refresh wait for
	// them: waitForWorktrees returns once the worktrees model write is queued,
	// so the branches write that follows is queued behind it and the view
	// renders once, with both.
	worktreesWg := sync.WaitGroup{}
	waitForWorktrees := func() { worktreesWg.Wait() }
	if scopeSet.Includes(types.WORKTREES) {
		worktreesWg.Add(1)
		worktreeLoad := self.worktreeLoads.start()
		refresh("worktrees", func() {
			defer worktreesWg.Done()
			self.refreshWorktrees(worktreeLoad, env, scopeSet.Includes(types.BRANCHES))
		})
	}

	branchesAndRemotesWg := sync.WaitGroup{}
	// The pull-request fetch (below) needs the just-loaded branches and
	// remotes. Their model writes are bounced onto the UI thread, so the
	// fetch worker can't read them back from the model without racing (and
	// would see the pre-refresh values); instead the branches and remotes
	// loads stash what they loaded here, and the wait on
	// branchesAndRemotesWg gives the fetch the happens-before to read them.
	var loadedBranches []*models.Branch
	var loadedRemotes []*models.Remote

	// The branches view also shows a pull request icon against a branch, and
	// those icons come from the remotes, so the branches refresh waits for the
	// remotes as well, for the same reason it waits for the worktrees. Only the
	// remotes themselves are waited for, not their branches, which are loaded
	// afterwards (see refreshRemotes). The remotes scope has to be started before
	// the branches scope for that wait to be safe. One of the early returns below
	// would otherwise leave the branches refresh waiting for a scope that never
	// started.
	remotesWg := sync.WaitGroup{}
	waitForRemotes := func() { remotesWg.Wait() }
	if scopeSet.Includes(types.REMOTES) {
		// Capture the previously-selected remote on the UI thread; the worker
		// needs it to keep the remote-branches selection valid, and reading
		// the Remotes context off the UI thread races its render.
		var remoteLoad int64
		var prevSelectedRemote *models.Remote
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			remoteLoad = self.remoteLoads.start()
			prevSelectedRemote = self.c.Contexts().Remotes.GetSelected()
		}) {
			return
		}
		remotesWg.Add(1)
		remotesLoaded := sync.OnceFunc(remotesWg.Done)
		branchesAndRemotesWg.Add(1)
		refresh("remotes", func() {
			// Signal again on the way out, so that a future early return in
			// refreshRemotes can't leave the branches refresh waiting for ever.
			defer remotesLoaded()
			defer branchesAndRemotesWg.Done()
			loadedRemotes = self.refreshRemotes(remoteLoad, prevSelectedRemote, remotesLoaded, env)
		})
	}

	if scopeSet.Includes(types.COMMITS) {
		// Capture the refresh's inputs (model, contexts, modes) on the UI
		// thread, before the git work is dispatched to a worker, so the worker
		// computes from an immutable snapshot instead of reading state the UI
		// thread concurrently mutates. Every scope below does the same.
		var capturedCommits capturedCommitState
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			capturedCommits = self.captureCommitsState()
		}) {
			return
		}
		refresh("commits and commit files", func() {
			self.refreshCommitsAndCommitFiles(capturedCommits, options.CommitSelection, env)
		})
	} else if scopeSet.Includes(types.REBASE_COMMITS) {
		// the commits refresh above loads the rebase commits as well, so we only
		// need this one when the rebase commits are all that was asked for
		var rebaseLoad int64
		var rebaseHashPool *utils.StringPool
		var rebaseCommits []*models.Commit
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			rebaseLoad, rebaseHashPool, rebaseCommits = self.captureRebaseCommitState()
		}) {
			return
		}
		refresh("rebase commits", func() {
			_ = self.refreshRebaseCommits(rebaseLoad, rebaseHashPool, rebaseCommits, env)
		})
	}

	if scopeSet.Includes(types.BRANCHES) {
		// The reflog is refreshed here rather than in a scope of its own,
		// because sorting the branches by recency needs it to be loaded first.
		var capturedReflog capturedReflogState
		var capturedBranches capturedBranchState
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			capturedReflog = self.captureReflogState()
			capturedBranches = self.captureBranchState()
		}) {
			return
		}

		if self.c.UserConfig().Git.LocalBranchSortOrder == "recency" {
			branchesAndRemotesWg.Add(1)
			refresh("reflog and branches", func() {
				loadedBranches = self.refreshReflogAndBranches(capturedReflog, capturedBranches, waitForWorktrees, waitForRemotes, options.BranchSelection, options.SelectTopReflogCommit, env)
				branchesAndRemotesWg.Done()
			})
		} else {
			branchesAndRemotesWg.Add(1)
			refresh("branches", func() {
				// Not a recency sort, so branches doesn't depend on the reflog
				// being fresh; it runs concurrently with the reflog refresh
				// below and uses the reflog we captured up front, as it always has.
				loadedBranches = self.refreshBranches(capturedBranches, waitForWorktrees, waitForRemotes, options.BranchSelection, true, capturedReflog.reflogCommits, env)
				branchesAndRemotesWg.Done()
			})
			refresh("reflog", func() {
				_, _ = self.refreshReflogCommits(capturedReflog, env, options.SelectTopReflogCommit)
			})
		}
	}

	if scopeSet.Includes(types.SUB_COMMITS) {
		var capturedSubCommits capturedSubCommitState
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			capturedSubCommits = self.captureSubCommitState()
		}) {
			return
		}
		refresh("sub commits", func() { _ = self.refreshSubCommits(capturedSubCommits, env) })
	}

	// reason we're not doing this if the COMMITS type is included is that if the COMMITS type _is_ included we will refresh the commit files context anyway
	if scopeSet.Includes(types.COMMIT_FILES) && !scopeSet.Includes(types.COMMITS) {
		var capturedCommitFiles capturedCommitFilesState
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			capturedCommitFiles = self.captureCommitFilesState()
		}) {
			return
		}
		refresh("commit files", func() { _ = self.refreshCommitFilesContext(capturedCommitFiles, env) })
	}

	fileWg := sync.WaitGroup{}
	if scopeSet.Includes(types.FILES) {
		var capturedFiles capturedFilesState
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			capturedFiles = self.captureFilesState()
		}) {
			return
		}
		fileWg.Add(1)
		refresh("files", func() {
			_ = self.refreshFilesAndSubmodules(capturedFiles, env)
			fileWg.Done()
		})
	}

	if scopeSet.Includes(types.STASH) {
		var stashLoad int64
		var stashFilterPath string
		if !self.captureOnUIThread(calledFromWorker, env.background, func() {
			stashLoad = self.stashLoads.start()
			stashFilterPath = self.c.Modes().Filtering.GetPath()
		}) {
			return
		}
		refresh("stash", func() { self.refreshStashEntries(stashLoad, stashFilterPath, env) })
	}

	if scopeSet.Includes(types.TAGS) {
		tagLoad := self.tagLoads.start()
		refresh("tags", func() { _ = self.refreshTags(tagLoad, env) })
	}

	if scopeSet.Includes(types.PULL_REQUESTS) {
		// Fetching pull requests talks to the GitHub API over the network; on
		// a bad connection that request can stall for a long time. It runs no
		// git commands against the repo, and its model writes are guarded by
		// the repo generation (a repo switch mid-fetch simply drops the
		// result), so it is safe to run as a background task even when the
		// enclosing refresh is a foreground one — a foreground task would
		// block repo switching for as long as the request takes. The env copy
		// makes the downstream UI-thread bounces background as well.
		prEnv := env
		prEnv.background = true
		self.c.OnWorkerBackground(func(gocui.Task) error {
			branchesAndRemotesWg.Wait()

			t := time.Now()
			// Use the branches and remotes the loads above stashed, not
			// Model().Branches/Remotes: those writes are bounced onto the
			// UI thread and may not have landed on this worker yet. The
			// wait above orders us after both loads have stashed theirs.
			self.refreshGithubPullRequests(loadedBranches, loadedRemotes, prEnv)
			self.c.Log.Infof("refreshed pull requests in %s", time.Since(t))
			return nil
		})
	}

	if scopeSet.Includes(types.MERGE_CONFLICTS) {
		refresh("merge conflicts", func() {
			// Bounce onto the UI thread: RefreshMergeState reads the current context and
			// renders (or escapes) the merge-conflicts view, none of which may
			// run off the UI thread.
			self.onUIThreadUnlessRepoChanged(env, func() {
				_ = self.mergeConflictsHelper.RefreshMergeState()
			})
		})
	}

	refresh("status", func() { self.refreshStatus(env) })

	waitAndFinalize := func() {
		wg.Wait()

		if env.batch != nil {
			// Apply all the scopes' collected bounces in a single UI-thread task,
			// so they land in one frame: gocui drains every queued event before it
			// redraws, so one task means one repaint. Bounces enqueued from within
			// these (see refreshBounceBatch) run as ordinary follow-ups.
			bounces := env.batch.close()
			self.onUIThread(env.background, func() error {
				for _, bounce := range bounces {
					bounce()
				}
				return nil
			})
		}

		if options.Then != nil {
			// Queue Then via OnUIThread so it runs *after* the refresh-scope
			// functions' model-update bounces (which are already queued by
			// now), not synchronously here — at this point the workers have
			// returned but their bounces haven't been processed yet, so
			// invoking Then synchronously would run it on a model that's
			// still pre-refresh.
			self.onUIThread(env.background, options.Then)
		}

		if blockInputUntilDone {
			// Queued after the scopes' model bounces and Then, so by the time
			// this runs — and the keys buffered during the refresh replay —
			// the refreshed state is in place.
			self.c.OnUIThread(func() error {
				self.c.GocuiGui().EndBlockingEvents()
				return nil
			})
		}

		self.c.Log.Infof("Refresh took %s", time.Since(startTime))
	}

	// waitAndFinalize blocks until every scope is done. Run it inline when we're
	// already on a worker (or in a demo, for a deterministic single frame); when
	// we're on the UI thread, dispatch it to a worker so it doesn't block the UI.
	if calledFromWorker || self.c.InDemo() {
		waitAndFinalize()
	} else {
		self.onWorker(env.background, func(t gocui.Task) error {
			waitAndFinalize()
			return nil
		})
	}
}

// SetRefsSnapshot stores the given snapshot as the last observed refs state.
// Called externally by the background poller at startup to seed the snapshot,
// and internally by Refresh at the end of a refs-touching refresh.
func (self *RefreshHelper) SetRefsSnapshot(snapshot string) {
	self.refsSnapshotMutex.Lock()
	defer self.refsSnapshotMutex.Unlock()
	self.refsSnapshot = snapshot
}

// RefsSnapshotChangedSince reports whether the given snapshot differs from
// the last observed one. Pure read; does not update internal state.
func (self *RefreshHelper) RefsSnapshotChangedSince(snapshot string) bool {
	self.refsSnapshotMutex.Lock()
	defer self.refsSnapshotMutex.Unlock()

	// An empty stored snapshot means no refresh has captured one yet, so we
	// have no baseline to compare against and report "unchanged" rather than
	// firing a spurious refresh. This can only be the unset zero value: a
	// snapshot we actually computed is never empty, because its HEAD component
	// is always non-empty (a branch ref when attached, a hash when detached —
	// even a repo with no commits yields "ref: refs/heads/main").
	if self.refsSnapshot == "" {
		return false
	}

	return snapshot != self.refsSnapshot
}

// updateRefsSnapshotIfRelevant captures a fresh refs snapshot from disk at the
// start of a refresh that re-reads refs/commits (see the call site for why we
// capture before reading the model rather than after). This keeps the
// background poller's stored snapshot in sync with what's been observed by the
// UI, so in-app commands and focus-in refreshes don't cause the next poll to
// spuriously re-trigger.
//
// We check just COMMITS and BRANCHES because the scope-expansion step at the
// top of Refresh has already added these whenever REFLOG or BISECT_INFO are
// in scope, and whenever a nil scope was passed.
func (self *RefreshHelper) updateRefsSnapshotIfRelevant(scopeSet *set.Set[types.RefreshableView], env refreshEnv) {
	if !scopeSet.Includes(types.COMMITS) && !scopeSet.Includes(types.BRANCHES) {
		return
	}

	snapshot, err := env.git.Status.RefsSnapshot()
	if err != nil {
		self.c.Log.Warnf("RefsSnapshot failed during refresh: %v", err)
		return
	}
	self.SetRefsSnapshot(snapshot)
}

func getScopeNames(scopes []types.RefreshableView) []string {
	scopeNameMap := map[types.RefreshableView]string{
		types.COMMITS:         "commits",
		types.REBASE_COMMITS:  "rebaseCommits",
		types.BRANCHES:        "branches",
		types.FILES:           "files",
		types.SUBMODULES:      "submodules",
		types.SUB_COMMITS:     "subCommits",
		types.STASH:           "stash",
		types.REFLOG:          "reflog",
		types.TAGS:            "tags",
		types.REMOTES:         "remotes",
		types.WORKTREES:       "worktrees",
		types.STATUS:          "status",
		types.BISECT_INFO:     "bisect",
		types.MERGE_CONFLICTS: "mergeConflicts",
		types.COMMIT_FILES:    "commitFiles",
		types.PULL_REQUESTS:   "pullRequests",
	}

	return lo.Map(scopes, func(scope types.RefreshableView, _ int) string {
		return scopeNameMap[scope]
	})
}

// During startup, the bottleneck is fetching the reflog entries, which we need
// in order to sort the branches by recency. So we have two phases: INITIAL and
// COMPLETE. In the INITIAL phase we don't have any reflog commits yet, so we
// show the branches right away sorted by whatever we have (typically nothing,
// i.e. not by recency), then load the reflog on a worker and refresh the
// branches again, this time recency-sorted. From then on we're in the COMPLETE
// phase and load the reflog synchronously before refreshing the branches.
//
// The immediate refresh must run before we spawn the async one, not after: that
// order gives the immediate (non-recency) load a lower branch-load sequence
// than the async (recency) load, so the sequence guard in refreshBranches keeps
// the recency-sorted result even if the two loads' bounces land out of order.
// capturedReflogState holds the reflog refresh's model/mode inputs, gathered on
// the UI thread before the git work runs. The existing reflog slices feed the
// incremental fetch (we only load entries newer than the ones we already have).
type capturedReflogState struct {
	// The number of the load in reflogLoads
	load                  int64
	reflogCommits         []*models.Commit
	filteredReflogCommits []*models.Commit
	hashPool              *utils.StringPool
	filteringActive       bool
	filterPath            string
	filterAuthor          string
}

// captureReflogState reads the reflog refresh's inputs into an immutable
// snapshot. It must run on the UI thread.
func (self *RefreshHelper) captureReflogState() capturedReflogState {
	return capturedReflogState{
		load:                  self.reflogLoads.start(),
		reflogCommits:         self.c.Model().ReflogCommits,
		filteredReflogCommits: self.c.Model().FilteredReflogCommits,
		hashPool:              self.c.Model().HashPool,
		filteringActive:       self.c.Modes().Filtering.Active(),
		filterPath:            self.c.Modes().Filtering.GetPath(),
		filterAuthor:          self.c.Modes().Filtering.GetAuthor(),
	}
}

// capturedBranchState holds the branches refresh's model inputs, gathered on the
// UI thread before the git work runs. oldBranches is used only to carry over the
// previous BehindBaseBranch values (to reduce flicker) — an atomic each, so a
// pre-refresh snapshot serves both the immediate and recency loads identically.
type capturedBranchState struct {
	mainBranches *git_commands.MainBranches
	oldBranches  []*models.Branch
}

// captureBranchState reads the branches refresh's model inputs into an immutable
// snapshot. It must run on the UI thread.
func (self *RefreshHelper) captureBranchState() capturedBranchState {
	return capturedBranchState{
		mainBranches: self.c.Model().MainBranches,
		oldBranches:  self.c.Model().Branches,
	}
}

func (self *RefreshHelper) refreshReflogAndBranches(capturedReflog capturedReflogState, capturedBranches capturedBranchState, waitForWorktrees func(), waitForRemotes func(), branchSelection types.BranchSelectionBehavior, selectTopReflogCommit bool, env refreshEnv) []*models.Branch {
	switch self.c.State().GetRepoState().GetStartupStage() {
	case types.INITIAL:
		// Return the immediate (non-recency) load's branches; the recency-sorted
		// reload below runs on its own worker after we return. Both hold the same
		// set of branches, which is all the caller (the PR fetch) needs.
		branches := self.refreshBranches(capturedBranches, waitForWorktrees, waitForRemotes, branchSelection, false, capturedReflog.reflogCommits, env)

		self.onWorker(env.background, func(_ gocui.Task) error {
			reflogCommits, _ := self.refreshReflogCommits(capturedReflog, env, false)
			// The load above already waited for the worktrees and the remotes, so
			// this one has nothing left to wait for.
			self.refreshBranches(capturedBranches, func() {}, func() {}, types.SelectCheckedOutBranch, true, reflogCommits, env)
			self.c.State().GetRepoState().SetStartupStage(types.COMPLETE)
			return nil
		})

		return branches

	case types.COMPLETE:
		reflogCommits, _ := self.refreshReflogCommits(capturedReflog, env, selectTopReflogCommit)
		return self.refreshBranches(capturedBranches, waitForWorktrees, waitForRemotes, branchSelection, true, reflogCommits, env)
	}

	return nil
}

// The number of commits that the commits and sub-commits views load before
// they show them, to keep things fast. They go on loading the others in the
// background. If a view is taller than this, it shows the rest with the next
// batch, a fraction of a second later.
//
// A smaller number would hardly show the commits sooner. With a commit-graph
// file, git outputs a few hundred commits within milliseconds, and without
// one, it outputs nothing before it has walked the whole history. But when a
// refresh loads a log again, LoadCommitLog can reuse the commits of the
// previous log only if the first batch reaches a cut point that the previous
// log has too (see spliceLogs). With a smaller number, a refresh would load
// all commits again more often, for example after a pull that brings in many
// commits.
const firstCommitBatchSize = 300

// capturedCommitState holds everything the commits refresh reads from the
// model, contexts, and modes. It is gathered on the UI thread (see
// captureCommitsState) before the git work is dispatched to a worker, so the
// worker computes from an immutable snapshot rather than reading state the UI
// thread concurrently mutates.
type capturedCommitState struct {
	// The number of the load of the commits panel
	load                 int64
	commitLog            *git_commands.CommitLog
	subCommitLog         *git_commands.CommitLog
	showWholeGitGraph    bool
	wholeGraphBranches   string
	handPickedRefs       []string
	filterPath           string
	filterLines          *models.LineRange
	filterAuthor         string
	mainBranches         *git_commands.MainBranches
	hashPool             *utils.StringPool
	parentIsLocalCommits bool
}

// captureCommitsState reads the commits refresh's model/context/mode inputs
// into an immutable snapshot. It must run on the UI thread.
// The selection is captured later, when applying the refresh, so user input
// received while the git work is in flight is not overwritten.
func (self *RefreshHelper) captureCommitsState() capturedCommitState {
	parentCtx := self.c.Contexts().CommitFiles.GetParentContext()
	filterLines := self.c.Modes().Filtering.GetLines()
	// git log -L can't start from more than one commit
	showWholeGitGraph := self.c.Contexts().LocalCommits.GetShowWholeGitGraph() && filterLines == nil
	var handPickedRefs []string
	if filterLines == nil {
		handPickedRefs = self.c.Model().HandPickedRefs
	}

	return capturedCommitState{
		load:                 self.localCommits.loads.start(),
		commitLog:            self.c.Model().CommitLog,
		subCommitLog:         self.c.Model().SubCommitLog,
		showWholeGitGraph:    showWholeGitGraph,
		wholeGraphBranches:   self.c.UserConfig().Git.Log.WholeGraphBranches,
		handPickedRefs:       handPickedRefs,
		filterPath:           self.c.Modes().Filtering.GetPath(),
		filterLines:          filterLines,
		filterAuthor:         self.c.Modes().Filtering.GetAuthor(),
		mainBranches:         self.c.Model().MainBranches,
		hashPool:             self.c.Model().HashPool,
		parentIsLocalCommits: parentCtx != nil && parentCtx.GetKey() == context.LOCAL_COMMITS_CONTEXT_KEY,
	}
}

func (self *RefreshHelper) refreshCommitsAndCommitFiles(captured capturedCommitState, commitSelection types.CommitSelectionBehavior, env refreshEnv) {
	_ = self.refreshCommits(captured, commitSelection, env)
	if captured.parentIsLocalCommits {
		// This makes sense when we've e.g. just amended a commit, meaning we get a new commit hash at the same position.
		// However if we've just added a brand new commit, it pushes the list down by one and so we would end up
		// showing the contents of a different commit than the one we initially entered.
		// Ideally we would know when to refresh the commit files context and when not to,
		// or perhaps we could just pop that context off the stack whenever cycling windows.
		// For now the awkwardness remains.
		//
		// The commit selection is restored in the bounce of refreshCommits,
		// so read it on the UI thread after that bounce; then load the commit
		// files back on a worker (refreshCommitFilesContext does git work).
		self.onUIThreadUnlessRepoChanged(env, func() {
			commit := self.c.Contexts().LocalCommits.GetSelected()
			if commit != nil && commit.RefName() != "" {
				refRange := self.c.Contexts().LocalCommits.GetSelectedRefRangeForDiffFiles()
				self.c.Contexts().CommitFiles.ReInit(commit, refRange)
				// Capture the diff endpoints here, on the UI thread and after
				// ReInit has set them, before dispatching the git work.
				capturedCommitFiles := self.captureCommitFilesState()
				self.onWorker(env.background, func(gocui.Task) error {
					_ = self.refreshCommitFilesContext(capturedCommitFiles, env)
					return nil
				})
			}
		})
	}
}

func (self *RefreshHelper) determineCheckedOutRef(env refreshEnv) models.Ref {
	if rebasedBranch := env.git.Status.BranchBeingRebased(); rebasedBranch != "" {
		// During a rebase we're on a detached head, so cannot determine the
		// branch name in the usual way. We need to read it from the
		// ".git/rebase-merge/head-name" file instead.
		return &models.Branch{Name: strings.TrimPrefix(rebasedBranch, "refs/heads/")}
	}

	if bisectInfo := env.git.Bisect.GetInfo(); bisectInfo.Bisecting() && bisectInfo.GetStartHash() != "" {
		// Likewise, when we're bisecting we're on a detached head as well. In
		// this case we read the branch name from the ".git/BISECT_START" file.
		return &models.Branch{Name: bisectInfo.GetStartHash()}
	}

	// In all other cases, get the branch name by asking git what branch is
	// checked out. Note that if we're on a detached head (for reasons other
	// than rebasing or bisecting, i.e. it was explicitly checked out), then
	// this will return an empty string.
	if branchName, err := env.git.Branch.CurrentBranchName(); err == nil && branchName != "" {
		return &models.Branch{Name: branchName}
	}

	// Should never get here unless the working copy is corrupt
	return nil
}

// otherRefsOfWholeGraph returns the refs whose commits the whole git graph shows
// besides those of checkedOutRef, for the given git.log.wholeGraphBranches
// config
func otherRefsOfWholeGraph(branches string, checkedOutRef models.Ref) git_commands.OtherRefs {
	switch branches {
	case "upstream":
		if checkedOutRef == nil {
			return git_commands.OtherRefs{}
		}
		return git_commands.OtherRefs{UpstreamOf: checkedOutRef.FullRefName()}
	case "local":
		return git_commands.OtherRefs{LocalBranches: true}
	case "localAndUpstreams":
		return git_commands.OtherRefs{LocalBranches: true, UpstreamsOfLocalBranches: true}
	case "localAndRemote":
		return git_commands.OtherRefs{LocalBranches: true, RemoteBranches: true}
	default:
		return git_commands.AllBranchesAndTags
	}
}

func (self *RefreshHelper) refreshCommits(captured capturedCommitState, commitSelection types.CommitSelectionBehavior, env refreshEnv) error {
	// Whatever it loads would be replaced by what we load now
	self.localCommits.background.cancel(captured.load)

	checkedOutRef := self.determineCheckedOutRef(env)
	otherRefs := git_commands.OtherRefs{}
	if captured.showWholeGitGraph {
		otherRefs = otherRefsOfWholeGraph(captured.wholeGraphBranches, checkedOutRef)
	}
	otherRefs.Refs = captured.handPickedRefs
	refName, bisectInfo := self.refForLog(env)
	firstBatchSize := self.firstBatchSizeForLog(refName, bisectInfo, env)
	loadStart := time.Now()
	commits, commitLog, more, err := env.git.Loaders.CommitLoader.LoadCommitLog(
		git_commands.CommitLogOptions{
			FilterPath:           captured.filterPath,
			FilterLines:          captured.filterLines,
			FilterAuthor:         captured.filterAuthor,
			IncludeRebaseCommits: true,
			RefName:              refName,
			RefForPushedStatus:   checkedOutRef,
			OtherRefs:            otherRefs,
			MainBranches:         captured.mainBranches,
			HashPool:             captured.hashPool,
		},
		firstBatchSize,
		captured.commitLog,
		// The sub-commits panel may show the log of the branch that was just
		// checked out
		captured.subCommitLog,
	)
	if err != nil {
		return err
	}
	if err := env.git.Bisect.LoadCandidates(bisectInfo, commits); err != nil {
		self.c.Log.Warnf("Failed to find the commits that the bisect hasn't ruled out yet: %v", err)
	}
	workingTreeState := env.git.Status.WorkingTreeState()

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.localCommits.loads.apply(captured.load) {
			return
		}

		var selectionRanges []*localCommitSelectionRange
		var commitJump *commitJump
		var jumpToCommitIdx *int
		jumpLanded := false
		if commitSelection == types.KeepCommitSelectionByHash {
			// The selection that the panel is to get once its commits arrive
			// matters more than the one it has until then
			selectionRanges, commitJump = self.localCommits.pendingSelection.take(self.c.Contexts().LocalCommits)
			if selectionRanges == nil {
				selectedIdx, rangeStartIdx, rangeSelectMode := self.c.Contexts().LocalCommits.GetSelectionRangeAndMode()
				if selectionRange := captureLocalCommitSelectionRange(self.c.Model().Commits, selectedIdx, rangeStartIdx, rangeSelectMode); selectionRange != nil {
					selectionRanges = []*localCommitSelectionRange{selectionRange}
				}
			}
			// If the user asked for a commit, for example with --blame, going there
			// matters more than showing where a rebase or a bisect stopped
			if commitJump == nil {
				jumpToCommitIdx = findNewConflictedCommit(self.c.Model().Commits, commits)
				if jumpToCommitIdx == nil {
					jumpToCommitIdx = findNewBisectCommitToSelect(self.c.Model().BisectInfo, bisectInfo, commits)
				}
			}
		}

		// The commits of other branches can be above the head commit in the
		// whole git graph, or with hand-picked refs, so select the head commit
		// when the panel first shows the commits of a repo. Turning on the
		// whole git graph later keeps the selected commit; it is still in the
		// graph.
		firstLoadOfSeveralRefs := !otherRefs.IsEmpty() &&
			self.localCommits.loadedInRepoGeneration != env.generation

		self.localCommits.pendingSelection.drop()
		if missingRefs := commitLog.MissingRefs(); len(missingRefs) > 0 {
			// Otherwise a ref of the same name that is created later would
			// show up in the commits panel
			self.handPickedRefsHelper.Forget(missingRefs)
		}
		self.c.Model().BisectInfo = bisectInfo
		self.c.Model().Commits = commits
		self.c.Model().CommitLog = commitLog
		self.localCommits.loadedInRepoGeneration = env.generation
		self.c.Model().CommitsWereFilteredAtLastRefresh = captured.filterPath != "" || captured.filterAuthor != ""
		self.RefreshAuthors(commits)
		self.c.Model().WorkingTreeStateAtLastCommitRefresh = workingTreeState
		if checkedOutRef != nil {
			self.c.Model().CheckedOutBranch = checkedOutRef.RefName()
		} else {
			self.c.Model().CheckedOutBranch = ""
		}

		switch commitSelection {
		case types.SelectHeadCommit:
			self.selectHeadCommit(commits, commitLog.RefHash(), more != nil)
		case types.KeepCommitSelectionByHash:
			if jumpToCommitIdx != nil {
				self.c.Contexts().LocalCommits.SetSelection(*jumpToCommitIdx)
			} else if firstLoadOfSeveralRefs && commitJump == nil {
				self.selectHeadCommit(commits, commitLog.RefHash(), more != nil)
			} else if selectionRanges != nil {
				idx, selectedIdx, rangeStartIdx, found := findFirstLocalCommitSelectionRange(commits, selectionRanges)
				if found {
					self.c.Contexts().LocalCommits.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selectionRanges[idx].mode)
					if commitJump != nil {
						commitJump.onSelected(idx)
						jumpLanded = true
					}
				} else {
					if selectionRange, ok := lo.Find(selectionRanges, func(selectionRange *localCommitSelectionRange) bool {
						return selectionRange.onCurrentBranch
					}); ok {
						// A rebase rewrote the selected commits, so select
						// the ones at their place. With the whole git graph
						// shown, the current branch can be elsewhere in the
						// list now, but its commits keep their order.
						selectedIdx, rangeStartIdx := selectionRange.atSamePlaceInCurrentBranch(commits)
						self.c.Contexts().LocalCommits.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, selectionRange.mode)
					} else if commitJump == nil {
						// The selected commits of another branch are gone,
						// because the whole git graph isn't shown anymore, or
						// the branch was deleted
						self.selectHeadCommit(commits, commitLog.RefHash(), more != nil)
					}
					if more != nil {
						// The selected commits may be among those that are
						// still to come
						self.localCommits.pendingSelection.set(self.c.Contexts().LocalCommits, selectionRanges, commitJump)
					} else if commitJump != nil {
						commitJump.onMissing()
					}
				}
			}
		case types.KeepCommitSelectionIndex:
			// The caller set the selection index deliberately; leave it untouched.
		}

		focusOpts := env.focusOpts()
		if jumpToCommitIdx != nil || jumpLanded {
			// We selected a commit that the user needs to look at next, so
			// scroll it into view even if the refresh keeps the scroll position
			// otherwise.
			focusOpts.KeepScrollPosition = false
		}
		self.rerenderView(self.c.Contexts().LocalCommits, focusOpts)
	})

	if more != nil {
		self.loadMoreInBackground(self.localCommits, captured.load, commitLog, more, env)
	}

	// A filtered load is slow for reasons that a commit-graph doesn't fix. So
	// is a load whose first batch has the whole log: git didn't have to read
	// more of the history than it output.
	if captured.filterPath == "" && captured.filterAuthor == "" && commitLog.FirstBatchTruncated() &&
		self.commitGraphHelper.ShouldOffer(env.git, commitLog.FirstBatchDuration()) {
		self.onUIThreadUnlessRepoChanged(env, func() {
			self.commitGraphHelper.Offer(loadStart, commitLog.FirstBatchDuration())
		})
	}

	return nil
}

// selectHeadCommit selects the head commit among commits in the commits panel.
// With the whole git graph shown, the commits of other branches can come
// before it, so it may not be among the commits that are loaded so far. Then
// it selects the head commit once it arrives, given its hash, unless the user
// moves on before. It must be called on the UI thread.
func (self *RefreshHelper) selectHeadCommit(commits []*models.Commit, headHash string, hasMore bool) {
	if headCommitIdx := models.HeadCommitIdx(commits); headCommitIdx >= 0 {
		self.c.Contexts().LocalCommits.SetSelection(headCommitIdx)
	} else if hasMore && headHash != "" {
		self.localCommits.pendingSelection.set(self.c.Contexts().LocalCommits, []*localCommitSelectionRange{{
			selectedHash:   headHash,
			rangeStartHash: headHash,
			mode:           traits.RangeSelectModeNone,
		}}, nil)
	}
}

type localCommitSelectionRange struct {
	selectedHash     string
	selectedIsTODO   bool
	rangeStartHash   string
	rangeStartIsTODO bool
	mode             traits.RangeSelectMode

	// Whether the selected commits are commits of the current branch, and
	// where they are among these commits (see models.CurrentBranchCommits)
	onCurrentBranch     bool
	selectedBranchIdx   int
	rangeStartBranchIdx int
}

// atSamePlaceInCurrentBranch returns the indices of the commits in commits that
// are where the selected commits were among the commits of the current branch.
// Only valid if onCurrentBranch is true.
func (self *localCommitSelectionRange) atSamePlaceInCurrentBranch(commits []*models.Commit) (int, int) {
	branchCommits := models.NewCurrentBranchCommits(commits)
	listIndex := func(idx int) int {
		return branchCommits.ListIndex(max(0, min(idx, len(branchCommits.Commits)-1)))
	}
	return listIndex(self.selectedBranchIdx), listIndex(self.rangeStartBranchIdx)
}

func captureLocalCommitSelectionRange(
	commits []*models.Commit,
	selectedIdx int,
	rangeStartIdx int,
	mode traits.RangeSelectMode,
) *localCommitSelectionRange {
	if !hasRestorableCommitHash(commits, selectedIdx) || !hasRestorableCommitHash(commits, rangeStartIdx) {
		return nil
	}

	branchCommits := models.NewCurrentBranchCommits(commits)
	return &localCommitSelectionRange{
		selectedHash:     commits[selectedIdx].Hash(),
		selectedIsTODO:   commits[selectedIdx].IsTODO(),
		rangeStartHash:   commits[rangeStartIdx].Hash(),
		rangeStartIsTODO: commits[rangeStartIdx].IsTODO(),
		mode:             mode,

		onCurrentBranch:     !commits[selectedIdx].NotOnCurrentBranch && !commits[rangeStartIdx].NotOnCurrentBranch,
		selectedBranchIdx:   branchCommits.IndexOf(selectedIdx),
		rangeStartBranchIdx: branchCommits.IndexOf(rangeStartIdx),
	}
}

func findLocalCommitSelectionRange(
	commits []*models.Commit,
	selectionRange *localCommitSelectionRange,
) (int, int, bool) {
	selectedIdx, foundSelected := findCommitByHashPreferringTODOStatus(
		commits, selectionRange.selectedHash, selectionRange.selectedIsTODO, selectionRange.onCurrentBranch)
	rangeStartIdx, foundRangeStart := findCommitByHashPreferringTODOStatus(
		commits, selectionRange.rangeStartHash, selectionRange.rangeStartIsTODO, selectionRange.onCurrentBranch)
	if !foundSelected || !foundRangeStart {
		return 0, 0, false
	}

	return selectedIdx, rangeStartIdx, true
}

// findFirstLocalCommitSelectionRange finds the one of selectionRanges whose
// selected commit comes first in commits (see findLocalCommitSelectionRange).
// It returns its index among selectionRanges, and the indices of its commits.
func findFirstLocalCommitSelectionRange(
	commits []*models.Commit,
	selectionRanges []*localCommitSelectionRange,
) (int, int, int, bool) {
	firstIdx, firstSelectedIdx, firstRangeStartIdx, foundAny := 0, 0, 0, false
	for idx, selectionRange := range selectionRanges {
		selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commits, selectionRange)
		if found && (!foundAny || selectedIdx < firstSelectedIdx) {
			firstIdx, firstSelectedIdx, firstRangeStartIdx, foundAny = idx, selectedIdx, rangeStartIdx, true
		}
	}
	return firstIdx, firstSelectedIdx, firstRangeStartIdx, foundAny
}

// findCommitByHashPreferringTODOStatus finds the commit with the given hash.
// When both a TODO and a non-TODO commit share that hash - which happens while
// reverting or cherry-picking, where the rebase TODO entry has the same hash as
// the real commit - it returns the one whose TODO status matches isTODO. When
// only one commit has the hash, it is returned regardless of its TODO status,
// so that a selected commit which turned into a TODO entry across the refresh is
// still found (e.g. when starting an interactive rebase that stops to edit it).
//
// If onCurrentBranch is true, a commit of the current branch comes first,
// whatever its TODO status. With the whole git graph shown during a rebase,
// the branch that is being rebased still points at the old commits, so the
// list has them too, but as commits of another branch.
func findCommitByHashPreferringTODOStatus(commits []*models.Commit, hash string, isTODO bool, onCurrentBranch bool) (int, bool) {
	bestIdx, bestScore := -1, -1
	for idx, commit := range commits {
		if commit.Hash() != hash {
			continue
		}
		score := 0
		if onCurrentBranch && !commit.NotOnCurrentBranch {
			score += 2
		}
		if commit.IsTODO() == isTODO {
			score++
		}
		if score > bestScore {
			bestIdx, bestScore = idx, score
		}
	}

	return bestIdx, bestIdx != -1
}

func hasRestorableCommitHash(commits []*models.Commit, idx int) bool {
	return idx >= 0 && idx < len(commits) && commits[idx].Hash() != ""
}

// Returns the index of the conflicted commit in the new commits slice, if there is one and it has a
// different hash than the one before had (or there wasn't one before). Otherwise returns nil.
func findNewConflictedCommit(previousCommits []*models.Commit, commits []*models.Commit) *int {
	previousConflictedCommit, _ := lo.Find(previousCommits, func(commit *models.Commit) bool {
		return commit.Status == models.StatusConflicted
	})

	newConflictedCommit, idx, hasConflict := lo.FindIndexOf(commits, func(commit *models.Commit) bool {
		return commit.Status == models.StatusConflicted
	})

	if hasConflict && (previousConflictedCommit == nil || previousConflictedCommit.Hash() != newConflictedCommit.Hash()) {
		return &idx
	}

	return nil
}

// Returns the index of the commit that the user needs to look at during a
// bisect, if it is in the new commits slice and it is a different commit than
// at the previous refresh (or there wasn't one then). Otherwise returns nil.
func findNewBisectCommitToSelect(previousBisectInfo *git_commands.BisectInfo, bisectInfo *git_commands.BisectInfo, commits []*models.Commit) *int {
	hash := bisectCommitToSelect(bisectInfo)
	if hash == "" || hash == bisectCommitToSelect(previousBisectInfo) {
		return nil
	}

	_, idx, found := lo.FindIndexOf(commits, func(commit *models.Commit) bool {
		return commit.Hash() == hash
	})
	if found {
		return &idx
	}

	return nil
}

// Returns the commit that the user needs to look at during a bisect: the one
// that git wants them to test, or the first bad commit once git has found it.
// Returns "" if git doesn't know both a good and a bad commit yet.
func bisectCommitToSelect(bisectInfo *git_commands.BisectInfo) string {
	if !bisectInfo.Bisecting() {
		return ""
	}

	if bisectInfo.HasCommitToTest() {
		return bisectInfo.GetCurrentHash()
	}

	// There's nothing left to test, so the commit marked bad is the first bad
	// commit. (If only skipped commits are left, it is one of the candidates.)
	return bisectInfo.GetNewHash()
}

// capturedSubCommitState holds the sub-commits refresh's model/context/mode
// inputs, gathered on the UI thread (see captureSubCommitState) before the git
// work is dispatched to a worker.
type capturedSubCommitState struct {
	// The number of the load of the sub-commits panel
	load                    int64
	ref                     models.Ref
	refToShowDivergenceFrom string
	filterPath              string
	filterAuthor            string
	mainBranches            *git_commands.MainBranches
	hashPool                *utils.StringPool
	// The logs whose commits the panel and the commits panel show now, for
	// reusing them
	log             *git_commands.CommitLog
	commitsPanelLog *git_commands.CommitLog
}

// captureSubCommitState reads the sub-commits refresh's inputs into an immutable
// snapshot. It must run on the UI thread.
func (self *RefreshHelper) captureSubCommitState() capturedSubCommitState {
	return self.subCommitStateFor(
		self.c.Contexts().SubCommits.GetRef(),
		self.c.Contexts().SubCommits.GetRefToShowDivergenceFrom(),
	)
}

// subCommitStateFor returns the inputs for loading the commits of ref for the
// sub-commits panel. It must run on the UI thread.
func (self *RefreshHelper) subCommitStateFor(ref models.Ref, refToShowDivergenceFrom string) capturedSubCommitState {
	return capturedSubCommitState{
		load:                    self.subCommits.loads.start(),
		ref:                     ref,
		refToShowDivergenceFrom: refToShowDivergenceFrom,
		filterPath:              self.c.Modes().Filtering.GetPath(),
		filterAuthor:            self.c.Modes().Filtering.GetAuthor(),
		mainBranches:            self.c.Model().MainBranches,
		hashPool:                self.c.Model().HashPool,
		log:                     self.c.Model().SubCommitLog,
		commitsPanelLog:         self.c.Model().CommitLog,
	}
}

// getSubCommits loads the commits for the sub-commits panel that captured
// describes: the first batch of them, or the commits of the logs of captured
// if it can reuse them, and a continuation that loads the others. See
// LoadCommitLog.
func getSubCommits(captured capturedSubCommitState, git *commands.GitCommand) (
	[]*models.Commit, *git_commands.CommitLog, *git_commands.CommitLogContinuation, error,
) {
	opts := git_commands.CommitLogOptions{
		FilterPath:              captured.filterPath,
		FilterAuthor:            captured.filterAuthor,
		IncludeRebaseCommits:    false,
		RefName:                 captured.ref.FullRefName(),
		RefToShowDivergenceFrom: captured.refToShowDivergenceFrom,
		RefForPushedStatus:      captured.ref,
		MainBranches:            captured.mainBranches,
		HashPool:                captured.hashPool,
	}

	return git.Loaders.CommitLoader.LoadCommitLog(opts, firstCommitBatchSize, captured.log, captured.commitsPanelLog)
}

func (self *RefreshHelper) refreshSubCommits(captured capturedSubCommitState, env refreshEnv) error {
	if captured.ref == nil {
		return nil
	}

	// Whatever it loads would be replaced by what we load now
	self.subCommits.background.cancel(captured.load)

	commits, commitLog, more, err := getSubCommits(captured, env.git)
	if err != nil {
		return err
	}
	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.subCommits.loads.apply(captured.load) {
			return
		}

		self.setSubCommits(commits, commitLog)
		focusOpts := env.focusOpts()
		if self.subCommits.pendingSelection.selectArrived(self.c.Contexts().SubCommits, commits, commits, more != nil) {
			// We selected a commit that the user asked for, so scroll it into
			// view even if the refresh keeps the scroll position otherwise.
			focusOpts.KeepScrollPosition = false
		}
		self.rerenderView(self.c.Contexts().SubCommits, focusOpts)
	})

	if more != nil {
		self.loadMoreInBackground(self.subCommits, captured.load, commitLog, more, env)
	}
	return nil
}

// loadSubCommits loads the commits of ref for the sub-commits panel: the first
// batch of them right away, and the others in the background. It must run on
// the UI thread.
func (self *RefreshHelper) loadSubCommits(ref models.Ref, refToShowDivergenceFrom string) error {
	state := self.subCommitStateFor(ref, refToShowDivergenceFrom)

	// Whatever it loads would be replaced by what we load now
	self.subCommits.background.cancel(state.load)
	self.subCommits.pendingSelection.drop()

	env := refreshEnv{generation: self.c.State().GetRepoGeneration(), git: self.c.Git()}
	commits, commitLog, more, err := getSubCommits(state, env.git)
	if err != nil {
		return err
	}
	// The refreshes that are still running load the commits of the ref that
	// the panel showed before
	self.subCommits.loads.dropStartedLoads()
	self.setSubCommits(commits, commitLog)

	if more != nil {
		self.loadMoreInBackground(self.subCommits, state.load, commitLog, more, env)
	}
	return nil
}

// setSubCommits makes commits, which are the commits of commitLog, the commits
// of the sub-commits panel. It must run on the UI thread.
func (self *RefreshHelper) setSubCommits(commits []*models.Commit, commitLog *git_commands.CommitLog) {
	self.subCommits.panel.setCommits(commits, commitLog)
	self.subCommits.loadedInRepoGeneration = self.c.State().GetRepoGeneration()
	self.RefreshAuthors(commits)
}

func (self *RefreshHelper) RefreshAuthors(commits []*models.Commit) {
	authors := self.c.Model().Authors
	for _, commit := range commits {
		if _, ok := authors[commit.AuthorEmail]; !ok {
			authors[commit.AuthorEmail] = &models.Author{
				Email: commit.AuthorEmail,
				Name:  commit.AuthorName,
			}
		}
	}
}

// capturedCommitFilesState holds the commit-files refresh's context/mode inputs
// (the diff endpoints), gathered on the UI thread before the git work runs.
type capturedCommitFilesState struct {
	// The number of the load in commitFileLoads
	load    int64
	from    string
	to      string
	reverse bool
	// Whether there is a commit to load the files of at all. The panel is only ever
	// pointed at one by being entered, and a patch can now be built from a commit's diff
	// without that — after which anything that refreshes the panel would otherwise be
	// asking for the files of nothing.
	hasCommit bool
}

// captureCommitFilesState reads the commit-files refresh's diff endpoints into
// an immutable snapshot. It must run on the UI thread.
func (self *RefreshHelper) captureCommitFilesState() capturedCommitFilesState {
	commitFilesContext := self.c.Contexts().CommitFiles
	if commitFilesContext.GetRef() == nil && commitFilesContext.GetRefRange() == nil {
		return capturedCommitFilesState{}
	}

	from, to, reverse := commitFilesContext.GetFromToAndReverseForDiff()
	from, reverse = self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from, reverse)
	return capturedCommitFilesState{
		load:      self.commitFileLoads.start(),
		from:      from,
		to:        to,
		reverse:   reverse,
		hasCommit: true,
	}
}

func (self *RefreshHelper) refreshCommitFilesContext(captured capturedCommitFilesState, env refreshEnv) error {
	if !captured.hasCommit {
		return nil
	}

	files, err := env.git.Loaders.CommitFileLoader.GetFilesInDiff(captured.from, captured.to, captured.reverse)
	if err != nil {
		return err
	}
	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.commitFileLoads.apply(captured.load) {
			return
		}

		self.c.Model().CommitFiles = files
		self.c.Contexts().CommitFiles.CommitFileTreeViewModel.SetTree()
	})
	self.refreshView(self.c.Contexts().CommitFiles, env)
	return nil
}

// captureRebaseCommitState reads the rebase-commits refresh's model inputs into
// an immutable snapshot, and starts its load of the commits panel. It must run
// on the UI thread.
func (self *RefreshHelper) captureRebaseCommitState() (load int64, hashPool *utils.StringPool, commits []*models.Commit) {
	return self.localCommits.loads.start(), self.c.Model().HashPool, self.c.Model().Commits
}

func (self *RefreshHelper) refreshRebaseCommits(load int64, hashPool *utils.StringPool, commits []*models.Commit, env refreshEnv) error {
	updatedCommits, err := env.git.Loaders.CommitLoader.MergeRebasingCommits(hashPool, commits)
	if err != nil {
		return err
	}
	workingTreeState := env.git.Status.WorkingTreeState()

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.localCommits.loads.apply(load) {
			return
		}

		self.c.Model().Commits = updatedCommits
		self.c.Model().WorkingTreeStateAtLastCommitRefresh = workingTreeState
	})

	self.refreshView(self.c.Contexts().LocalCommits, env)
	return nil
}

func (self *RefreshHelper) refreshTags(load int64, env refreshEnv) error {
	tags, err := env.git.Loaders.TagLoader.GetTags()
	if err != nil {
		return err
	}

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.tagLoads.apply(load) {
			return
		}

		self.c.Model().Tags = tags
	})

	// SVN automatic stale tag detection. Skip ti for unattended/background
	// refreshes: it hits the network (svn list) and must not fire a spinner on
	// every background tick.
	if self.c.Git().Sync.GitCommon.IsSvnRepo() && !env.background && !env.backgroundRoutine {
		self.checkSvnTagStatusAsync(env)
	}

	self.refreshView(self.c.Contexts().Tags, env)
	return nil
}

func (self *RefreshHelper) refreshStateSubmoduleConfigs(env refreshEnv) ([]*models.SubmoduleConfig, error) {
	return env.git.Submodule.GetConfigs(nil)
}

// self.refreshStatus is called at the end of this because that's when we can
// be sure there is a State.Model.Branches array to pick the current branch from
func (self *RefreshHelper) refreshBranches(captured capturedBranchState, waitForWorktrees func(), waitForRemotes func(), branchSelection types.BranchSelectionBehavior, loadExtraInfo bool, reflogCommits []*models.Commit, env refreshEnv) []*models.Branch {
	loadSeq := self.branchLoads.start()

	branches, err := env.git.Loaders.BranchLoader.Load(
		reflogCommits,
		captured.mainBranches,
		captured.oldBranches,
		loadExtraInfo,
		func(f func() error) {
			self.onWorker(env.background, func(_ gocui.Task) error {
				err := f()
				if err != nil && self.c.State().GetRepoGeneration() != env.generation {
					// An error returned from a worker is shown in a popup. Don't
					// do that if the repo was switched while this worker was in
					// flight: its results are dropped anyway, and the error
					// concerns a repo the user has already left — e.g. failing to
					// compute the behind-counts for a worktree that was deleted
					// after switching away from it.
					self.c.Log.Warnf("dropping error from a stale refresh worker after a repo switch: %v", err)
					return nil
				}
				return err
			})
		},
		func() {
			self.onUIThreadUnlessRepoChanged(env, func() {
				self.c.Contexts().Branches.HandleRender()
			})
			self.refreshStatus(env)
		})
	if err != nil {
		self.c.Log.Error(err)
	}

	// Render only once the refreshed worktrees and remotes are in the model. The
	// branches view shows the worktrees against the branches, and the pull
	// request icons come from the remotes (see performRefresh).
	waitForWorktrees()
	waitForRemotes()

	self.onUIThreadUnlessRepoChanged(env, func() {
		// Drop this write if a branch load that started later has already applied
		// its result. At the INITIAL startup stage an immediate load (not
		// recency-sorted) and an async recency-sorted load run concurrently; this
		// makes the later-started (recency-sorted) one win regardless of which
		// finishes first, so its result isn't clobbered by the stale immediate one.
		if !self.branchLoads.apply(loadSeq) {
			return
		}

		// Read the currently-selected branch before overwriting the list, so we
		// can restore it by name below. Reading it here in the bounce keeps it on
		// the UI thread.
		prevSelectedBranch := self.c.Contexts().Branches.GetSelected()

		self.c.Model().Branches = branches
		// Rebuilding here (rather than on the worker) means the map is built from
		// the branches we just wrote, on the UI thread.
		self.rebuildPullRequestsMap()

		// Setting the selection here, in the same bounce that writes the list,
		// keeps it on the UI thread and keeps the list and selection updating in
		// the same frame.
		switch branchSelection {
		case types.KeepBranchSelectionByName:
			if prevSelectedBranch != nil {
				self.searchHelper.ReApplyFilter(self.c.Contexts().Branches)

				_, idx, found := lo.FindIndexOf(self.c.Contexts().Branches.GetItems(),
					func(b *models.Branch) bool { return b.Name == prevSelectedBranch.Name })
				if found {
					self.c.Contexts().Branches.SetSelectedLineIdx(idx)
				}
			}
		case types.SelectCheckedOutBranch:
			// The checked-out branch is always at the top of the list.
			self.c.Contexts().Branches.SetSelectedLineIdx(0)
		}

		// Need to re-render the commits view because the visualization of local
		// branch heads might have changed
		self.c.Contexts().LocalCommits.HandleRender()
	})

	self.refreshView(self.c.Contexts().Branches, env)

	self.refreshStatus(env)

	// Return the freshly-loaded branches so the caller can hand them to the PR
	// fetch without reading them back from the (bounce-written) model.
	return branches
}

func (self *RefreshHelper) refreshFilesAndSubmodules(captured capturedFilesState, env refreshEnv) error {
	configs, err := self.refreshStateSubmoduleConfigs(env)
	if err != nil {
		return err
	}

	if err := self.refreshStateFiles(captured, env, configs); err != nil {
		return err
	}

	self.refreshView(self.c.Contexts().Submodules, env)
	self.refreshView(self.c.Contexts().Files, env)

	return nil
}

// onUIThreadUnlessRepoChanged bounces a refresh's model/view update onto the UI
// thread, but drops it if the repo was switched while the refresh was in flight.
// Refresh workers do their git work off the UI thread and enqueue their model
// writes here; a repo switch (which replaces the whole model and context tree)
// bumps the generation, so a write captured under the old generation must not
// clobber the new repo's state. The generation is captured once at the start of
// the refresh and carried in env (see refreshEnv).
func (self *RefreshHelper) onUIThreadUnlessRepoChanged(env refreshEnv, f func()) {
	wrapper := func() {
		if self.c.State().GetRepoGeneration() != env.generation {
			return
		}
		f()
	}

	// A batched refresh collects its bounces and fires them together at the end
	// (see refreshBounceBatch); add reports false once the batch is flushing, so
	// bounces enqueued from within a flushed bounce dispatch immediately.
	if env.batch != nil && env.batch.add(wrapper) {
		return
	}

	self.onUIThread(env.background, func() error { wrapper(); return nil })
}

// onWorker and onUIThread pick the foreground or background variant of the
// corresponding dispatch method depending on whether we're servicing a
// background refresh. Background refreshes (auto-fetch and friends) must not
// count towards lazygit being busy, or they'd spuriously block a repo switch;
// see the *Background methods on gocui.Gui.
func (self *RefreshHelper) onWorker(background bool, f func(gocui.Task) error) {
	if background {
		self.c.OnWorkerBackground(f)
	} else {
		self.c.OnWorker(f)
	}
}

func (self *RefreshHelper) onUIThread(background bool, f func() error) {
	if background {
		self.c.OnUIThreadBackground(f)
	} else {
		self.c.OnUIThread(f)
	}
}

// captureOnUIThread runs fn on the UI thread and returns once it has run. fn
// reads the model/context/mode state a refresh scope needs into locals, so the
// worker that follows computes from an immutable snapshot instead of reading
// state the UI thread concurrently mutates. When the enclosing refresh function
// runs on the UI thread (calledFromWorker is false) fn runs inline; when it runs
// on a worker, fn is dispatched to the UI thread and we block for it.
//
// The inline case matters for correctness as much as the hop: OnUIThreadAndWait
// must not be called from the UI thread itself (it would park the thread
// waiting for a callback that only it can run), and capturing inline also
// guarantees the snapshot reflects the state at the moment Refresh was called,
// before the calling handler regains control and can mutate it.
//
// It returns false when fn didn't run because the app is shutting down, in
// which case the caller must abandon the refresh rather than compute from a
// snapshot that was never taken.
func (self *RefreshHelper) captureOnUIThread(calledFromWorker bool, background bool, fn func()) bool {
	if !calledFromWorker {
		fn()
		return true
	}

	if background {
		return self.c.GocuiGui().OnUIThreadAndWaitBackground(fn) == nil
	}
	return self.c.GocuiGui().OnUIThreadAndWait(fn) == nil
}

// capturedFilesState holds the files refresh's context/model inputs, gathered
// on the UI thread before the git work runs: the previous files list (to detect
// resolved conflicts and drive the auto-stage), and whether untracked files are
// force-shown.
type capturedFilesState struct {
	// The number of the load in fileLoads
	load               int64
	prevFiles          []*models.File
	forceShowUntracked bool
}

// captureFilesState reads the files refresh's inputs into an immutable snapshot.
// It must run on the UI thread.
func (self *RefreshHelper) captureFilesState() capturedFilesState {
	return capturedFilesState{
		load:               self.fileLoads.start(),
		prevFiles:          self.c.Model().Files,
		forceShowUntracked: self.c.Contexts().Files.ForceShowUntracked(),
	}
}

func (self *RefreshHelper) refreshStateFiles(captured capturedFilesState, env refreshEnv, submoduleConfigs []*models.SubmoduleConfig) error {
	fileTreeViewModel := self.c.Contexts().Files.FileTreeViewModel

	prevConflictFileCount := 0
	if self.c.UserConfig().Git.AutoStageResolvedConflicts {
		// If git thinks any of our files have inline merge conflicts, but they actually don't,
		// we stage them.
		// Note that if files with merge conflicts have both arisen and have been resolved
		// between refreshes, we won't stage them here. This is super unlikely though,
		// and this approach spares us from having to call `git status` twice in a row.
		// Although this also means that at startup we won't be staging anything until
		// we call git status again.
		pathsToStage := []string{}
		for _, file := range captured.prevFiles {
			if file.HasMergeConflicts {
				prevConflictFileCount++
			}
			if file.HasInlineMergeConflicts {
				// Join with the refresh's repo root rather than relying on the
				// process working directory, which may already point at another
				// repo if the user switched while this refresh was in flight.
				hasConflicts, err := mergeconflicts.FileHasConflictMarkers(
					filepath.Join(env.git.RepoPaths.WorktreePath(), file.Path),
					file.ConflictMarkerSize)
				if err != nil {
					self.c.Log.Error(err)
				} else if !hasConflicts {
					pathsToStage = append(pathsToStage, file.Path)
				}
			}
		}

		if len(pathsToStage) > 0 {
			self.c.LogAction(self.c.Tr.Actions.StageResolvedFiles)
			if err := env.git.WorkingTree.StageFiles(pathsToStage, nil); err != nil {
				// The staging operation's own refresh will never run, so clear
				// its token or later background refreshes (token=0) would be
				// dropped forever.
				if env.filesRefreshToken != 0 {
					self.filesRefreshToken.CompareAndSwap(env.filesRefreshToken, 0)
				}
				return err
			}
		}
	}

	files := env.git.Loaders.FileLoader.
		GetStatusFiles(git_commands.GetStatusFileOptions{
			ForceShowUntracked: captured.forceShowUntracked,
			Background:         env.backgroundRoutine,
		})

	conflictedPaths := lo.FilterMap(files, func(file *models.File, _ int) (string, bool) {
		return file.Path, file.HasMergeConflicts
	})

	repoState := self.c.State().GetRepoState()
	workingTreeState := env.git.Status.WorkingTreeState()
	if workingTreeState.None() {
		// No operation is in progress (any more), so forget that we started one.
		// This also covers an operation that was finished or aborted externally.
		repoState.SetMergeOrRebaseStartedInLazygit(false)
	}
	if !workingTreeState.SquashMerging {
		env.git.Status.RemoveStaleSquashMergeHead()
	}

	if workingTreeState.Any() && len(conflictedPaths) == 0 {
		if prevConflictFileCount > 0 && repoState.GetMergeOrRebaseStartedInLazygit() {
			// The conflicts of an operation we started have just been resolved
			// (e.g. in the user's editor). Offer to continue it. We only do this
			// for operations we started ourselves; prompting for one that was
			// started outside lazygit (e.g. by a coding agent) would be confusing.
			self.onUIThreadUnlessRepoChanged(env, func() {
				if !self.fileLoads.apply(captured.load) {
					return
				}

				// The merge-conflicts scope of this refresh also notices that
				// the conflicts are gone and escapes from the merge conflicts
				// view to the files context (see RefreshMergeState), but it
				// runs concurrently with us, and its escape refuses to push
				// the files context over a popup. So if our prompt opens
				// first, the escape does nothing, and closing the prompt
				// would land the user in the dead merge conflicts view.
				// Escape it ourselves before opening the prompt, so that the
				// prompt always opens on top of the files context.
				if self.c.Context().IsCurrent(self.c.Contexts().MergeConflicts) {
					self.mergeConflictsHelper.ResetMergeState()
					self.c.Context().Push(self.c.Contexts().Files, types.OnFocusOpts{})
				}
				self.mergeAndRebaseHelper.PromptToContinueRebase()
			})
		}
	} else {
		// Either there's no operation in progress any more, or new conflicts have
		// appeared. Either way, a "continue?" prompt we're showing is now stale
		// (e.g. the operation was continued or aborted outside lazygit), so
		// dismiss it rather than leave the user with a prompt that would fail.
		// Guard on the generation like the sibling PromptToContinueRebase
		// bounce above: if the repo was switched while this refresh was in
		// flight, a prompt showing now belongs to the new repo, so leave it be.
		self.onUIThreadUnlessRepoChanged(env, func() {
			if !self.fileLoads.apply(captured.load) {
				return
			}

			self.mergeAndRebaseHelper.DismissContinueRebasePromptIfShowing()
		})
	}

	filesBounce := func() {
		if self.c.State().GetRepoGeneration() != env.generation {
			// This refresh belongs to a repo we've switched away from. Its
			// token is stale, but clear it anyway so that background refreshes
			// of the new repo (token=0) aren't dropped forever.
			if env.filesRefreshToken != 0 {
				self.filesRefreshToken.CompareAndSwap(env.filesRefreshToken, 0)
			}
			return
		}
		if env.filesRefreshToken != self.filesRefreshToken.Load() {
			return
		}
		if env.filesRefreshToken != 0 {
			self.filesRefreshToken.CompareAndSwap(env.filesRefreshToken, 0)
		}
		if !self.fileLoads.apply(captured.load) {
			return
		}

		// only taking over the filter if it hasn't already been set by the user.
		if len(conflictedPaths) > 0 && prevConflictFileCount == 0 {
			if fileTreeViewModel.GetStatusFilter() == filetree.DisplayAll {
				fileTreeViewModel.SetStatusFilter(filetree.DisplayConflicted)
				self.c.Contexts().Files.GetView().Subtitle = self.c.Tr.FilterLabelConflictingFiles
			}
		} else if len(conflictedPaths) == 0 && fileTreeViewModel.GetStatusFilter() == filetree.DisplayConflicted {
			fileTreeViewModel.SetStatusFilterPreservingSelection(filetree.DisplayAll)
			self.c.Contexts().Files.GetView().Subtitle = ""
		}

		if fileTreeViewModel.GetStatusFilter() == filetree.DisplayConflicted {
			fileTreeViewModel.RememberConflictedPaths(conflictedPaths)
		}

		self.c.Model().Submodules = submoduleConfigs
		self.c.Model().Files = files
		markWorktreeFiles(files, self.c.Model().Worktrees, env.git.RepoPaths.WorktreePath())
		fileTreeViewModel.SetTree()
	}

	if env.batch != nil && env.batch.add(filesBounce) {
		return nil
	}
	self.onUIThread(env.background, func() error { filesBounce(); return nil })
	return nil
}

// markWorktreeFiles marks the files that are linked worktrees of this repo, so
// that the files view can render them as such.
//
// It must run on the UI thread, as it works on the model. Both models it needs
// are written by refreshes of their own, so it is called after either of them
// lands; it reports whether it changed anything.
func markWorktreeFiles(files []*models.File, worktrees []*models.Worktree, worktreePath string) bool {
	changed := false

	for _, file := range files {
		_, isWorktree := worktreeOfFile(file, worktrees, worktreePath)

		if isWorktree != file.IsWorktree {
			file.IsWorktree = isWorktree
			changed = true
		}
	}

	return changed
}

// worktreeOfFile returns the worktree that an entry of the files panel is, if
// it is one. worktreePath is the path of the worktree that we're in.
func worktreeOfFile(file *models.File, worktrees []*models.Worktree, worktreePath string) (*models.Worktree, bool) {
	absPath := filepath.Join(worktreePath, file.Path)
	return lo.Find(worktrees, func(worktree *models.Worktree) bool {
		return worktree.Path == absPath
	})
}

// the reflogs panel is the only panel where we cache data, in that we only
// load entries that have been created since we last ran the call. This means
// we need to be more careful with how we use this, and to ensure we're emptying
// the reflogs array when changing contexts.
// This method also manages two things: ReflogCommits and FilteredReflogCommits.
// FilteredReflogCommits are rendered in the reflogs panel, and ReflogCommits
// are used by the branches panel to obtain recency values for sorting.
// refreshReflogCommits returns the (non-filtered) ReflogCommits it loaded, so
// that a subsequent branches refresh can use them for recency sorting without
// having to read them back out of the model.
func (self *RefreshHelper) refreshReflogCommits(captured capturedReflogState, env refreshEnv, selectTopEntry bool) ([]*models.Commit, error) {
	// load does the git work on the worker and returns the new value for a
	// reflog slice, reading the existing slice (captured on the UI thread) for
	// the incremental fetch. The caller writes the result in the bounce.
	load := func(existing []*models.Commit, filterPath string, filterAuthor string) ([]*models.Commit, error) {
		var lastReflogCommit *models.Commit
		if filterPath == "" && filterAuthor == "" && len(existing) > 0 {
			lastReflogCommit = existing[0]
		}

		commits, onlyObtainedNewReflogCommits, err := env.git.Loaders.ReflogCommitLoader.
			GetReflogCommits(captured.hashPool, lastReflogCommit, filterPath, filterAuthor)
		if err != nil {
			return nil, err
		}

		if onlyObtainedNewReflogCommits {
			return append(commits, existing...), nil
		}
		return commits, nil
	}

	reflogCommits, err := load(captured.reflogCommits, "", "")
	if err != nil {
		return nil, err
	}

	filteredReflogCommits := reflogCommits
	if captured.filteringActive {
		filteredReflogCommits, err = load(captured.filteredReflogCommits, captured.filterPath, captured.filterAuthor)
		if err != nil {
			return nil, err
		}
	}

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.reflogLoads.apply(captured.load) {
			return
		}

		self.c.Model().ReflogCommits = reflogCommits
		self.c.Model().FilteredReflogCommits = filteredReflogCommits
		// Setting the selection here, in the same bounce that writes the list,
		// keeps it on the UI thread and atomic with the list update.
		if selectTopEntry {
			self.c.Contexts().ReflogCommits.SetSelectedLineIdx(0)
		}
	})

	self.refreshView(self.c.Contexts().ReflogCommits, env)
	return reflogCommits, nil
}

func (self *RefreshHelper) refreshRemotes(load int64, prevSelectedRemote *models.Remote, remotesLoaded func(), env refreshEnv) []*models.Remote {
	remotes := env.git.Loaders.RemoteLoader.GetRemotes()

	// Put the remotes in the model before loading their branches below. The map
	// from branches to pull requests is built from the remotes' URLs (see
	// GenerateGithubPullRequestMap), and loading the remote branches takes much
	// longer than loading the remotes themselves. If the map had to wait for the
	// branches, the pull request icons would show up long after the branch list.
	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.remoteLoads.apply(load) {
			return
		}

		self.c.Model().Remotes = remotesWithCarriedOverBranches(remotes, self.c.Model().Remotes)

		hadPrs := len(self.c.Model().PullRequestsMap) != 0
		self.rebuildPullRequestsMap()
		if !hadPrs && len(self.c.Model().PullRequestsMap) != 0 {
			// if we didn't have PRs in the map before but now we do, we need to redraw the branches view
			self.refreshView(self.c.Contexts().Branches, env)
		}
	})

	// Tell the branches refresh that the remotes write is queued, so that it can
	// queue its own write behind ours and render the icons with the branches.
	remotesLoaded()

	self.refreshView(self.c.Contexts().Remotes, env)

	remoteBranchesByRemoteName, err := env.git.Loaders.RemoteLoader.GetRemoteBranchesByRemoteName()
	if err != nil {
		// The remotes themselves are in the model already; log the failure and
		// leave them there without their branches.
		self.c.Log.Error(err)
		return remotes
	}

	remotesWithBranches := lo.Map(remotes, func(remote *models.Remote, _ int) *models.Remote {
		withBranches := *remote
		withBranches.Branches = remoteBranchesByRemoteName[remote.Name]
		return &withBranches
	})

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.remoteLoads.apply(load) {
			return
		}

		self.c.Model().Remotes = remotesWithBranches

		// we need to ensure our selected remote branches aren't now outdated
		if prevSelectedRemote != nil && self.c.Model().RemoteBranches != nil {
			// find remote now
			for _, remote := range remotesWithBranches {
				if remote.Name == prevSelectedRemote.Name {
					self.c.Model().RemoteBranches = remote.Branches
					break
				}
			}
		}
	})

	self.refreshView(self.c.Contexts().Remotes, env)
	self.refreshView(self.c.Contexts().RemoteBranches, env)
	return remotesWithBranches
}

// remotesWithCarriedOverBranches returns copies of the freshly loaded remotes,
// each carrying the branches of the remote of the same name in the model. Those
// branches are the ones the views are showing right now, so carrying them over
// keeps the remote branches, and the branch counts in the remotes view, in place
// until the fresh ones are loaded. The copies also leave the remotes we were
// given untouched, so that the caller can go on reading them off the UI thread.
func remotesWithCarriedOverBranches(remotes []*models.Remote, modelRemotes []*models.Remote) []*models.Remote {
	return lo.Map(remotes, func(remote *models.Remote, _ int) *models.Remote {
		copied := *remote
		if previous, found := lo.Find(modelRemotes, func(modelRemote *models.Remote) bool {
			return modelRemote.Name == remote.Name
		}); found {
			copied.Branches = previous.Branches
		}
		return &copied
	})
}

func (self *RefreshHelper) loadWorktrees(env refreshEnv) []*models.Worktree {
	worktrees, err := env.git.Loaders.Worktrees.GetWorktrees()
	if err != nil {
		self.c.Log.Error(err)
		return []*models.Worktree{}
	}
	return worktrees
}

func (self *RefreshHelper) refreshWorktrees(load int64, env refreshEnv, branchesAreRefreshing bool) {
	worktrees := self.loadWorktrees(env)

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.worktreeLoads.apply(load) {
			return
		}

		self.c.Model().Worktrees = worktrees

		// A worktree inside our working tree is one of the files, so the files
		// view has to be told about the ones we just loaded (see
		// markWorktreeFiles). Rebuild the tree because a file's path can change.
		if markWorktreeFiles(self.c.Model().Files, worktrees, env.git.RepoPaths.WorktreePath()) {
			self.c.Contexts().Files.FileTreeViewModel.SetTree()
			self.refreshView(self.c.Contexts().Files, env)
		}
	})

	// The branches view shows worktrees against branches, so it needs to be
	// rendered again as well. When the branches are being refreshed too, they
	// render after waiting for the write above, so leave it to them.
	if !branchesAreRefreshing {
		self.refreshView(self.c.Contexts().Branches, env)
	}
	self.refreshView(self.c.Contexts().Worktrees, env)
}

func (self *RefreshHelper) refreshStashEntries(load int64, filterPath string, env refreshEnv) {
	stashEntries := env.git.Loaders.StashLoader.
		GetStashEntries(filterPath)

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.stashLoads.apply(load) {
			return
		}

		self.c.Model().StashEntries = stashEntries
	})

	self.refreshView(self.c.Contexts().Stash, env)
}

func (self *RefreshHelper) refreshStatus(env refreshEnv) {
	load := self.statusLoads.start()
	workingTreeState := env.git.Status.WorkingTreeState()
	branchBeingRebased := env.git.Status.NameOfBranchBeingRebased()
	repoName := env.git.RepoPaths.RepoName()

	self.onUIThreadUnlessRepoChanged(env, func() {
		// Read the checked-out branch and the linked worktree name here on the UI
		// thread: both derive from models (Branches, Worktrees) that their
		// refreshes now write via bounces, so reading them on the worker would
		// see stale values from before those bounces applied.
		currentBranch := self.refsHelper.GetCheckedOutRef()
		if currentBranch == nil {
			// need to wait for branches to refresh
			return
		}
		if !self.statusLoads.apply(load) {
			return
		}
		self.c.Model().WorkingTreeState = workingTreeState
		linkedWorktreeName := self.worktreeHelper.GetLinkedWorktreeName()

		status := presentation.FormatStatus(repoName, currentBranch, branchBeingRebased, types.ItemOperationNone, linkedWorktreeName, workingTreeState, self.c.Tr, self.c.UserConfig())
		self.c.SetViewContent(self.c.Views().Status, status)
	})
}

// refForLog returns the ref to log commits from, along with the bisect info it
// read to decide that. The caller writes the bisect info to the model (in its
// bounce) rather than refForLog doing it, so the model write stays on the UI
// thread.
func (self *RefreshHelper) refForLog(env refreshEnv) (string, *git_commands.BisectInfo) {
	bisectInfo := env.git.Bisect.GetInfo()

	// Until we know both a good and a bad commit, git hasn't checked out
	// anything for the user to test, and the user may be checking out
	// branches to find the commits to mark. Show the log of what's checked
	// out, as usual.
	if !bisectInfo.Bisecting() {
		return "HEAD", bisectInfo
	}

	// need to see if our bisect's current commit is reachable from our 'new' ref.
	if !env.git.Bisect.ReachableFromStart(bisectInfo) {
		return bisectInfo.GetNewHash(), bisectInfo
	}

	return bisectInfo.GetStartHash(), bisectInfo
}

// firstBatchSizeForLog returns how many commits the commits view loads before
// it shows them
func (self *RefreshHelper) firstBatchSizeForLog(refName string, bisectInfo *git_commands.BisectInfo, env refreshEnv) int {
	firstBatchSize := firstCommitBatchSize
	if hash := bisectCommitToSelect(bisectInfo); hash != "" {
		// Show the commit that the user needs to look at, and as many commits
		// after it as we show from the top otherwise. This way we can select it
		// right away.
		count, err := env.git.Bisect.CountCommitsAbove(hash, refName)
		if err == nil {
			firstBatchSize = count + firstCommitBatchSize
		} else {
			self.c.Log.Warnf("Failed to count the commits above the bisect commit to select: %v", err)
		}
	}

	return firstBatchSize
}

func (self *RefreshHelper) refreshView(context types.Context, env refreshEnv) {
	// refreshView is called from the worker goroutine that drives async
	// refreshes, so bounce to the UI thread before mutating view content. Guard
	// on the generation like the model-update bounces do: if the repo was
	// switched while the refresh was in flight, its model write was already
	// dropped, so there's nothing fresh to render — and the captured context
	// belongs to the old repo's now-replaced context tree anyway.
	self.onUIThreadUnlessRepoChanged(env, func() {
		self.rerenderView(context, env.focusOpts())
	})
}

// rerenderView re-renders a context's view after a refresh has updated the
// model it shows. It must run on the UI thread.
func (self *RefreshHelper) rerenderView(context types.Context, opts types.OnFocusOpts) {
	// Re-applying the filter must be done before re-rendering the view, so that
	// the filtered list model is up to date for rendering.
	self.searchHelper.ReApplyFilter(context)

	self.c.PostRefreshUpdateWithOptions(context, opts)

	self.c.AfterLayout(func() error {
		// Re-applying the search must be done after re-rendering the view though,
		// so that the "x of y" status is shown correctly.
		//
		// Also, it must be done after layout, because otherwise FocusPoint
		// hasn't been called yet (see ListContextTrait.FocusLine), which means
		// that the scroll position might be such that the entire visible
		// content is outside the viewport. And this would cause problems in
		// searchModelCommits.
		self.searchHelper.ReApplySearch(context)
		return nil
	})
}

func (self *RefreshHelper) refreshGithubPullRequests(branches []*models.Branch, remotes []*models.Remote, env refreshEnv) {
	load := self.pullRequestLoads.start()
	clearPullRequests := func() {
		self.onUIThreadUnlessRepoChanged(env, func() {
			if !self.pullRequestLoads.apply(load) {
				return
			}

			self.c.Model().PullRequests = nil
			self.c.Model().PullRequestsMap = nil
		})
	}

	githubRemotes := getAuthenticatedGithubRemotes(self.getGithubRemotes(remotes, env), env.git.GitHub.GetAuthToken)
	if len(githubRemotes) == 0 {
		clearPullRequests()
		return
	}

	baseInfo := getGithubBaseRemote(githubRemotes, env.git.GitHub.ConfiguredBaseRemoteName())
	if baseInfo == nil {
		clearPullRequests()

		if !self.githubBaseRemotePromptDismissed[env.git.RepoPaths.RepoPath()] {
			self.promptForBaseGithubRepo(githubRemotes)
		}
		return
	}

	self.setGithubPullRequests(load, baseInfo, branches, env)
}

type githubRemoteInfo struct {
	remote      *models.Remote
	serviceInfo hosting_service.ServiceInfo
	authToken   string
}

func (self *RefreshHelper) getGithubRemotes(remotes []*models.Remote, env refreshEnv) []githubRemoteInfo {
	return lo.FilterMap(remotes, func(remote *models.Remote, _ int) (githubRemoteInfo, bool) {
		if len(remote.Urls) == 0 {
			return githubRemoteInfo{}, false
		}
		serviceInfo, err := env.git.HostingService.GetServiceInfo(remote.Urls[0])
		if err != nil || serviceInfo.Provider != "github" {
			return githubRemoteInfo{}, false
		}
		return githubRemoteInfo{remote: remote, serviceInfo: serviceInfo}, true
	})
}

// getAuthenticatedGithubRemotes drops remotes for which no auth token is
// available and attaches the resolved token to the rest. Token lookups are
// cached by host so that multiple remotes pointing at the same instance
// (e.g. origin + a fork on github.com) only trigger one lookup.
func getAuthenticatedGithubRemotes(githubRemotes []githubRemoteInfo, getAuthToken func(host string) string) []githubRemoteInfo {
	tokensByHost := map[string]string{}
	return lo.FilterMap(githubRemotes, func(info githubRemoteInfo, _ int) (githubRemoteInfo, bool) {
		host := info.serviceInfo.WebDomain
		token, cached := tokensByHost[host]
		if !cached {
			token = getAuthToken(host)
			tokensByHost[host] = token
		}
		if token == "" {
			return githubRemoteInfo{}, false
		}
		info.authToken = token
		return info, true
	})
}

func getGithubBaseRemote(githubRemotes []githubRemoteInfo, configuredRemoteName string) *githubRemoteInfo {
	findRemoteByName := func(name string) *githubRemoteInfo {
		info, ok := lo.Find(githubRemotes, func(info githubRemoteInfo) bool {
			return info.remote.Name == name
		})
		if !ok {
			return nil
		}
		return &info
	}

	if configuredRemoteName != "" {
		return findRemoteByName(configuredRemoteName)
	}

	if len(githubRemotes) == 1 {
		return &githubRemotes[0]
	}

	// Not sure if "upstream" is really a common convention for the name of the remote that PRs are
	// made against, but if it exists it's pretty likely to be the one we want.
	if info := findRemoteByName("upstream"); info != nil {
		return info
	}

	return nil
}

func (self *RefreshHelper) promptForBaseGithubRepo(githubRemotes []githubRemoteInfo) {
	menuItems := lo.Map(githubRemotes, func(info githubRemoteInfo, _ int) *types.MenuItem {
		return &types.MenuItem{
			LabelColumns: []string{info.remote.Name, style.FgCyan.Sprint(info.serviceInfo.RepoName)},
			OnPress: func() error {
				return self.c.WithWaitingStatus(self.c.Tr.FetchingPullRequests, func(gocui.Task) error {
					if err := self.c.Git().GitHub.SetConfiguredBaseRemoteName(info.remote.Name); err != nil {
						self.c.Log.Error(err)
					}

					self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.PULL_REQUESTS}})
					return nil
				})
			},
		}
	})

	_ = self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.SelectRemoteRepository,
		Items: menuItems,
		OnCancel: func() error {
			if self.githubBaseRemotePromptDismissed == nil {
				self.githubBaseRemotePromptDismissed = make(map[string]bool)
			}
			self.githubBaseRemotePromptDismissed[self.c.Git().RepoPaths.RepoPath()] = true
			return nil
		},
	})
}

func (self *RefreshHelper) rebuildPullRequestsMap() {
	self.c.Model().PullRequestsMap = git_commands.GenerateGithubPullRequestMap(
		self.c.Model().PullRequests,
		self.c.Model().Branches,
		self.c.Model().Remotes,
	)
}

func (self *RefreshHelper) setGithubPullRequests(load int64, baseInfo *githubRemoteInfo, branches []*models.Branch, env refreshEnv) {
	if len(branches) == 0 {
		return
	}

	trackingBranches := lo.Filter(branches, func(branch *models.Branch, _ int) bool {
		return branch.IsTrackingRemote()
	})
	branchNames := lo.Map(trackingBranches, func(branch *models.Branch, _ int) string {
		return branch.UpstreamBranch
	})

	prs, err := env.git.GitHub.FetchRecentPRs(branchNames, &baseInfo.serviceInfo, baseInfo.authToken)
	if err != nil {
		self.c.Log.Error("error fetching pull requests from GitHub: " + err.Error())
		return
	}

	self.savePullRequestsToCache(prs, env)

	self.onUIThreadUnlessRepoChanged(env, func() {
		if !self.pullRequestLoads.apply(load) {
			return
		}

		self.c.Model().PullRequests = prs
		// Rebuilding here rather than on the worker means the map is built from
		// the branches and remotes as they are on the UI thread, after their
		// own refreshes' bounces have applied.
		self.rebuildPullRequestsMap()
		// This lands whenever the network call happens to return, and only
		// changes how the branches are rendered, not which one is selected, so
		// it has no business moving the viewport.
		self.c.PostRefreshUpdateWithOptions(self.c.Contexts().Branches,
			types.OnFocusOpts{KeepScrollPosition: true})
	})
}

func (self *RefreshHelper) savePullRequestsToCache(prs []*models.GithubPullRequest, env refreshEnv) {
	// Key the cache by the repo the refresh was started for, not the live one:
	// this runs on a worker, and if the user switched repos while the fetch was
	// in flight, the live instance would file the old repo's pull requests
	// under the new repo's path.
	repoPath := env.git.RepoPaths.RepoPath()
	cached := lo.Map(prs, func(pr *models.GithubPullRequest, _ int) config.CachedPullRequest {
		return config.CachedPullRequest{
			HeadRefName:         pr.HeadRefName,
			Number:              pr.Number,
			Title:               pr.Title,
			State:               pr.State,
			ChecksState:         pr.ChecksState,
			Url:                 pr.Url,
			HeadRepositoryOwner: pr.HeadRepositoryOwner.Login,
		}
	})

	if err := self.c.GetConfig().SaveCachedGithubPullRequests(repoPath, cached); err != nil {
		self.c.Log.Warnf("error saving GitHub pull request cache: %v", err)
	}
}

func (self *RefreshHelper) checkSvnTagStatusAsync(env refreshEnv) {
	// No WithWaitingStatus here: this runs from the regular refresh flow, and
	// nesting a spinner inside it makes the status line flicker on every
	// refresh. Missing refs simply appear once the check finishes.
	self.c.OnWorkerBackground(func(gocui.Task) error {
		svnRemoteName := env.git.Svn.GetSvnRemoteName()

		// Detect refs that exist on the server but haven't been fetched. Do
		// not delete stale local refs here: a partially reachable server must
		// never cause data loss, and a background refresh shouldn't delete
		// refs without the user asking for it.
		missing, err := env.git.Svn.GetMissingRefs("tags")
		if err != nil {
			if env.git.Svn.ShouldNotifyAuthFailure(err) {
				self.onUIThreadUnlessRepoChanged(env, func() {
					self.c.Toast(self.c.Tr.SvnAuthFailedHint)
				})
			}
			return err
		}
		tagsPathsByNamespace := env.git.Svn.GetSvnTagsRefsPathsByNamespace()
		self.onUIThreadUnlessRepoChanged(env, func() {
			refsPrefix := "refs/remotes/" + svnRemoteName + "/"

			existingNames := make(map[string]bool)
			for _, t := range self.c.Model().Tags {
				if t.IsSvnTag() {
					relPath := strings.TrimPrefix(t.FullRefName(), refsPrefix)
					existingNames[relPath] = true
				}
			}
			tagsPaths := tagsPathsByNamespace[svnRemoteName]
			for _, m := range missing {
				if !existingNames[m] {
					self.c.Model().Tags = append(self.c.Model().Tags,
				&models.Tag{
					Name: svnTagDisplayName(m, refsPrefix, tagsPaths),
					Message: "(SVN tag, not fetched)",
					FullRefNameOverride: refsPrefix + m,
					StaleStatus: models.SvnBranchStatusMissing,
				})
				}
			}
			self.c.PostRefreshUpdate(self.c.Contexts().Tags)
		})
		return nil
	})
}

// svnTagDisplayName turns a missing-ref relative path (e.g. "tags/R1.0.0")
// into the tag name shown in the UI ("R1.0.0"), matching the naming used for
// already-fetched SVN tags. tagsPaths are the namespace's tags RefsPaths.
func svnTagDisplayName(relPath, refsPrefix string, tagsPaths []string) string {
	for _, tagsPath := range tagsPaths {
		prefix := strings.TrimPrefix(tagsPath, refsPrefix)
		if prefix == "" || prefix == tagsPath {
			continue
		}
		if strings.HasPrefix(relPath, prefix+"/") {
			return strings.TrimPrefix(relPath, prefix+"/")
		}
	}
	return relPath
}
