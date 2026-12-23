package git_commands

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestCutPoints(t *testing.T) {
	hashPool := &utils.StringPool{}
	commit := func(hash string, parents ...string) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash, Parents: parents})
	}

	// m merges x, which branched off at a
	commits := []*models.Commit{
		commit("m", "a", "x"),
		commit("x", "a"),
		commit("a", "b"),
		commit("b", "c"),
		// y branched off at c and was merged by a commit that isn't in the
		// list; the link from b to c passes it
		commit("y", "c"),
		commit("c"),
	}

	assert.Equal(t, []bool{true, false, true, true, false, true}, cutPoints(commits))
	assert.Equal(t, []bool{true}, cutPoints(commits[4:5]))
}

func TestSpliceLogs(t *testing.T) {
	hashPool := &utils.StringPool{}
	commit := func(hash string, parents ...string) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash, Parents: parents})
	}
	hashes := func(commits []*models.Commit) []string {
		return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Hash() })
	}

	oldCommits := []*models.Commit{commit("h", "m"), commit("m", "a", "x"), commit("x", "a"), commit("a", "b"), commit("b")}

	t.Run("a new commit on top", func(t *testing.T) {
		newCommits := []*models.Commit{commit("n", "h"), commit("h", "m"), commit("m", "a", "x")}
		spliced, newCount, ok := spliceLogs(newCommits, oldCommits)
		assert.True(t, ok)
		assert.Equal(t, []string{"n", "h", "m", "x", "a", "b"}, hashes(spliced))
		assert.Equal(t, 1, newCount)
		assert.Same(t, oldCommits[0], spliced[1])
	})

	t.Run("an amended commit", func(t *testing.T) {
		newCommits := []*models.Commit{commit("h2", "m"), commit("m", "a", "x")}
		spliced, newCount, ok := spliceLogs(newCommits, oldCommits)
		assert.True(t, ok)
		assert.Equal(t, []string{"h2", "m", "x", "a", "b"}, hashes(spliced))
		assert.Equal(t, 1, newCount)
		assert.Same(t, oldCommits[1], spliced[1])
	})

	t.Run("a commit that is a cut point in the new list but not in the old one", func(t *testing.T) {
		// x was rebased onto a and the merge was dropped
		newCommits := []*models.Commit{commit("x2", "a"), commit("a", "b")}
		spliced, newCount, ok := spliceLogs(newCommits, oldCommits)
		assert.True(t, ok)
		assert.Equal(t, []string{"x2", "a", "b"}, hashes(spliced))
		assert.Equal(t, 1, newCount)
	})

	t.Run("no common cut point", func(t *testing.T) {
		newCommits := []*models.Commit{commit("x3", "x"), commit("x", "a")}
		_, _, ok := spliceLogs(newCommits, oldCommits)
		assert.False(t, ok)
	})
}

func logLine(hash string, parents string, decoration string, subject string) string {
	return "+" + strings.Join([]string{hash, "1640826609", "Jesse Duffield", "jesse@example.com", parents, ">", decoration, subject}, "\x00")
}

