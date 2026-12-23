package git_commands

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gittest"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// TestSortLikeGitLog compares the order of sortLikeGitLog with the one of git
// log itself, in repositories with random histories. It fails if a version of
// git sorts the commits of a log differently.
func TestSortLikeGitLog(t *testing.T) {
	for seed := range 8 {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(uint64(seed), 0))
			loader, repo := newCommitLoaderForGitRepoTest(t)
			createRandomHistory(repo, rng)
			refTargets, err := loader.getRefTargets()
			assert.NoError(t, err)
			startPoints := refTargets.startPoints("HEAD", AllBranchesAndTags)

			commits := loadCommitsOfAllBranches(repo)
			// sortLikeGitLog doesn't care about the order of its input
			rng.Shuffle(len(commits), func(i, j int) { commits[i], commits[j] = commits[j], commits[i] })

			compare := func() {
				t.Helper()
				for _, order := range []string{"topo-order", "author-date-order"} {
					expected := strings.Fields(repo.git("log", "HEAD", "--"+order, "--branches", "--remotes", "--tags", "--format=%H"))
					sorted, ok, err := loader.sortLikeGitLog(commits, order, startPoints)
					assert.NoError(t, err)
					assert.True(t, ok)
					assert.Equal(t, expected, commitHashes(sorted), order)
				}
			}

			compare()

			// With a commit-graph, git log outputs the commits as it goes, with
			// another algorithm
			repo.git("commit-graph", "write", "--reachable")
			compare()

			// We don't load the committer dates that git log sorts by
			_, ok, err := loader.sortLikeGitLog(commits, "date-order", startPoints)
			assert.NoError(t, err)
			assert.False(t, ok)
		})
	}
}

func TestSortLikeGitLogWithNestedTag(t *testing.T) {
	loader, repo := newCommitLoaderForGitRepoTest(t)
	repo.git("init", "--quiet", "--initial-branch=main")
	repo.git("commit", "--quiet", "--allow-empty", "--message", "base")
	repo.git("commit", "--quiet", "--allow-empty", "--message", "on main")
	repo.git("checkout", "--quiet", "--detach", "HEAD~")
	repo.git("commit", "--quiet", "--allow-empty", "--message", "tagged")
	repo.git("tag", "--annotate", "--message", "inner", "inner")
	repo.git("tag", "--annotate", "--message", "outer", "outer", "inner")
	repo.git("tag", "--delete", "inner")
	repo.git("checkout", "--quiet", "main")
	refTargets, err := loader.getRefTargets()
	assert.NoError(t, err)

	// "tagged" is only reachable through the tag that outer points to.
	// Older versions of git peel only one tag for refTargets, so it isn't
	// among the start points then, and sortLikeGitLog can't tell where it
	// goes.
	commits := loadCommitsOfAllBranches(repo)
	assert.Len(t, commits, 3)
	sorted, ok, err := loader.sortLikeGitLog(commits, "topo-order", refTargets.startPoints("HEAD", AllBranchesAndTags))
	assert.NoError(t, err)
	if ok {
		expected := strings.Fields(repo.git("log", "HEAD", "--topo-order", "--branches", "--remotes", "--tags", "--format=%H"))
		assert.Equal(t, expected, commitHashes(sorted))
	}
}

// newCommitLoaderForGitRepoTest returns a CommitLoader that runs git in a new
// empty directory, which is the working directory for the rest of the test,
// and a gitRepo for that directory
func newCommitLoaderForGitRepoTest(t *testing.T) (*CommitLoader, gitRepo) {
	t.Helper()
	// Keep the user's git config out of the test
	globalConfig := repoFixture{t: t, dir: t.TempDir()}.writeFile("gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", globalConfig)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Author")
	t.Setenv("GIT_AUTHOR_EMAIL", "author@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Committer")
	t.Setenv("GIT_COMMITTER_EMAIL", "committer@example.com")
	gittest.UnsetGitRepoEnvVars(t)
	t.Chdir(t.TempDir())

	loader := &CommitLoader{
		Common: common.NewDummyCommon(),
		cmd:    oscommands.NewDummyOSCommand().Cmd,
	}
	return loader, gitRepo{t: t}
}

// gitRepo runs git in the working directory of a test
type gitRepo struct {
	t *testing.T
}

