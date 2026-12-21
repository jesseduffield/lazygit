package presentation

import (
	"fmt"
	"strings"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/branchstack"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/kyokomi/emoji/v2"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

func GetCommitListDisplayStrings(
	common *common.Common,
	commits []*models.Commit,
	branches []*models.Branch,
	currentBranchName string,
	hasRebaseUpdateRefsConfig bool,
	fullDescription bool,
	cherryPickedCommitHashSet *set.Set[string],
	diffName string,
	markedBaseCommit string,
	timeFormat string,
	shortTimeFormat string,
	now time.Time,
	parseEmoji bool,
	selectedCommitHashPtr *string,
	startIdx int,
	endIdx int,
	showGraph bool,
	graphSymbolSet graph.SymbolSet,
	bisectInfo *git_commands.BisectInfo,
	listCache *CommitListCache,
) [][]string {
	if len(commits) == 0 {
		return nil
	}

	if startIdx >= len(commits) {
		return nil
	}

	// this is where my non-TODO commits begin
	rebaseOffset := min(indexOfFirstNonTODOCommit(commits), endIdx)

	filteredCommits := commits[startIdx:endIdx]

	// function expects to be passed the index of the commit in terms of the `commits` slice
	var getGraphLine func(int) string
	if showGraph {
		if len(commits) > 0 && commits[0].Divergence != models.DivergenceNone {
			// Showing a divergence log; we know we don't have any rebasing
			// commits in this case. But we need to render separate graphs for
			// the Local and Remote sections.
			allGraphLines := []string{}

			_, localSectionStart, found := lo.FindIndexOf(
				commits, func(c *models.Commit) bool { return c.Divergence == models.DivergenceLeft })
			if !found {
				localSectionStart = len(commits)
			}

			if localSectionStart > 0 {
				// we have some remote commits
				if startIdx < localSectionStart {
					// some of the remote commits are visible
					start := startIdx
					end := min(endIdx, localSectionStart)
					graphPipeSets := listCache.graph.pipeSets(commits[:localSectionStart], start, end)
					graphCommits := commits[start:end]
					graphLines := graph.RenderAux(
						graphPipeSets,
						graphCommits,
						selectedCommitHashPtr,
						graphSymbolSet,
					)
					allGraphLines = append(allGraphLines, graphLines...)
				}
			}
			if localSectionStart < len(commits) {
				// we have some local commits
				if localSectionStart < endIdx {
					// some of the local commits are visible
					graphOffset := max(startIdx, localSectionStart)
					pipeSetOffset := max(startIdx-localSectionStart, 0)
					graphPipeSets := listCache.graph.pipeSets(
						commits[localSectionStart:], pipeSetOffset, endIdx-localSectionStart)
					graphCommits := commits[graphOffset:endIdx]
					graphLines := graph.RenderAux(
						graphPipeSets,
						graphCommits,
						selectedCommitHashPtr,
						graphSymbolSet,
					)
					allGraphLines = append(allGraphLines, graphLines...)
				}
			}

			getGraphLine = func(idx int) string {
				return allGraphLines[idx-startIdx]
			}
		} else {
			// this is where the graph begins (may be beyond the TODO commits depending on startIdx,
			// but we'll never include TODO commits as part of the graph because it'll be messy)
			graphOffset := max(startIdx, rebaseOffset)

			var graphPipeSets [][]graph.Pipe
			if rebaseOffset < endIdx {
				pipeSetOffset := max(startIdx-rebaseOffset, 0)
				graphPipeSets = listCache.graph.pipeSets(commits[rebaseOffset:], pipeSetOffset, endIdx-rebaseOffset)
			}
			graphCommits := commits[graphOffset:endIdx]
			graphLines := graph.RenderAux(
				graphPipeSets,
				graphCommits,
				selectedCommitHashPtr,
				graphSymbolSet,
			)
			getGraphLine = func(idx int) string {
				if idx >= graphOffset {
					return graphLines[idx-graphOffset]
				}
				return ""
			}
		}
	} else {
		getGraphLine = func(int) string { return "" }
	}

	// Determine the hashes of the local branches for which we want to show a
	// branch marker in the commits list.
	//
	// If there are other branches pointing to the current head commit, we only
	// want to show the marker if the rebase.updateRefs config is on.
	headHash := branchstack.TopHashOfCurrentBranch(commits)
	branchHeadsToVisualize := set.NewFromSlice(lo.FilterMap(branches,
		func(b *models.Branch, index int) (string, bool) {
			return b.CommitHash,
				branchstack.IsStackBranch(b, currentBranchName, common.UserConfig().Git.MainBranches) &&
					(hasRebaseUpdateRefsConfig || b.CommitHash != headHash)
		}))

	reservedWidths := getReservedColumnWidths(
		listCache, commits, common.UserConfig().Gui.CommitHashLength, fullDescription,
		timeFormat, shortTimeFormat, now, bisectInfo)

	mergedIntoLocalMainBranch := listCache.merged.get(
		commits, branches, common.UserConfig().Git.MainBranches)

	// With the whole git graph shown, mark the head commit and show the
	// names of the branches, so that it is clear which commits belong to
	// which branch
	showBranchNames := listCache.otherBranches.get(commits)
	headIdx := -1
	if showBranchNames {
		headIdx = models.HeadCommitIdx(commits)
	}

	lines := make([][]string, 0, len(filteredCommits))
	var bisectStatus BisectStatus
	willBeRebased := markedBaseCommit == ""
	for i, commit := range filteredCommits {
		unfilteredIdx := i + startIdx
		bisectStatus = getBisectStatus(commit.Hash(), bisectInfo)
		isMarkedBaseCommit := commit.Hash() != "" && commit.Hash() == markedBaseCommit
		if isMarkedBaseCommit {
			willBeRebased = true
		}
		lines = append(lines, getCommitCells(
			common,
			commit,
			unfilteredIdx == headIdx,
			showBranchNames,
			branchHeadsToVisualize,
			mergedIntoLocalMainBranch.Includes(commit.Hash()),
			hasRebaseUpdateRefsConfig,
			cherryPickedCommitHashSet,
			isMarkedBaseCommit,
			willBeRebased,
			diffName,
			timeFormat,
			shortTimeFormat,
			now,
			parseEmoji,
			getGraphLine(unfilteredIdx),
			fullDescription,
			bisectStatus,
			bisectInfo,
		).columns(reservedWidths))
	}
	return lines
}

// The width of a column is the width of the widest string in it, and a column
// whose strings are all empty is left out entirely. The panels that show a
// commit list hand over only the lines that are on screen, so several columns
// would change their width, or come and go, as the user scrolls. These are the
// widths those columns need for all the commits in the list.
type reservedColumnWidths struct {
	hash        int
	bisect      int
	description int
	action      int
}

// precondition: commits is not empty
func getReservedColumnWidths(
	listCache *CommitListCache,
	commits []*models.Commit,
	hashLength int,
	fullDescription bool,
	timeFormat string,
	shortTimeFormat string,
	now time.Time,
	bisectInfo *git_commands.BisectInfo,
) reservedColumnWidths {
	result := listCache.widths.get(commits, hashLength, bisectInfo)

	if fullDescription {
		// Formatting the date of every commit on every render would be too
		// expensive, so measure the oldest one only. It is the one least likely
		// to be from today, and so the one most likely to be shown in the long
		// time format; with a conventional time format that one is both wider
		// than the short format and the same width for every date, which makes
		// it the width the whole column needs. An unconventional format can
		// break either of those assumptions, and then some of the column's
		// width still comes and goes; it can never reserve more width than one
		// of the commits asks for, though.
		result.description = utils.StringWidth(utils.UnixToDateSmart(
			now, commits[len(commits)-1].UnixTimestamp, timeFormat, shortTimeFormat))
	}

	return result
}

// widen makes the hash, bisect and action columns wide enough for commits
func (self *reservedColumnWidths) widen(
	commits []*models.Commit,
	hashLength int,
	bisectInfo *git_commands.BisectInfo,
) {
	for _, commit := range commits {
		self.hash = max(self.hash, utils.StringWidth(getHashText(commit, hashLength)))
		if commit.IsTODO() {
			self.action = max(self.action, utils.StringWidth(getActionText(commit)))
		}
		bisectStatus := getBisectStatus(commit.Hash(), bisectInfo)
		self.bisect = max(self.bisect,
			utils.StringWidth(getBisectStatusText(bisectStatus, bisectInfo)))
	}
}

// precondition: slice is not empty
func indexOfFirstNonTODOCommit(commits []*models.Commit) int {
	for i, commit := range commits {
		if !commit.IsTODO() {
			return i
		}
	}

	// shouldn't land here
	return 0
}

// similar to the git_commands.BisectStatus but more gui-focused
type BisectStatus int

const (
	BisectStatusNone BisectStatus = iota
	BisectStatusOld
	BisectStatusNew
	BisectStatusSkipped
	// a commit that has no mark, and that the bisect hasn't ruled out yet
	BisectStatusCandidate
	// also adding this
	BisectStatusCurrent
)

func getBisectStatus(commitHash string, bisectInfo *git_commands.BisectInfo) BisectStatus {
	if !bisectInfo.Started() {
		return BisectStatusNone
	}

	if bisectInfo.HasCommitToTest() && bisectInfo.GetCurrentHash() == commitHash {
		return BisectStatusCurrent
	}

	status, ok := bisectInfo.Status(commitHash)
	if ok {
		switch status {
		case git_commands.BisectStatusNew:
			return BisectStatusNew
		case git_commands.BisectStatusOld:
			return BisectStatusOld
		case git_commands.BisectStatusSkipped:
			return BisectStatusSkipped
		}
	} else {
		if bisectInfo.IsCandidate(commitHash) {
			return BisectStatusCandidate
		}
		return BisectStatusNone
	}

	// should never land here
	return BisectStatusNone
}

func getBisectStatusText(bisectStatus BisectStatus, bisectInfo *git_commands.BisectInfo) string {
	switch bisectStatus {
	case BisectStatusNew:
		return "<-- " + bisectInfo.NewTerm()
	case BisectStatusOld:
		return "<-- " + bisectInfo.OldTerm()
	case BisectStatusCurrent:
		// TODO: i18n
		return "<-- current"
	case BisectStatusSkipped:
		return "<-- skipped"
	case BisectStatusCandidate:
		return "?"
	case BisectStatusNone:
		return ""
	}

	return ""
}

func getHashText(commit *models.Commit, hashLength int) string {
	hash := commit.Hash()
	if hashLength >= len(hash) {
		return hash
	}
	if hashLength > 0 {
		return hash[:hashLength]
	}
	if !icons.IsIconEnabled() { // hashLength <= 0
		return "*"
	}
	return ""
}

func getActionText(commit *models.Commit) string {
	if commit.Action == models.ActionNone {
		return ""
	}

	text := commit.Action.String()
	// Only show the flag for fixup commands (where -C changes the meaning)
	if commit.ActionFlag() != "" && commit.Action == todo.Fixup {
		text += " " + commit.ActionFlag()
	}
	return text
}

// The cells of a commit's row in a list of commits, before they are padded to
// the widths of their columns
type commitCells struct {
	divergence  string
	hash        string
	bisect      string
	description string
	action      string
	author      string
	// The graph, followed by marks, tags or a branch head, and the subject
	message string
}

func (self commitCells) columns(reservedWidths reservedColumnWidths) []string {
	return []string{
		self.divergence,
		utils.WithPadding(self.hash, reservedWidths.hash, utils.AlignLeft),
		utils.WithPadding(self.bisect, reservedWidths.bisect, utils.AlignLeft),
		utils.WithPadding(self.description, reservedWidths.description, utils.AlignLeft),
		utils.WithPadding(self.action, reservedWidths.action, utils.AlignLeft),
		self.author,
		self.message,
	}
}

func getCommitCells(
	common *common.Common,
	commit *models.Commit,
	markAsHead bool,
	showBranchNames bool,
	branchHeadsToVisualize *set.Set[string],
	isMergedIntoLocalMainBranch bool,
	hasRebaseUpdateRefsConfig bool,
	cherryPickedCommitHashSet *set.Set[string],
	isMarkedBaseCommit bool,
	willBeRebased bool,
	diffName string,
	timeFormat string,
	shortTimeFormat string,
	now time.Time,
	parseEmoji bool,
	graphLine string,
	fullDescription bool,
	bisectStatus BisectStatus,
	bisectInfo *git_commands.BisectInfo,
) commitCells {
	bisectString := ""
	if bisectText := getBisectStatusText(bisectStatus, bisectInfo); bisectText != "" {
		bisectString = getBisectStatusColor(bisectStatus).Sprint(bisectText)
	}

	hashColor := getHashColor(commit, diffName, cherryPickedCommitHashSet, bisectStatus, bisectInfo)
	hashString := ""
	if hashText := getHashText(commit, common.UserConfig().Gui.CommitHashLength); hashText != "" {
		hashString = hashColor.Sprint(hashText)
	}

	divergenceString := ""
	if commit.Divergence != models.DivergenceNone {
		divergenceString = hashColor.Sprint(lo.Ternary(commit.Divergence == models.DivergenceLeft, "↑", "↓"))
	} else if icons.IsIconEnabled() {
		divergenceString = hashColor.Sprint(icons.IconForCommit(commit))
	}

	descriptionString := ""
	if fullDescription {
		descriptionString = style.FgBlue.Sprint(
			utils.UnixToDateSmart(now, commit.UnixTimestamp, timeFormat, shortTimeFormat),
		)
	}

	actionString := ""
	if actionText := getActionText(commit); actionText != "" {
		actionString = actionColorMap(commit.Action, commit.Status).Sprint(actionText)
	}

	tagString := ""
	if fullDescription {
		if decorations := commit.Decorations(); len(decorations) > 0 {
			tagString = decorationsString(decorations) + " "
		}
	} else {
		if len(commit.Tags()) > 0 {
			tagString = theme.DiffTerminalColor.SetBold().Sprint(strings.Join(commit.Tags(), " ")) + " "
		}

		if showBranchNames {
			if branchNames := branchNamesString(commit.Decorations()); branchNames != "" {
				tagString = branchNames + " " + tagString
			}
		}

		if branchHeadsToVisualize.Includes(commit.Hash()) &&
			// Don't show branch head on commits that are already merged to a
			// main branch, be it its remote branch or the local one
			commit.Status != models.StatusMerged && !isMergedIntoLocalMainBranch &&
			// Nor on the commits of other branches in the whole git graph;
			// they aren't stacked below the current branch
			!commit.NotOnCurrentBranch &&
			// Don't show branch head on a "pick" todo if the rebase.updateRefs config is on
			!(commit.IsTODO() && hasRebaseUpdateRefsConfig) {
			tagString = style.FgCyan.SetBold().Sprint(
				lo.Ternary(icons.IsIconEnabled(), icons.BRANCH_ICON, "*") + " " + tagString)
		}

		// The full description has HEAD among the decorations
		if markAsHead {
			tagString = decorationHeadStyle.Sprint("HEAD") + " " + tagString
		}
	}

	name := commit.Name
	if commit.Action == todo.UpdateRef {
		name = strings.TrimPrefix(name, "refs/heads/")
	}
	if parseEmoji {
		name = emoji.Sprint(name)
	}

	mark := ""
	if commit.Status == models.StatusConflicted {
		youAreHere := style.FgRed.Sprintf("<-- %s ---", common.Tr.ConflictLabel)
		mark = fmt.Sprintf("%s ", youAreHere)
	} else if isMarkedBaseCommit {
		rebaseFromHere := style.FgYellow.Sprint(common.Tr.MarkedCommitMarker)
		mark = fmt.Sprintf("%s ", rebaseFromHere)
	} else if !willBeRebased &&
		// A rebase of the current branch leaves the commits of other branches
		// in the whole git graph alone
		!commit.NotOnCurrentBranch {
		willBeRebased := style.FgYellow.Sprint("✓")
		mark = fmt.Sprintf("%s ", willBeRebased)
	}

	authorLength := common.UserConfig().Gui.CommitAuthorShortLength
	if fullDescription {
		authorLength = common.UserConfig().Gui.CommitAuthorLongLength
	}
	author := authors.AuthorWithLength(commit.AuthorName, authorLength)

	return commitCells{
		divergence:  divergenceString,
		hash:        hashString,
		bisect:      bisectString,
		description: descriptionString,
		action:      actionString,
		author:      author,
		message:     graphLine + mark + tagString + theme.DefaultTextColor.Sprint(name),
	}
}

func getBisectStatusColor(status BisectStatus) style.TextStyle {
	switch status {
	case BisectStatusNone:
		return theme.DefaultTextColor.SetDim()
	case BisectStatusNew:
		return style.FgRed
	case BisectStatusOld:
		return style.FgGreen
	case BisectStatusSkipped:
		return style.FgYellow
	case BisectStatusCurrent:
		return style.FgMagenta
	case BisectStatusCandidate:
		return style.FgBlue
	}

	// shouldn't land here
	return style.FgWhite
}

func getHashColor(
	commit *models.Commit,
	diffName string,
	cherryPickedCommitHashSet *set.Set[string],
	bisectStatus BisectStatus,
	bisectInfo *git_commands.BisectInfo,
) style.TextStyle {
	if bisectInfo.Started() {
		return getBisectStatusColor(bisectStatus)
	}

	diffed := commit.Hash() != "" && commit.Hash() == diffName
	hashColor := theme.DefaultTextColor
	switch commit.Status {
	case models.StatusUnpushed:
		hashColor = style.FgRed
	case models.StatusPushed:
		hashColor = style.FgYellow
	case models.StatusMerged:
		hashColor = style.FgGreen
	case models.StatusRebasing, models.StatusCherryPickingOrReverting, models.StatusApplyingPatch, models.StatusConflicted:
		hashColor = style.FgBlue
	case models.StatusReflog:
		hashColor = style.FgBlue
	default:
	}

	if diffed {
		hashColor = theme.DiffTerminalColor
	} else if cherryPickedCommitHashSet.Includes(commit.Hash()) {
		hashColor = theme.CherryPickedCommitTextStyle
	} else if commit.Divergence == models.DivergenceRight && commit.Status != models.StatusMerged {
		hashColor = style.FgBlue
	}

	return hashColor
}

func actionColorMap(action todo.TodoCommand, status models.CommitStatus) style.TextStyle {
	if status == models.StatusConflicted {
		return style.FgRed
	}

	switch action {
	case todo.Pick:
		return style.FgCyan
	case todo.Drop:
		return style.FgRed
	case todo.Edit:
		return style.FgGreen
	case todo.Fixup:
		return style.FgMagenta
	default:
		return style.FgYellow
	}
}