func TestLoadCommitLog(t *testing.T) {
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}
	unpushedArgs := []string{"rev-list", "refs/heads/main", "^main@{u}"}

	hashPool := &utils.StringPool{}
	getCommits := func(runner *oscommands.FakeCmdObjRunner, previous *CommitLog) ([]*models.Commit, *CommitLog) {
		loader := newCommitLoaderForTest(runner)
		commits, log, more, err := loader.LoadCommitLog(CommitLogOptions{
			RefName:            "HEAD",
			RefForPushedStatus: &models.Branch{Name: "main"},
			MainBranches:       NewMainBranches(loader.Common, loader.cmd),
			HashPool:           hashPool,
		}, 300, previous)
		assert.NoError(t, err)
		assert.Nil(t, more, "all commits are in the first batch")
		runner.CheckForMissingCalls()
		return commits, log
	}
	type commitSummary struct {
		hash   string
		tags   []string
		status models.CommitStatus
	}
	summarize := func(commits []*models.Commit) []commitSummary {
		return lo.Map(commits, func(commit *models.Commit, _ int) commitSummary {
			return commitSummary{hash: commit.Hash(), tags: commit.Tags(), status: commit.Status}
		})
	}

	a := strings.Repeat("a", 40)
	b := strings.Repeat("b", 40)
	c := strings.Repeat("c", 40)
	n := strings.Repeat("d", 40)

	// The first load loads all commits
	firstCommits, firstLog := getCommits(oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, a+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(headArgs, a+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\x00\n", nil).
		ExpectGitArgs(unpushedArgs, a+"\n", nil).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(a, b, "HEAD -> refs/heads/main", "third"),
			logLine(b, c, "", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil),
		nil)
	assert.Equal(t, []commitSummary{
		{hash: a, status: models.StatusUnpushed},
		{hash: b, status: models.StatusPushed},
		{hash: c, status: models.StatusPushed},
	}, summarize(firstCommits))

	// HEAD didn't move, but a tag was added to the second commit, and the
	// first one was pushed. It doesn't load the log again.
	secondCommits, secondLog := getCommits(oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, a+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(headArgs, a+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\x00\nrefs/tags/v1\x00"+b+"\x00\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\x00\nrefs/tags/v1\x00"+b+"\x00\x00\n", nil).
		ExpectGitArgs(unpushedArgs, "", nil).
		ExpectGitArgs(decorationArgs, logLine(b, c, "tag: refs/tags/v1", "second"), nil),
		firstLog)
	assert.Equal(t, []commitSummary{
		{hash: a, status: models.StatusPushed},
		{hash: b, tags: []string{"v1"}, status: models.StatusPushed},
		{hash: c, status: models.StatusPushed},
	}, summarize(secondCommits))
	assert.Same(t, firstCommits[2], secondCommits[2], "a commit that didn't change is reused")
	assert.Equal(t, models.StatusUnpushed, firstCommits[0].Status, "the previous commits are left alone")
	assert.Nil(t, firstCommits[1].Tags(), "the previous commits are left alone")
	assert.Zero(t, secondLog.FirstBatchDuration(), "git log didn't run")

	// A new commit on top. It loads the first commits, and reuses the others
	// from the commit that they have in common on; it stops git from
	// outputting the others.
	thirdCommits, _ := getCommits(oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, n+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(headArgs, n+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+n+"\x00\x00\nrefs/tags/v1\x00"+b+"\x00\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+n+"\x00\x00\nrefs/tags/v1\x00"+b+"\x00\x00\n", nil).
		ExpectGitArgs(unpushedArgs, n+"\n", nil).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(n, a, "HEAD -> refs/heads/main", "fourth"),
			logLine(a, b, "", "third"),
			logLine(b, c, "tag: refs/tags/v1", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil).
		// The decorations of the commits that main pointed to before and after
		ExpectGitArgs(decorationArgs, logLine(a, b, "", "third"), nil),
		secondLog)
	assert.Equal(t, []commitSummary{
		{hash: n, status: models.StatusUnpushed},
		{hash: a, status: models.StatusPushed},
		{hash: b, tags: []string{"v1"}, status: models.StatusPushed},
		{hash: c, status: models.StatusPushed},
	}, summarize(thirdCommits))
	assert.Equal(t, "", thirdCommits[1].ExtraInfo(), "the commit that main pointed to before lost its decoration")
	assert.Same(t, secondCommits[2], thirdCommits[3], "a commit that didn't change is reused")
}

func TestLoadCommitLogOfABranch(t *testing.T) {
	logArgs := []string{"log", "refs/heads/feature", "--topo-order", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}

	hashPool := &utils.StringPool{}
	getCommits := func(runner *oscommands.FakeCmdObjRunner, previous *CommitLog) ([]*models.Commit, *CommitLog) {
		loader := newCommitLoaderForTest(runner)
		commits, log, more, err := loader.LoadCommitLog(CommitLogOptions{
			RefName:      "refs/heads/feature",
			MainBranches: NewMainBranches(loader.Common, loader.cmd),
			HashPool:     hashPool,
		}, 300, previous)
		assert.NoError(t, err)
		assert.Nil(t, more, "all commits are in the first batch")
		runner.CheckForMissingCalls()
		return commits, log
	}
	refsRunner := func(head string, feature string) *oscommands.FakeCmdObjRunner {
		refs := "refs/heads/main\x00" + head + "\x00\x00\nrefs/heads/feature\x00" + feature + "\x00\x00\n"
		return oscommands.NewFakeRunner(t).
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(refsArgs, refs, nil).
			ExpectGitArgs(refsArgs, refs, nil)
	}

	a := strings.Repeat("a", 40)
	b := strings.Repeat("b", 40)
	c := strings.Repeat("c", 40)
	n := strings.Repeat("d", 40)
	m := strings.Repeat("e", 40)
	m2 := strings.Repeat("f", 40)

	firstCommits, firstLog := getCommits(refsRunner(m, a).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(a, b, "feature", "third"),
			logLine(b, c, "", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil),
		nil)
	assert.Equal(t, []string{a, b, c}, commitHashes(firstCommits))

	// HEAD moved, but the branch didn't. It doesn't load the log again; it
	// only loads the decorations of the commits that HEAD pointed to before
	// and after.
	secondCommits, secondLog := getCommits(refsRunner(m2, a).
		ExpectGitArgs(decorationArgs, "", nil),
		firstLog)
	assert.Equal(t, firstCommits, secondCommits)

	// A new commit on the branch. It loads the first commits, and reuses the
	// others from the commit that they have in common on.
	thirdCommits, _ := getCommits(refsRunner(m2, n).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(n, a, "feature", "fourth"),
			logLine(a, b, "", "third"),
			logLine(b, c, "", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil).
		ExpectGitArgs(decorationArgs, logLine(a, b, "", "third"), nil),
		secondLog)
	assert.Equal(t, []string{n, a, b, c}, commitHashes(thirdCommits))
	assert.Same(t, secondCommits[2], thirdCommits[3], "a commit that didn't change is reused")
}

func TestLoadCommitLogReusingTheLogOfAnotherRef(t *testing.T) {
	logArgs := func(refName string) []string {
		return []string{"log", refName, "--topo-order", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}

	hashPool := &utils.StringPool{}
	getCommits := func(runner *oscommands.FakeCmdObjRunner, refName string, previous ...*CommitLog) ([]*models.Commit, *CommitLog) {
		loader := newCommitLoaderForTest(runner)
		commits, log, more, err := loader.LoadCommitLog(CommitLogOptions{
			RefName:      refName,
			MainBranches: NewMainBranches(loader.Common, loader.cmd),
			HashPool:     hashPool,
		}, 300, previous...)
		assert.NoError(t, err)
		assert.Nil(t, more, "all commits are in the first batch")
		runner.CheckForMissingCalls()
		return commits, log
	}
	refsRunner := func(head string, feature string) *oscommands.FakeCmdObjRunner {
		refs := "refs/heads/main\x00" + head + "\x00\x00\nrefs/heads/feature\x00" + feature + "\x00\x00\n"
		return oscommands.NewFakeRunner(t).
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(refsArgs, refs, nil).
			ExpectGitArgs(refsArgs, refs, nil)
	}

	a := strings.Repeat("a", 40)
	b := strings.Repeat("b", 40)
	c := strings.Repeat("c", 40)
	f := strings.Repeat("f", 40)

	headCommits, headLog := getCommits(refsRunner(a, a).
		ExpectGitArgs(logArgs("HEAD"), strings.Join([]string{
			logLine(a, b, "HEAD -> refs/heads/main, refs/heads/feature", "third"),
			logLine(b, c, "", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil),
		"HEAD")

	// The branch points to the commit that HEAD points to, so its log is the
	// same. It doesn't load it.
	featureCommits, _ := getCommits(refsRunner(a, a), "refs/heads/feature", nil, headLog)
	assert.Equal(t, headCommits, featureCommits)

	// The branch has a commit of its own on top of the commits of HEAD. It
	// loads the first commits, and reuses the others from the commit that
	// they have in common on. The commit that the branch pointed to lost its
	// decoration.
	featureCommits, featureLog := getCommits(refsRunner(a, f).
		ExpectGitArgs(logArgs("refs/heads/feature"), strings.Join([]string{
			logLine(f, a, "feature", "fourth"),
			logLine(a, b, "HEAD -> refs/heads/main", "third"),
			logLine(b, c, "", "second"),
			logLine(c, "", "", "first"),
		}, "\n"), nil).
		ExpectGitArgs(decorationArgs, strings.Join([]string{
			logLine(a, b, "HEAD -> refs/heads/main", "third"),
			logLine(f, a, "feature", "fourth"),
		}, "\n"), nil),
		"refs/heads/feature", nil, headLog)
	assert.Equal(t, []string{f, a, b, c}, commitHashes(featureCommits))
	assert.Equal(t, "(HEAD -> main)", featureCommits[1].ExtraInfo())
	assert.Same(t, headCommits[1], featureCommits[2], "a commit of HEAD's log is reused")

	// After checking out the branch, HEAD's log reuses all of the branch's
	// commits
	headCommits, _ = getCommits(refsRunner(f, f).
		ExpectGitArgs(decorationArgs, strings.Join([]string{
			logLine(a, b, "", "third"),
			logLine(f, a, "HEAD -> refs/heads/main, refs/heads/feature", "fourth"),
		}, "\n"), nil),
		"HEAD", headLog, featureLog)
	assert.Equal(t, []string{f, a, b, c}, commitHashes(headCommits))
	assert.Same(t, featureCommits[2], headCommits[2], "a commit of the branch's log is reused")
}

func TestDivergenceLog(t *testing.T) {
	logArgs := func(side string) []string {
		return []string{
			"log", "refs/heads/main...refs/remotes/origin/main", "--topo-order", "--oneline", prettyFormat, decorateFull,
			"--abbrev=40", "--no-show-signature", "--left-right", side, "--",
		}
	}
	line := func(hash string, parent string, side string, subject string) string {
		return "+" + strings.Join([]string{hash, "1640826609", "Jesse Duffield", "jesse@example.com", parent, side, "", subject}, "\x00")
	}
	r1, r2 := strings.Repeat("1", 40), strings.Repeat("2", 40)
	l1, l2 := strings.Repeat("3", 40), strings.Repeat("4", 40)
	base := strings.Repeat("0", 40)

	// git outputs the remote commits first, and then the local ones
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs(logArgs("--right-only"), strings.Join([]string{line(r2, r1, ">", "remote 2"), line(r1, base, ">", "remote 1")}, "\n"), nil).
		ExpectGitArgs(logArgs("--left-only"), strings.Join([]string{line(l2, l1, "<", "local 2"), line(l1, base, "<", "local 1")}, "\n"), nil)
	loader := newCommitLoaderForTest(runner)
	type commitSummary struct {
		hash       string
		divergence models.Divergence
	}
	summarize := func(commits []*models.Commit) []commitSummary {
		return lo.Map(commits, func(commit *models.Commit, _ int) commitSummary {
			return commitSummary{hash: commit.Hash(), divergence: commit.Divergence}
		})
	}

	commits, log, more, err := loader.LoadCommitLog(CommitLogOptions{
		RefName:                 "refs/heads/main",
		RefToShowDivergenceFrom: "refs/remotes/origin/main",
		MainBranches:            NewMainBranches(loader.Common, loader.cmd),
		HashPool:                &utils.StringPool{},
	}, 3)
	assert.NoError(t, err)
	assert.Equal(t, []commitSummary{
		{hash: r2, divergence: models.DivergenceRight},
		{hash: r1, divergence: models.DivergenceRight},
		{hash: l2, divergence: models.DivergenceLeft},
	}, summarize(commits))
	assert.True(t, log.HasMoreToLoad())

	extended := log
	err = more.Continue(make(chan struct{}), func(next *CommitLog) { extended = next })
	assert.NoError(t, err)
	assert.Equal(t, []commitSummary{
		{hash: r2, divergence: models.DivergenceRight},
		{hash: r1, divergence: models.DivergenceRight},
		{hash: l2, divergence: models.DivergenceLeft},
		{hash: l1, divergence: models.DivergenceLeft},
	}, summarize(extended.Commits()))
	runner.CheckForMissingCalls()
}

func TestContinueLog(t *testing.T) {
	hashes, lines := linearLog(5)
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}
	logArgs := func(ref string, extra ...string) []string {
		return slices.Concat([]string{"log", ref, "--topo-order", "--oneline", prettyFormat, decorateFull, "--abbrev=40"},
			extra, []string{"--no-show-signature", "--"})
	}

	hashPool := &utils.StringPool{}
	// loadLog loads the log with runner, expecting git log to output the given
	// lines if they aren't nil
	loadLog := func(runner *oscommands.FakeCmdObjRunner, logLines []string, previous *CommitLog) (*CommitLog, *CommitLogContinuation) {
		runner.
			ExpectGitArgs(headArgs, hashes[0]+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(headArgs, hashes[0]+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(refsArgs, "", nil).
			ExpectGitArgs(refsArgs, "", nil)
		if logLines != nil {
			runner.ExpectGitArgs(logArgs("HEAD"), strings.Join(logLines, "\n"), nil)
		}
		loader := newCommitLoaderForTest(runner)
		_, log, more, err := loader.LoadCommitLog(CommitLogOptions{
			RefName:      "HEAD",
			MainBranches: NewMainBranches(loader.Common, loader.cmd),
			HashPool:     hashPool,
		}, 2, previous)
		assert.NoError(t, err)
		return log, more
	}
	continueLog := func(more *CommitLogContinuation, log *CommitLog) (*CommitLog, error) {
		last := log
		err := more.Continue(make(chan struct{}), func(extended *CommitLog) {
			last = extended
		})
		return last, err
	}

	t.Run("continue the git log of the first batch", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t)
		log, more := loadLog(runner, lines, nil)
		assert.Equal(t, hashes[:2], commitHashes(log.Commits()))
		assert.True(t, log.HasMoreToLoad())

		extended, err := continueLog(more, log)
		assert.NoError(t, err)
		assert.Equal(t, hashes, commitHashes(extended.Commits()))
		assert.False(t, extended.HasMoreToLoad())
		assert.Equal(t, hashes[:2], commitHashes(log.Commits()), "the first log is left alone")
		runner.CheckForMissingCalls()
	})

	t.Run("continue a log that was still loading", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t)
		log, more := loadLog(runner, lines, nil)
		more.Stop()

		// HEAD didn't move, so it reuses all commits
		log, more = loadLog(runner, nil, log)
		assert.Equal(t, hashes[:2], commitHashes(log.Commits()))
		assert.True(t, log.HasMoreToLoad())

		// Git starts at the first commit of the log, and outputs the last one
		// again for the check
		runner.ExpectGitArgs(logArgs(hashes[0], "--skip=1"), strings.Join(lines[1:], "\n"), nil)
		extended, err := continueLog(more, log)
		assert.NoError(t, err)
		assert.Equal(t, hashes, commitHashes(extended.Commits()))
		runner.CheckForMissingCalls()
	})

	t.Run("git outputs the commits in a different order", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t)
		log, more := loadLog(runner, lines, nil)
		more.Stop()
		log, more = loadLog(runner, nil, log)

		runner.ExpectGitArgs(logArgs(hashes[0], "--skip=1"), strings.Join([]string{lines[3], lines[1]}, "\n"), nil)
		_, err := continueLog(more, log)
		assert.Equal(t, ErrCommitLogChanged, err)
		runner.CheckForMissingCalls()
	})
}

func TestLoadCommitLogOfAllBranches(t *testing.T) {
	hashes, lines := linearLog(3)
	logArgs := []string{"log", "HEAD", "--topo-order", "--branches", "--remotes", "--tags", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}
	branchesArgs := []string{"for-each-ref", "--format=%(refname)%00%(upstream)", "refs/heads", "refs/remotes"}
	resolveHeadArgs := []string{"rev-parse", "--verify", "--quiet", "HEAD^{commit}"}
	otherBranchesArgs := []string{"rev-list", "--branches", "--remotes", "--tags", "^" + hashes[0]}
	newCommitsArgs := []string{"log", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}

	head := hashes[0] + "\nrefs/heads/main\n"
	refs := "refs/heads/main\x00" + hashes[0] + "\x00\x00\n"
	movedRefs := refs + "refs/heads/other\x00" + hashes[1] + "\x00\x00\n"

	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(resolveHeadArgs, hashes[0]+"\n", nil).
		ExpectGitArgs(otherBranchesArgs, "", nil).
		ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil)
	loader := newCommitLoaderForTest(runner)
	opts := CommitLogOptions{
		RefName:      "HEAD",
		OtherRefs:    AllBranchesAndTags,
		MainBranches: NewMainBranches(loader.Common, loader.cmd),
		HashPool:     &utils.StringPool{},
	}
	commits, log, more, err := loader.LoadCommitLog(opts, 300, nil)
	assert.NoError(t, err)
	assert.Nil(t, more)
	assert.Equal(t, hashes, commitHashes(commits))
	runner.CheckForMissingCalls()

	// If no ref moved, it reuses all commits, without running git log or
	// looking for the commits of other branches again
	runner.
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil)
	reusedCommits, reusedLog, _, err := loader.LoadCommitLog(opts, 300, log)
	assert.NoError(t, err)
	assert.Equal(t, hashes, commitHashes(reusedCommits))
	assert.Equal(t, hashes[0], reusedLog.RefHash())
	runner.CheckForMissingCalls()

	// If a ref moved, it updates the log in place. It loads only the commits
	// that the log didn't have, of which there are none here, and the
	// decorations of the commit that the new ref points to.
	runner.
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, movedRefs, nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(resolveHeadArgs, hashes[0]+"\n", nil).
		ExpectGitArgs(otherBranchesArgs, "", nil).
		ExpectGitArgs(newCommitsArgs, "", nil).
		ExpectGitArgs(decorationArgs, logLine(hashes[1], hashes[2], "refs/heads/other", "subject"), nil).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, movedRefs, nil)
	commits, _, _, err = loader.LoadCommitLog(opts, 300, reusedLog)
	assert.NoError(t, err)
	assert.Equal(t, hashes, commitHashes(commits))
	assert.Same(t, reusedLog.Commits()[0], commits[0])
	assert.Equal(t, "other", commits[1].Decorations()[0].Name)
	assert.Same(t, reusedLog.Commits()[2], commits[2])
	runner.CheckForMissingCalls()

	// It continues a reused log that was still loading at all refs again,
	// not at the first commit of the log
	runner.
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(resolveHeadArgs, hashes[0]+"\n", nil).
		ExpectGitArgs(otherBranchesArgs, "", nil).
		ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil)
	truncatedLog, more, err := func() (*CommitLog, *CommitLogContinuation, error) {
		_, log, more, err := loader.LoadCommitLog(opts, 2, nil)
		return log, more, err
	}()
	assert.NoError(t, err)
	more.Stop()
	runner.
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(headArgs, head, nil).
		ExpectGitArgs(refsArgs, refs, nil)
	_, reusedTruncatedLog, more, err := loader.LoadCommitLog(opts, 2, truncatedLog)
	assert.NoError(t, err)
	assert.Equal(t, hashes[:2], commitHashes(reusedTruncatedLog.Commits()))
	restartArgs := []string{"log", "HEAD", "--topo-order", "--branches", "--remotes", "--tags", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--skip=1", "--no-show-signature", "--"}
	runner.ExpectGitArgs(restartArgs, strings.Join(lines[1:], "\n"), nil)
	extended := reusedTruncatedLog
	err = more.Continue(make(chan struct{}), func(log *CommitLog) { extended = log })
	assert.NoError(t, err)
	assert.Equal(t, hashes, commitHashes(extended.Commits()))
	runner.CheckForMissingCalls()

	// It doesn't reuse the log of a single ref for a log of all branches, nor
	// the other way round
	singleRefOpts := opts
	singleRefOpts.OtherRefs = OtherRefs{}
	assert.False(t, reusedLog.isReusableFor(singleRefOpts, "topo-order", nil))
}

