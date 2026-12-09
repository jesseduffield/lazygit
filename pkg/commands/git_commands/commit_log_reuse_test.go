package git_commands

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func logLine(hash string, parents string, decoration string, subject string) string {
	return "+" + strings.Join([]string{hash, "1640826609", "Jesse Duffield", "jesse@example.com", parents, ">", decoration, subject}, "\x00")
}

func TestGetCommitsReusing(t *testing.T) {
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature", "--"}
	decorationArgs := []string{"log", "--no-walk=unsorted", "--stdin", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature"}
	headArgs := []string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}
	refsArgs := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)"}
	unpushedArgs := []string{"rev-list", "refs/heads/main", "^main@{u}"}

	hashPool := &utils.StringPool{}
	getCommits := func(runner *oscommands.FakeCmdObjRunner, previous *CommitLog) ([]*models.Commit, *CommitLog) {
		cmn := common.NewDummyCommon()
		cmn.UserConfig().Git.Log.Order = "topo-order"
		cmn.UserConfig().Git.MainBranches = []string{}
		cmd := oscommands.NewDummyCmdObjBuilder(runner)
		loader := &CommitLoader{
			Common:              cmn,
			cmd:                 cmd,
			getWorkingTreeState: func() models.WorkingTreeState { return models.WorkingTreeState{} },
			readFile:            func(filename string) ([]byte, error) { return []byte(""), nil },
			walkFiles:           func(root string, fn filepath.WalkFunc) error { return nil },
		}
		commits, log, err := loader.GetCommitsReusing(GetCommitsOptions{
			RefName:            "HEAD",
			RefForPushedStatus: &models.Branch{Name: "main"},
			MainBranches:       NewMainBranches(cmn, cmd),
			HashPool:           hashPool,
		}, previous)
		assert.NoError(t, err)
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
	secondCommits, _ := getCommits(oscommands.NewFakeRunner(t).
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
}
