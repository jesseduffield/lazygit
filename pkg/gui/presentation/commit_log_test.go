package presentation

import (
	"fmt"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestCommitLogRows(t *testing.T) {
	// A linear history of 150 commits, the newest first
	hashPool := &utils.StringPool{}
	hash := func(n int) string { return fmt.Sprintf("%08d%032d", n, 0) }
	commits := lo.Times(150, func(i int) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:       hash(150 - i),
			Name:       fmt.Sprintf("commit %d", 150-i),
			AuthorName: "Jane Doe",
			Parents:    lo.Ternary(i < 149, []string{hash(149 - i)}, nil),
		})
	})

	now := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	commitLog := NewCommitLog(common.NewDummyCommon(), graph.BoxDrawingSymbols, now, false)

	// A row is only final once the commits below it that decide what it looks
	// like have arrived
	assert.Empty(t, commitLog.Rows(commits[:100], false))

	rows := commitLog.Rows(commits[100:], false)
	assert.Len(t, rows, 50)
	assert.Equal(t,
		"00000150 01 Jan 70 Jane Doe          ○ commit 150",
		utils.Decolorise(rows[0]))
	assert.Equal(t,
		"00000101 01 Jan 70 Jane Doe          ○ commit 101",
		utils.Decolorise(rows[49]))

	// Once the log has ended, the rows that are left are final
	rows = commitLog.Rows(nil, true)
	assert.Len(t, rows, 100)
	assert.Equal(t,
		"00000001 01 Jan 70 Jane Doe          ○ commit 1",
		utils.Decolorise(rows[99]))
}