func TestLoadCommitLogMarksCommitsOfOtherBranches(t *testing.T) {
	onBranch := strings.Repeat("a", 40)
	onOtherBranch := strings.Repeat("b", 40)
	base := strings.Repeat("c", 40)
	lines := []string{
		logLine(onOtherBranch, base, "refs/heads/other", "on other branch"),
		logLine(onBranch, base, "HEAD -> refs/heads/main", "on branch"),
		logLine(base, "", "", "base"),
	}
	logArgs := []string{"log", "HEAD", "--topo-order", "--branches", "--remotes", "--tags", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	branchesArgs := []string{"for-each-ref", "--format=%(refname)%00%(upstream)", "refs/heads", "refs/remotes"}
	resolveHeadArgs := []string{"rev-parse", "--verify", "--quiet", "HEAD^{commit}"}
	otherBranchesArgs := []string{"rev-list", "--branches", "--remotes", "--tags", "^" + onBranch}

	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}

	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, onBranch+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "", nil).
		ExpectGitArgs(headArgs, onBranch+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "", nil).
		ExpectGitArgs(branchesArgs, "", nil).
		ExpectGitArgs(resolveHeadArgs, onBranch+"\n", nil).
		ExpectGitArgs(otherBranchesArgs, onOtherBranch+"\n", nil).
		ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
	loader := newCommitLoaderForTest(runner)
	opts := CommitLogOptions{
		RefName:      "HEAD",
		OtherRefs:    AllBranchesAndTags,
		MainBranches: NewMainBranches(loader.Common, loader.cmd),
		HashPool:     &utils.StringPool{},
	}
	notOnCurrentBranch := func(commits []*models.Commit) []bool {
		return lo.Map(commits, func(commit *models.Commit, _ int) bool { return commit.NotOnCurrentBranch })
	}

	// The first two commits come with the first batch, the last one later
	commits, log, more, err := loader.LoadCommitLog(opts, 2, nil)
	assert.NoError(t, err)
	assert.Equal(t, []bool{true, false}, notOnCurrentBranch(commits))
	assert.Equal(t, onBranch, log.RefHash())

	err = more.Continue(make(chan struct{}), func(extended *CommitLog) { log = extended })
	assert.NoError(t, err)
	assert.Equal(t, []bool{true, false, false}, notOnCurrentBranch(log.Commits()))
	runner.CheckForMissingCalls()
}

