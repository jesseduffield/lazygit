package git_commands

import (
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
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature", "--"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)"}
	unpushedArgs := []string{"rev-list", "refs/heads/main", "^main@{u}"}

	hashPool := &utils.StringPool{}
	getCommits := func(runner *oscommands.FakeCmdObjRunner, previous *CommitLog) ([]*models.Commit, *CommitLog) {
		loader := newCommitLoaderForTest(runner)
		commits, log, more, err := loader.LoadCommitLog(GetCommitsOptions{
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
			return commitSummary{hash: commit.Hash(), tags: commit.Tags, status: commit.Status}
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
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\n", nil).
		ExpectGitArgs(unpushedArgs, a+"\n", nil).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(a, b, "HEAD -> main", "third"),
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
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\nrefs/tags/v1\x00"+b+"\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+a+"\x00\nrefs/tags/v1\x00"+b+"\x00\n", nil).
		ExpectGitArgs(unpushedArgs, "", nil).
		ExpectGitArgs(decorationArgs, logLine(b, c, "tag: v1", "second"), nil),
		firstLog)
	assert.Equal(t, []commitSummary{
		{hash: a, status: models.StatusPushed},
		{hash: b, tags: []string{"v1"}, status: models.StatusPushed},
		{hash: c, status: models.StatusPushed},
	}, summarize(secondCommits))
	assert.Same(t, firstCommits[2], secondCommits[2], "a commit that didn't change is reused")
	assert.Equal(t, models.StatusUnpushed, firstCommits[0].Status, "the previous commits are left alone")
	assert.Nil(t, firstCommits[1].Tags, "the previous commits are left alone")

	// A new commit on top. It loads the first commits, and reuses the others
	// from the commit that they have in common on; it stops git from
	// outputting the others.
	thirdCommits, _ := getCommits(oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, n+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(headArgs, n+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+n+"\x00\nrefs/tags/v1\x00"+b+"\x00\n", nil).
		ExpectGitArgs(refsArgs, "refs/heads/main\x00"+n+"\x00\nrefs/tags/v1\x00"+b+"\x00\n", nil).
		ExpectGitArgs(unpushedArgs, n+"\n", nil).
		ExpectGitArgs(logArgs, strings.Join([]string{
			logLine(n, a, "HEAD -> main", "fourth"),
			logLine(a, b, "", "third"),
			logLine(b, c, "tag: v1", "second"),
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
	assert.Equal(t, "", thirdCommits[1].ExtraInfo, "the commit that main pointed to before lost its decoration")
	assert.Same(t, secondCommits[2], thirdCommits[3], "a commit that didn't change is reused")
}

func TestContinueLog(t *testing.T) {
	hashes, lines := linearLog(5)
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)"}
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature", "--"}

	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs(headArgs, hashes[0]+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(headArgs, hashes[0]+"\nrefs/heads/main\n", nil).
		ExpectGitArgs(refsArgs, "", nil).
		ExpectGitArgs(refsArgs, "", nil).
		ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
	loader := newCommitLoaderForTest(runner)
	_, log, more, err := loader.LoadCommitLog(GetCommitsOptions{
		RefName:      "HEAD",
		MainBranches: NewMainBranches(loader.Common, loader.cmd),
		HashPool:     &utils.StringPool{},
	}, 2, nil)
	assert.NoError(t, err)
	assert.Equal(t, hashes[:2], commitHashes(log.Commits()))
	assert.True(t, log.HasMoreToLoad())

	// The continuation goes on with the git log of the first batch
	last := log
	err = more.Continue(make(chan struct{}), func(extended *CommitLog) {
		last = extended
	})
	assert.NoError(t, err)
	assert.Equal(t, hashes, commitHashes(last.Commits()))
	assert.False(t, last.HasMoreToLoad())
	assert.Equal(t, hashes[:2], commitHashes(log.Commits()), "the first log is left alone")
	runner.CheckForMissingCalls()
}

func TestLoadCommitLogThatCantReuseCommits(t *testing.T) {
	hashes, lines := linearLog(3)
	logArgs := []string{"log", "HEAD", "--topo-order", "--all", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature", "--"}

	// It doesn't ask git what the refs point to, because it can't reuse the
	// commits of the log anyway
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
	loader := newCommitLoaderForTest(runner)
	opts := GetCommitsOptions{
		RefName:      "HEAD",
		All:          true,
		MainBranches: NewMainBranches(loader.Common, loader.cmd),
		HashPool:     &utils.StringPool{},
	}
	commits, log, more, err := loader.LoadCommitLog(opts, 300, nil)
	assert.NoError(t, err)
	assert.Nil(t, more)
	assert.Equal(t, hashes, commitHashes(commits))

	// Nor does it reuse them
	runner.ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
	commits, _, _, err = loader.LoadCommitLog(opts, 300, log)
	assert.NoError(t, err)
	assert.Equal(t, hashes, commitHashes(commits))
	runner.CheckForMissingCalls()
}
