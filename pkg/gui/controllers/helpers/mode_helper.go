package helpers

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type ModeHelper struct {
	c *HelperCommon

	diffHelper                   *DiffHelper
	customPatchHelper            *CustomPatchHelper
	cherryPickHelper             *CherryPickHelper
	mergeAndRebaseHelper         *MergeAndRebaseHelper
	bisectHelper                 *BisectHelper
	suppressWorkingTreeStateMode bool
}

func NewModeHelper(
	c *HelperCommon,
	diffHelper *DiffHelper,
	customPatchHelper *CustomPatchHelper,
	cherryPickHelper *CherryPickHelper,
	mergeAndRebaseHelper *MergeAndRebaseHelper,
	bisectHelper *BisectHelper,
) *ModeHelper {
	return &ModeHelper{
		c:                    c,
		diffHelper:           diffHelper,
		customPatchHelper:    customPatchHelper,
		cherryPickHelper:     cherryPickHelper,
		mergeAndRebaseHelper: mergeAndRebaseHelper,
		bisectHelper:         bisectHelper,
	}
}

type ModeStatus struct {
	IsActive    func() bool
	InfoLabel   func() string
	CancelLabel func() string
	Reset       func() error
}

func (self *ModeHelper) Statuses() []ModeStatus {
	return []ModeStatus{
		{
			IsActive: self.c.Modes().Diffing.Active,
			InfoLabel: func() string {
				return self.withResetButton(
					fmt.Sprintf(
						"%s %s",
						self.c.Tr.ShowingGitDiff,
						"git diff "+strings.Join(self.diffHelper.DiffArgs(), " "),
					),
					style.FgMagenta,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.CancelDiffingMode
			},
			Reset: self.diffHelper.ExitDiffMode,
		},
		{
			IsActive: self.c.Git().Patch.PatchBuilder.Active,
			InfoLabel: func() string {
				return self.withResetButton(self.c.Tr.BuildingPatch, style.FgYellow.SetBold())
			},
			CancelLabel: func() string {
				return self.c.Tr.ResetCustomPatch
			},
			Reset: self.customPatchHelper.Reset,
		},
		{
			IsActive: self.c.Modes().Filtering.Active,
			InfoLabel: func() string {
				if lines := self.c.Modes().Filtering.GetLines(); lines != nil {
					return self.withResetButton(
						utils.ResolvePlaceholderString(self.c.Tr.FilteringByLines,
							linePlaceholders(self.c.Modes().Filtering.GetPath(), *lines)),
						style.FgRed,
					)
				}
				filterContent := lo.Ternary(self.c.Modes().Filtering.GetPath() != "", self.c.Modes().Filtering.GetPath(), self.c.Modes().Filtering.GetAuthor())
				return self.withResetButton(
					fmt.Sprintf(
						"%s '%s'",
						self.c.Tr.FilteringBy,
						filterContent,
					),
					style.FgRed,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.ExitFilterMode
			},
			Reset: self.ExitFilterMode,
		},
		{
			IsActive: self.c.Modes().MarkedBaseCommit.Active,
			InfoLabel: func() string {
				return self.withResetButton(
					self.c.Tr.MarkedBaseCommitStatus,
					style.FgCyan,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.CancelMarkedBaseCommit
			},
			Reset: self.mergeAndRebaseHelper.ResetMarkedBaseCommit,
		},
		{
			IsActive: self.c.Modes().CherryPicking.Active,
			InfoLabel: func() string {
				copiedCount := len(self.c.Modes().CherryPicking.CherryPickedCommits)
				text := self.c.Tr.CommitsCopied
				if copiedCount == 1 {
					text = self.c.Tr.CommitCopied
				}

				return self.withResetButton(
					fmt.Sprintf(
						"%d %s",
						copiedCount,
						text,
					),
					style.FgCyan,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.ResetCherryPickShort
			},
			Reset: self.cherryPickHelper.Reset,
		},
		{
			IsActive: func() bool {
				return !self.suppressWorkingTreeStateMode && self.c.Git().Status.WorkingTreeState().Any()
			},
			InfoLabel: func() string {
				workingTreeState := self.c.Git().Status.WorkingTreeState()
				return self.withResetButton(
					workingTreeState.Title(self.c.Tr), style.FgYellow,
				)
			},
			CancelLabel: func() string {
				return utils.ResolvePlaceholderString(self.c.Tr.AbortOperationTitle, map[string]string{
					"operation": self.c.Git().Status.WorkingTreeState().OperationName(self.c.Tr),
				})
			},
			Reset: self.mergeAndRebaseHelper.AbortMergeOrRebaseWithConfirm,
		},
		{
			IsActive: func() bool {
				return self.c.Model().BisectInfo.Started()
			},
			InfoLabel: func() string {
				return self.withResetButton(self.c.Tr.Bisect.Bisecting, style.FgGreen)
			},
			CancelLabel: func() string {
				return self.c.Tr.Actions.ResetBisect
			},
			Reset: self.bisectHelper.Reset,
		},
	}
}

func (self *ModeHelper) withResetButton(content string, textStyle style.TextStyle) string {
	return textStyle.Sprintf(
		"%s %s",
		content,
		style.AttrUnderline.Sprint(self.c.Tr.ResetInParentheses),
	)
}

func (self *ModeHelper) GetActiveMode() (ModeStatus, bool) {
	return lo.Find(self.Statuses(), func(mode ModeStatus) bool {
		return mode.IsActive()
	})
}

func (self *ModeHelper) IsAnyModeActive() bool {
	return lo.SomeBy(self.Statuses(), func(mode ModeStatus) bool {
		return mode.IsActive()
	})
}

// LinesInHead returns the range of lines of the file at path in HEAD that the
// given range of lines of the file in the working tree is (see
// DiffCommands.OldLinesOfLines), for filtering the commits by it. If it can't,
// it tells the user that the commits are filtered by the whole file instead,
// and returns nil. path is relative to the worktree, like the path of the
// filter. It must be called on the UI thread.
func (self *ModeHelper) LinesInHead(path string, lines models.LineRange) *models.LineRange {
	headLines, ok, err := self.c.Git().Diff.OldLinesOfLines(git_commands.DiffOfUncommittedChanges(), path, path, lines)
	placeholders := linePlaceholders(path, lines)
	if err != nil {
		placeholders["error"] = err.Error()
		self.c.Alert(self.c.Tr.Error, utils.ResolvePlaceholderString(self.c.Tr.CantFilterByLines, placeholders))
		return nil
	}
	if !ok {
		self.c.Alert(self.c.Tr.Error, utils.ResolvePlaceholderString(self.c.Tr.FilterLinesNotCommitted, placeholders))
		return nil
	}
	return &headLines
}

// linePlaceholders returns the placeholders of the texts that name a range of
// lines of the file at path
func linePlaceholders(path string, lines models.LineRange) map[string]string {
	return map[string]string{
		"path":  path,
		"start": strconv.Itoa(lines.Start),
		"end":   strconv.Itoa(lines.End),
	}
}

func (self *ModeHelper) ExitFilterMode() error {
	return self.ClearFiltering()
}

func (self *ModeHelper) SetFilteringPath(path string) error {
	return self.SetFilteringPathThen(path, nil, nil)
}

// SetFilteringPathThen sets the filter like SetFilteringPath, and calls then,
// unless it is nil, once the commits panel shows the filtered commits. If
// lines isn't nil, the filter is these lines of the file at path, as lines of
// the file in the working tree (see LinesInHead).
func (self *ModeHelper) SetFilteringPathThen(path string, lines *models.LineRange, then func() error) error {
	return self.setFiltering(func() {
		self.c.Modes().Filtering.SetPath(path)
		if lines != nil {
			self.c.Modes().Filtering.SetLines(self.LinesInHead(self.c.Modes().Filtering.GetPath(), *lines))
		}
	}, then)
}

func (self *ModeHelper) SetFilteringAuthor(author string) error {
	return self.setFiltering(func() {
		self.c.Modes().Filtering.SetAuthor(author)
	}, nil)
}

func (self *ModeHelper) setFiltering(setFilter func(), then func() error) error {
	return self.changeFiltering(
		func() {
			// Whatever we were filtering by before is replaced, not added to
			self.c.Modes().Filtering.Reset()
			setFilter()
			self.c.Modes().Filtering.SetSelectedCommitHash(
				self.c.Contexts().LocalCommits.GetSelectedCommitHash())
		},
		func() error {
			self.c.Contexts().LocalCommits.SetSelection(0)
			if then != nil {
				return then()
			}
			return nil
		},
	)
}

func (self *ModeHelper) ClearFiltering() error {
	selectedCommitHash := self.c.Contexts().LocalCommits.GetSelectedCommitHash()

	return self.changeFiltering(
		self.c.Modes().Filtering.Reset,
		func() error {
			// Find the commit that was last selected in filtering mode, and select it again after refreshing
			if !self.c.Contexts().LocalCommits.SelectCommitByHash(selectedCommitHash) {
				// If we couldn't find it (either because no commit was selected
				// in filtering mode, or because the commit is outside the
				// initial 300 range), go back to the commit that was selected
				// before we entered filtering
				self.c.Contexts().LocalCommits.SelectCommitByHash(self.c.Modes().Filtering.GetSelectedCommitHash())
			}
			return nil
		},
	)
}

// ClearFilteringThen clears the filter, and calls then once the commits panel
// shows its commits without it. Unlike ClearFiltering, it leaves selecting a
// commit to then.
func (self *ModeHelper) ClearFilteringThen(then func() error) error {
	return self.changeFiltering(self.c.Modes().Filtering.Reset, then)
}

// changeFiltering applies a change to the filtering mode: setFilter mutates the
// mode, then the views whose contents depend on the filter are reloaded, and
// selectCommit puts the selection where it belongs in the reloaded commit list.
//
// Reloading the commit list can take seconds in a big repo, so it happens on a
// worker with a waiting status. Everything the user can see of the change waits
// for it: the screen mode, the focused panel and the reloaded lists all land in
// the same frame, from the refresh's Then, rather than framing an unfiltered
// list as if it were the filtered one. Until then the pre-change state stays on
// screen, and it stays consistent, because the only thing that has changed
// behind it is the filter that the reload is in the middle of applying. The one
// thing that can't wait is the mode indicator in the information panel: the
// filter has to be set before the reload can use it, so the indicator leads the
// lists by however long the reload takes.
//
// Input is blocked for the duration: the keys the user presses arrive after the
// change, which is where they meant them to go, and it keeps a second filter
// change from racing this one — they would both refresh with whichever filter
// happened to be set when their git commands ran.
func (self *ModeHelper) changeFiltering(setFilter func(), selectCommit func() error) error {
	setFilter()

	filtering := self.c.Modes().Filtering.Active()
	message := lo.Ternary(filtering, self.c.Tr.ApplyingFilterStatus, self.c.Tr.RemovingFilterStatus)

	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: message}, func(gocui.Task) error {
		self.c.RefreshFromWorker(types.RefreshOptions{
			Scope:          ScopesToRefreshWhenFilteringModeChanges(),
			BatchUIUpdates: true,
			Then: func() error {
				repoState := self.c.State().GetRepoState()
				if filtering {
					if repoState.GetScreenMode() == types.SCREEN_NORMAL {
						repoState.SetScreenMode(types.SCREEN_HALF)
					}
					self.c.Context().Push(self.c.Contexts().LocalCommits, types.OnFocusOpts{})
				} else if repoState.GetScreenMode() == types.SCREEN_HALF {
					repoState.SetScreenMode(types.SCREEN_NORMAL)
				}

				err := selectCommit()
				self.c.PostRefreshUpdate(self.c.Contexts().LocalCommits)
				return err
			},
		})
		return nil
	})
}

// Stashes really only need to be refreshed when filtering by path, not by author, but it's too much
// work to distinguish this, and refreshing stashes is fast, so we don't bother
func ScopesToRefreshWhenFilteringModeChanges() []types.RefreshableView {
	return []types.RefreshableView{
		types.COMMITS,
		types.SUB_COMMITS,
		types.REFLOG,
		types.STASH,
	}
}

func (self *ModeHelper) SetSuppressWorkingTreeStateMode(value bool) {
	self.suppressWorkingTreeStateMode = value
}