func TestFirstBatchTruncated(t *testing.T) {
	hashes, lines := linearLog(5)
	n := strings.Repeat("n", 40)
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature", "--"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, decorateFull, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}

	hashPool := &utils.StringPool{}
	loadLog := func(runner *oscommands.FakeCmdObjRunner, head string, previous *CommitLog) (*CommitLog, *CommitLogContinuation) {
		runner.
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(headArgs, head+"\nrefs/heads/main\n", nil).
			ExpectGitArgs(refsArgs, "", nil).
			ExpectGitArgs(refsArgs, "", nil)
		loader := newCommitLoaderForTest(runner)
		_, log, more, err := loader.LoadCommitLog(CommitLogOptions{
			RefName:      "HEAD",
			MainBranches: NewMainBranches(loader.Common, loader.cmd),
			HashPool:     hashPool,
		}, 2, previous)
		assert.NoError(t, err)
		runner.CheckForMissingCalls()
		return log, more
	}

	runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
	log, more := loadLog(runner, hashes[0], nil)
	assert.True(t, log.FirstBatchTruncated())
	err := more.Continue(make(chan struct{}), func(extended *CommitLog) { log = extended })
	assert.NoError(t, err)
	assert.False(t, log.HasMoreToLoad())

	// HEAD didn't move, so it reuses all commits, and git log doesn't run
	reused, _ := loadLog(oscommands.NewFakeRunner(t), hashes[0], log)
	assert.False(t, reused.FirstBatchTruncated())

	// A new commit on top. Git log has more commits after the first batch,
	// even though the earlier log that it reuses the others from was loaded
	// completely.
	runner = oscommands.NewFakeRunner(t).
		ExpectGitArgs(logArgs, strings.Join(append([]string{logLine(n, hashes[0], "", "subject")}, lines...), "\n"), nil).
		// The decorations of the commit that HEAD pointed to before
		ExpectGitArgs(decorationArgs, lines[0], nil)
	spliced, _ := loadLog(runner, n, log)
	assert.Equal(t, append([]string{n}, hashes...), commitHashes(spliced.Commits()))
	assert.False(t, spliced.HasMoreToLoad())
	assert.True(t, spliced.FirstBatchTruncated())
}

