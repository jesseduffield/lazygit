package git_commands

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// newCommitLoaderForTest returns a CommitLoader that runs its git commands with
// runner, for the log of a repo whose git.log.order is topo-order and that has
// no main branches
func newCommitLoaderForTest(runner *oscommands.FakeCmdObjRunner) *CommitLoader {
	cmn := common.NewDummyCommon()
	cmn.UserConfig().Git.Log.Order = "topo-order"
	cmn.UserConfig().Git.MainBranches = []string{}
	return &CommitLoader{
		Common:              cmn,
		cmd:                 oscommands.NewDummyCmdObjBuilder(runner),
		getWorkingTreeState: func() models.WorkingTreeState { return models.WorkingTreeState{} },
		readFile:            func(filename string) ([]byte, error) { return []byte(""), nil },
		walkFiles:           func(root string, fn filepath.WalkFunc) error { return nil },
	}
}

// linearLog returns the hashes of a linear history of count commits, from the
// newest to the oldest, and the lines that git log outputs for them
func linearLog(count int) ([]string, []string) {
	hashes := lo.Times(count, func(i int) string { return fmt.Sprintf("%040x", i+1) })
	lines := lo.Map(hashes, func(hash string, i int) string {
		parent := ""
		if i+1 < len(hashes) {
			parent = hashes[i+1]
		}
		return logLine(hash, parent, "", "subject")
	})
	return hashes, lines
}

func commitHashes(commits []*models.Commit) []string {
	return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Hash() })
}

func TestCommitStream(t *testing.T) {
	logArgs := []string{"log", "HEAD", "--topo-order", "--oneline", prettyFormat, "--abbrev=40", "--no-show-signature", "--"}
	hashes, lines := linearLog(5)
	opts := CommitLogOptions{RefName: "HEAD", HashPool: &utils.StringPool{}}

	t.Run("read the first commits, and the others in a batch", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
		stream := newCommitLoaderForTest(runner).startCommitStream(opts)

		commits, more, err := stream.read(2)
		assert.NoError(t, err)
		assert.True(t, more)
		assert.Equal(t, hashes[:2], commitHashes(commits))

		batch, status, err := stream.readBatch(time.Millisecond, make(chan struct{}))
		assert.NoError(t, err)
		assert.Equal(t, batchLast, status)
		assert.Equal(t, hashes[2:], commitHashes(batch))
		runner.CheckForMissingCalls()
	})

	t.Run("a log with fewer commits than the first read asks for", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
		stream := newCommitLoaderForTest(runner).startCommitStream(opts)

		commits, more, err := stream.read(10)
		assert.NoError(t, err)
		assert.False(t, more)
		assert.Equal(t, hashes, commitHashes(commits))
		runner.CheckForMissingCalls()
	})

	t.Run("read more commits than git can output ahead of the reader", func(t *testing.T) {
		hashes, lines := linearLog(maxPendingCommits + 10)
		runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
		stream := newCommitLoaderForTest(runner).startCommitStream(opts)
		/* EXPECTED:
		ACTUAL: */
		// Once git waits for the reader, read never returns unless the stream
		// stops
		go func() {
			for stream.pendingCount() < maxPendingCommits {
				time.Sleep(time.Millisecond)
			}
			stream.stop()
		}()

		commits, more, err := stream.read(maxPendingCommits + 5)
		assert.NoError(t, err)
		/* EXPECTED:
		assert.True(t, more)
		assert.Equal(t, hashes[:maxPendingCommits+5], commitHashes(commits))
		ACTUAL: */
		assert.False(t, more)
		assert.Equal(t, hashes[:maxPendingCommits], commitHashes(commits))
		stream.stop()
		runner.CheckForMissingCalls()
	})

	t.Run("stopping a stream", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).ExpectGitArgs(logArgs, strings.Join(lines, "\n"), nil)
		stream := newCommitLoaderForTest(runner).startCommitStream(opts)
		stream.stop()
		stream.stop()

		// Git may have output some commits before it stopped, but the log
		// ends
		commits, more, err := stream.read(len(hashes) + 1)
		assert.NoError(t, err)
		assert.False(t, more)
		assert.LessOrEqual(t, len(commits), len(hashes))
		runner.CheckForMissingCalls()
	})
}
