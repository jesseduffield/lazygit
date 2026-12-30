package presentation

import (
	"strings"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// CommitLog lays out the rows of a log of commits that the main view shows,
// with the columns and the graph of the commits panel when it is expanded. The
// commits arrive bit by bit, and it gives out each row once all the commits
// below it that decide what the row looks like have arrived.
//
// A CommitLog must only be used on the UI thread, as the lists of commits are:
// what a row looks like depends on the theme and the colors of the authors,
// which the UI thread owns.
type CommitLog struct {
	common    *common.Common
	symbolSet graph.SymbolSet
	now       time.Time
	layout    *graph.Layout

	commits []*models.Commit
	// The number of rows that Rows has returned so far
	rowCount int

	descriptionWidth int
	authorWidth      int
}

// NewCommitLog returns a CommitLog. If firstParentOnly is true, the graph has a
// line from a merge commit only to its first parent, as git log --first-parent
// follows only the first parent.
func NewCommitLog(common *common.Common, symbolSet graph.SymbolSet, now time.Time, firstParentOnly bool) *CommitLog {
	guiConfig := common.UserConfig().Gui
	return &CommitLog{
		common:    common,
		symbolSet: symbolSet,
		now:       now,
		layout: graph.NewLayout(func(commit *models.Commit) *style.TextStyle {
			return authors.AuthorStyle(commit.AuthorName)
		}, firstParentOnly),
		// The rows can't be measured before they are shown, so measure the
		// date of the oldest commit there can be, as the commits panel measures
		// the oldest commit it shows (see getReservedColumnWidths)
		descriptionWidth: utils.StringWidth(utils.UnixToDateSmart(
			now, 0, guiConfig.TimeFormat, guiConfig.ShortTimeFormat)),
		// Shorter than two, the author isn't shown at all
		authorWidth: lo.Ternary(guiConfig.CommitAuthorLongLength >= 2, guiConfig.CommitAuthorLongLength, 0),
	}
}

// Rows adds commits to the log, and returns the rows that can be shown now. If
// logEnded is true, no more commits are coming, and it returns all the rows
// that are left.
func (self *CommitLog) Rows(commits []*models.Commit, logEnded bool) []string {
	self.commits = append(self.commits, commits...)

	end := len(self.commits)
	if !logEnded {
		end = graph.FinalRowCount(end)
	}
	if end <= self.rowCount {
		return nil
	}

	pipeSets := self.layout.PipeSets(self.commits, self.rowCount, end)
	graphLines := graph.RenderAux(pipeSets, self.commits[self.rowCount:end], nil, self.symbolSet)

	rows := make([]string, 0, end-self.rowCount)
	for i, commit := range self.commits[self.rowCount:end] {
		rows = append(rows, self.row(commit, graphLines[i]))
	}
	self.rowCount = end
	return rows
}

func (self *CommitLog) row(commit *models.Commit, graphLine string) string {
	userConfig := self.common.UserConfig()
	cells := getCommitCells(
		self.common,
		commit,
		false,
		false,
		set.New[string](),
		false,
		false,
		set.New[string](),
		false,
		true,
		"",
		userConfig.Gui.TimeFormat,
		userConfig.Gui.ShortTimeFormat,
		self.now,
		userConfig.Git.ParseEmoji,
		graphLine,
		true,
		BisectStatusNone,
		git_commands.NewNullBisectInfo(),
	)

	// The cells that stay empty are empty in every row: the divergence if
	// there are no icons, and the hash if the icons take its place
	return strings.Join(lo.WithoutEmpty([]string{
		cells.divergence,
		cells.hash,
		utils.WithPadding(cells.description, self.descriptionWidth, utils.AlignLeft),
		utils.WithPadding(cells.author, self.authorWidth, utils.AlignLeft),
		cells.message,
	}), " ")
}