// TestUpdateLogOfSeveralRefs runs git in a real repository, and checks that a
// log of several refs that LoadCommitLog updates in place is the same as one
// that it loads afresh
func TestUpdateLogOfSeveralRefs(t *testing.T) {
	// base - f1 - f2 (feature, checked out)
	//     \
	//      m1 - m2 (main)
	//        \
	//         o1 (other)
	setup := func(repo gitRepo) {
		repo.t.Helper()
		repo.git("init", "--quiet", "--initial-branch=main")
		repo.commitAt("base", 1)
		repo.git("checkout", "--quiet", "-b", "feature")
		repo.commitAt("f1", 2)
		repo.commitAt("f2", 3)
		repo.git("checkout", "--quiet", "main")
		repo.commitAt("m1", 4)
		repo.commitAt("m2", 5)
		repo.git("checkout", "--quiet", "-b", "other", "HEAD~")
		repo.commitAt("o1", 6)
		repo.git("checkout", "--quiet", "feature")
	}

	// A remote branch and a tag, each with a commit that no local branch has
	addRemoteBranchAndTag := func(repo gitRepo) {
		repo.t.Helper()
		remoteCommit := strings.TrimSpace(repo.git("commit-tree", "-p", "main", "-m", "remote", "main^{tree}"))
		repo.git("update-ref", "refs/remotes/origin/main", remoteCommit)
		taggedCommit := strings.TrimSpace(repo.git("commit-tree", "-p", "other", "-m", "tagged", "other^{tree}"))
		repo.git("tag", "--annotate", "--message", "annotated", "annotated", taggedCommit)
	}

	// A remote branch origin/<branch> with a commit on top of branch
	addRemoteBranch := func(repo gitRepo, branch string) {
		repo.t.Helper()
		if !strings.Contains(repo.git("remote"), "origin") {
			repo.git("remote", "add", "origin", "https://example.com/repo.git")
		}
		remoteCommit := strings.TrimSpace(repo.git("commit-tree", "-p", branch, "-m", "remote "+branch, branch+"^{tree}"))
		repo.git("update-ref", "refs/remotes/origin/"+branch, remoteCommit)
	}
	localBranchesAndUpstreams := &OtherRefs{LocalBranches: true, UpstreamsOfLocalBranches: true}

	scenarios := []struct {
		name string
		// Called after setup, before the log is loaded the first time
		prepare func(repo gitRepo)
		order   string
		// The other refs of the log before and after the change, if they
		// aren't all branches and tags
		otherRefsBefore *OtherRefs
		otherRefsAfter  *OtherRefs
		change          func(repo gitRepo)
		// Whether LoadCommitLog updates the log in place, rather than loading
		// it afresh
		inPlace bool
	}{
		{
			// With the newest commit, feature comes first in the log now
			name:    "commit",
			change:  func(repo gitRepo) { repo.commitAt("f3", 7) },
			inPlace: true,
		},
		{
			name: "amend",
			change: func(repo gitRepo) {
				repo.commitAt("f2 amended", 7, "--amend")
			},
			inPlace: true,
		},
		{
			name:    "check out another branch",
			change:  func(repo gitRepo) { repo.git("checkout", "--quiet", "other") },
			inPlace: true,
		},
		{
			name:    "detach HEAD below the tip of the branch",
			change:  func(repo gitRepo) { repo.git("checkout", "--quiet", "--detach", "HEAD~") },
			inPlace: true,
		},
		{
			name: "delete a branch",
			change: func(repo gitRepo) {
				repo.git("branch", "--quiet", "--delete", "--force", "other")
			},
			inPlace: true,
		},
		{
			name: "add tags",
			change: func(repo gitRepo) {
				repo.git("tag", "lightweight", "main~")
				repo.git("tag", "--annotate", "--message", "annotated", "annotated", "other")
			},
			inPlace: true,
		},
		{
			name: "fetch a remote branch",
			change: func(repo gitRepo) {
				remoteCommit := strings.TrimSpace(repo.git("commit-tree", "-p", "main", "-m", "remote", "main^{tree}"))
				repo.git("update-ref", "refs/remotes/origin/main", remoteCommit)
			},
			inPlace: true,
		},
		{
			name:    "commit with author-date-order",
			order:   "author-date-order",
			change:  func(repo gitRepo) { repo.commitAt("f3", 7) },
			inPlace: true,
		},
		{
			// git log sorts all commits by their committer dates, which we
			// don't load
			name:    "commit with date-order",
			order:   "date-order",
			change:  func(repo gitRepo) { repo.commitAt("f3", 7) },
			inPlace: false,
		},
		{
			name: "fetch more commits than it loads for an update in place",
			change: func(repo gitRepo) {
				script := strings.Builder{}
				for i := range maxCommitsToAddInPlace + 1 {
					fmt.Fprintf(&script, "commit refs/remotes/origin/main\ncommitter C <c@example.com> %d +0000\ndata 0\n", 1_700_000_000+i)
					if i == 0 {
						fmt.Fprintf(&script, "from %s\n", strings.TrimSpace(repo.git("rev-parse", "main")))
					}
				}
				repo.gitWithStdin(script.String(), "fast-import", "--quiet")
			},
			inPlace: false,
		},
		{
			name:            "show more kinds of refs",
			prepare:         addRemoteBranchAndTag,
			otherRefsBefore: &OtherRefs{LocalBranches: true},
			inPlace:         true,
		},
		{
			name:           "show fewer kinds of refs",
			prepare:        addRemoteBranchAndTag,
			otherRefsAfter: &OtherRefs{LocalBranches: true},
			inPlace:        true,
		},
		{
			name:            "set an upstream",
			prepare:         func(repo gitRepo) { addRemoteBranch(repo, "other") },
			otherRefsBefore: localBranchesAndUpstreams,
			otherRefsAfter:  localBranchesAndUpstreams,
			change: func(repo gitRepo) {
				repo.git("branch", "--quiet", "--set-upstream-to=origin/other", "other")
			},
			inPlace: true,
		},
		{
			name:            "show a given ref",
			prepare:         addRemoteBranchAndTag,
			otherRefsBefore: &OtherRefs{LocalBranches: true},
			otherRefsAfter:  &OtherRefs{LocalBranches: true, Refs: []string{"refs/tags/annotated"}},
			inPlace:         true,
		},
		{
			name: "show the upstream of the checked-out branch",
			prepare: func(repo gitRepo) {
				addRemoteBranch(repo, "feature")
				repo.git("branch", "--quiet", "--set-upstream-to=origin/feature", "feature")
			},
			otherRefsBefore: &OtherRefs{LocalBranches: true},
			otherRefsAfter:  &OtherRefs{LocalBranches: true, UpstreamOf: "refs/heads/feature"},
			inPlace:         true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			loader, repo := newCommitLoaderForGitRepoTest(t)
			loader.UserConfig().Git.Log.Order = lo.CoalesceOrEmpty(s.order, "topo-order")
			loader.UserConfig().Git.MainBranches = []string{"main"}
			setup(repo)
			if s.prepare != nil {
				s.prepare(repo)
			}
			opts := CommitLogOptions{
				RefName:      "HEAD",
				OtherRefs:    AllBranchesAndTags,
				MainBranches: NewMainBranches(loader.Common, loader.cmd),
				HashPool:     &utils.StringPool{},
			}
			previousOpts := opts
			if s.otherRefsBefore != nil {
				previousOpts.OtherRefs = *s.otherRefsBefore
			}
			if s.otherRefsAfter != nil {
				opts.OtherRefs = *s.otherRefsAfter
			}
			_, previous, more, err := loader.LoadCommitLog(previousOpts, 300, nil)
			assert.NoError(t, err)
			assert.Nil(t, more)

			if s.change != nil {
				s.change(repo)
			}

			// The first batch has all commits if it loads the log afresh
			_, updated, more, err := loader.LoadCommitLog(opts, 20_000, previous)
			assert.NoError(t, err)
			assert.Nil(t, more)
			_, loaded, _, err := loader.LoadCommitLog(opts, 20_000, nil)
			assert.NoError(t, err)
			assert.Equal(t, summarizeCommitsOfAllBranches(loaded.Commits()), summarizeCommitsOfAllBranches(updated.Commits()))
			assert.Equal(t, loaded.RefHash(), updated.RefHash())

			reused := lo.CountBy(updated.Commits(), func(commit *models.Commit) bool {
				return slices.Contains(previous.Commits(), commit)
			})
			if s.inPlace {
				assert.Positive(t, reused, "it reuses the commits that didn't change")
			} else {
				assert.Zero(t, reused, "it loads the log afresh")
			}
		})
	}

	t.Run("a log that is still loading", func(t *testing.T) {
		loader, repo := newCommitLoaderForGitRepoTest(t)
		setup(repo)
		opts := CommitLogOptions{
			RefName:      "HEAD",
			OtherRefs:    AllBranchesAndTags,
			MainBranches: NewMainBranches(loader.Common, loader.cmd),
			HashPool:     &utils.StringPool{},
		}
		_, previous, more, err := loader.LoadCommitLog(opts, 2, nil)
		assert.NoError(t, err)
		more.Stop()

		repo.commitAt("f3", 7)

		// The commits that it doesn't have yet may be among those that the
		// log doesn't have anymore, so it loads the log afresh
		_, updated, more, err := loader.LoadCommitLog(opts, 300, previous)
		assert.NoError(t, err)
		assert.Nil(t, more)
		assert.Equal(t, []string{"f3", "f2", "f1", "o1", "m2", "m1", "base"},
			lo.Map(updated.Commits(), func(commit *models.Commit, _ int) string { return commit.Name }))
		assert.False(t, lo.SomeBy(updated.Commits(), func(commit *models.Commit) bool {
			return slices.Contains(previous.Commits(), commit)
		}))
	})
}

// commitAt makes an empty commit whose author and committer dates are the
// given number of days after a fixed date
func (self gitRepo) commitAt(message string, day int, extraArgs ...string) {
	self.t.Helper()
	date := fmt.Sprintf("%d +0000", 1_600_000_000+day*86400)
	cmd := exec.Command("git", append([]string{"commit", "--quiet", "--allow-empty", "--message", message}, extraArgs...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	output, err := cmd.CombinedOutput()
	if !assert.NoError(self.t, err, string(output)) {
		self.t.FailNow()
	}
}

type commitOfAllBranchesSummary struct {
	name               string
	decorations        []models.Decoration
	tags               []string
	status             models.CommitStatus
	notOnCurrentBranch bool
}

func summarizeCommitsOfAllBranches(commits []*models.Commit) []commitOfAllBranchesSummary {
	return lo.Map(commits, func(commit *models.Commit, _ int) commitOfAllBranchesSummary {
		return commitOfAllBranchesSummary{
			name:               commit.Hash() + " " + commit.Name,
			decorations:        commit.Decorations(),
			tags:               commit.Tags(),
			status:             commit.Status,
			notOnCurrentBranch: commit.NotOnCurrentBranch,
		}
	})
}