// git runs git with args, and returns its output
func (self gitRepo) git(args ...string) string {
	self.t.Helper()
	return self.gitWithStdin("", args...)
}

func (self gitRepo) gitWithStdin(stdin string, args ...string) string {
	self.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Stdin = strings.NewReader(stdin)
	output, err := cmd.Output()
	if !assert.NoError(self.t, err, "git %s", strings.Join(args, " ")) {
		self.t.FailNow()
	}
	return string(output)
}

// createRandomHistory creates a repository with random commits, a few of which
// branches, remote branches and tags point to. Many of the commits have the
// same dates, and their author dates differ from their committer dates.
func createRandomHistory(repo gitRepo, rng *rand.Rand) {
	repo.t.Helper()
	repo.git("init", "--quiet")

	commitCount := 20 + rng.IntN(30)
	randomCommit := func() int { return 1 + rng.IntN(commitCount) }
	date := func() int64 { return 1_700_000_000 + int64(rng.IntN(6))*3600 }
	script := strings.Builder{}
	for i := 1; i <= commitCount; i++ {
		// A ref of its own for each commit, so that a commit without a
		// "from" has no parent. git log doesn't show these refs.
		fmt.Fprintf(&script, "commit refs/scratch/%d\nmark :%d\n", i, i)
		fmt.Fprintf(&script, "author A <a@example.com> %d +0000\n", date())
		fmt.Fprintf(&script, "committer C <c@example.com> %d +0000\n", date())
		fmt.Fprintf(&script, "data <<EOF\ncommit %d\nEOF\n", i)
		if i > 1 && rng.IntN(6) != 0 {
			parent := 1 + rng.IntN(i-1)
			fmt.Fprintf(&script, "from :%d\n", parent)
			if otherParent := 1 + rng.IntN(i-1); otherParent != parent && rng.IntN(3) == 0 {
				fmt.Fprintf(&script, "merge :%d\n", otherParent)
			}
		}
	}
	for i := range 2 {
		fmt.Fprintf(&script, "tag annotated-%d\nfrom :%d\ntagger T <t@example.com> %d +0000\ndata <<EOF\ntag\nEOF\n", i, randomCommit(), date())
	}
	repo.gitWithStdin(script.String(), "fast-import", "--quiet", "--export-marks=../marks")

	marksContent, err := os.ReadFile("../marks")
	assert.NoError(repo.t, err)
	marks := map[int]string{}
	for _, line := range utils.SplitLines(string(marksContent)) {
		mark, hash, _ := strings.Cut(strings.TrimPrefix(line, ":"), " ")
		number, err := strconv.Atoi(mark)
		assert.NoError(repo.t, err)
		marks[number] = hash
	}

	refs := strings.Builder{}
	for i := range 4 {
		fmt.Fprintf(&refs, "create refs/heads/branch-%d %s\n", i, marks[randomCommit()])
	}
	for i := range 3 {
		fmt.Fprintf(&refs, "create refs/remotes/origin/remote-%d %s\n", i, marks[randomCommit()])
	}
	for i := range 2 {
		fmt.Fprintf(&refs, "create refs/tags/lightweight-%d %s\n", i, marks[randomCommit()])
	}
	repo.gitWithStdin(refs.String(), "update-ref", "--stdin")
	repo.git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/remote-0")
	// git log ignores a tag that points to a tree
	repo.git("tag", "tree", marks[randomCommit()]+"^{tree}")
	if rng.IntN(2) == 0 {
		repo.git("symbolic-ref", "HEAD", "refs/heads/branch-0")
	} else {
		repo.git("update-ref", "--no-deref", "HEAD", marks[randomCommit()])
	}
}

// loadCommitsOfAllBranches returns the commits of the log of all branches, in
// no particular order
func loadCommitsOfAllBranches(repo gitRepo) []*models.Commit {
	repo.t.Helper()
	hashPool := &utils.StringPool{}
	output := repo.git("log", "HEAD", "--branches", "--remotes", "--tags", "--format=%H %at %P")
	return lo.Map(utils.SplitLines(output), func(line string, _ int) *models.Commit {
		fields := strings.Fields(line)
		timestamp, err := strconv.ParseInt(fields[1], 10, 64)
		assert.NoError(repo.t, err)
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: fields[0], UnixTimestamp: timestamp, Parents: fields[2:]})
	})
}
