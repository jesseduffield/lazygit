package controllers

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type CustomPatchOptionsMenuAction struct {
	c *ControllerCommon
}

func (self *CustomPatchOptionsMenuAction) Call() error {
	if !self.c.Git().Patch.PatchBuilder.Active() {
		return errors.New(self.c.Tr.NoPatchError)
	}

	if self.c.Git().Patch.PatchBuilder.IsEmpty() {
		return errors.New(self.c.Tr.EmptyPatchError)
	}

	menuItems := []*types.MenuItem{
		{
			Label:   self.c.Tr.ResetPatch,
			Tooltip: self.c.Tr.ResetPatchTooltip,
			OnPress: self.c.Helpers().CustomPatch.Reset,
			Keys:    menuKey('c'),
		},
		{
			Label:   self.c.Tr.ApplyPatch,
			Tooltip: self.c.Tr.ApplyPatchTooltip,
			OnPress: func() error { return self.handleApplyPatch(false) },
			Keys:    menuKey('a'),
		},
		{
			Label:   self.c.Tr.ApplyPatchInReverse,
			Tooltip: self.c.Tr.ApplyPatchInReverseTooltip,
			OnPress: func() error { return self.handleApplyPatch(true) },
			Keys:    menuKey('r'),
		},
	}

	if self.c.Git().Patch.PatchBuilder.CanRebase && self.c.Git().Status.WorkingTreeState().None() &&
		!self.isPatchFromCommitOfOtherBranch() {
		var disabledReasonForMergeCommit *types.DisabledReason
		if self.isPatchFromMergeCommit() {
			disabledReasonForMergeCommit = &types.DisabledReason{Text: self.c.Tr.NotSupportedForPatchFromMergeCommit}
		}

		menuItems = append(menuItems, []*types.MenuItem{
			{
				Label:   fmt.Sprintf(self.c.Tr.RemovePatchFromOriginalCommit, utils.ShortHash(self.c.Git().Patch.PatchBuilder.To)),
				Tooltip: self.c.Tr.RemovePatchFromOriginalCommitTooltip,
				OnPress: self.handleDeletePatchFromCommit,
				Keys:    menuKey('d'),
			},
			{
				Label:   self.c.Tr.MovePatchOutIntoIndex,
				Tooltip: self.c.Tr.MovePatchOutIntoIndexTooltip,
				OnPress: self.handleMovePatchIntoWorkingTree,
				Keys:    menuKey('i'),
			},
			{
				Label:   self.c.Tr.MovePatchIntoNewCommit,
				Tooltip: self.c.Tr.MovePatchIntoNewCommitTooltip,
				OnPress: self.handlePullPatchIntoNewCommit,
				Keys:    menuKey('n'),
			},
			{
				Label:          self.c.Tr.MovePatchIntoNewCommitBefore,
				Tooltip:        self.c.Tr.MovePatchIntoNewCommitBeforeTooltip,
				OnPress:        self.handlePullPatchIntoNewCommitBefore,
				Keys:           menuKey('N'),
				DisabledReason: disabledReasonForMergeCommit,
			},
		}...)

		if self.c.Context().Current().GetKey() == self.c.Contexts().LocalCommits.GetKey() {
			selectedCommit := self.c.Contexts().LocalCommits.GetSelected()
			if selectedCommit != nil && self.c.Git().Patch.PatchBuilder.To != selectedCommit.Hash() {

				disabledReason := disabledReasonForMergeCommit
				if selectedCommit.IsMerge() {
					disabledReason = &types.DisabledReason{Text: self.c.Tr.CannotMovePatchToMergeCommit}
				}
				if selectedCommit.NotOnCurrentBranch {
					disabledReason = &types.DisabledReason{Text: self.c.Tr.OnlyForCommitsOfCurrentBranch}
				}
				if self.c.Contexts().LocalCommits.AreMultipleItemsSelected() {
					disabledReason = &types.DisabledReason{Text: self.c.Tr.RangeSelectNotSupported}
				}

				// adding this option to index 1
				menuItems = append(
					menuItems[:1],
					append(
						[]*types.MenuItem{
							{
								Label:          fmt.Sprintf(self.c.Tr.MovePatchToSelectedCommit, selectedCommit.Hash()),
								Tooltip:        self.c.Tr.MovePatchToSelectedCommitTooltip,
								OnPress:        self.handleMovePatchToSelectedCommit,
								Keys:           menuKey('m'),
								DisabledReason: disabledReason,
							},
						}, menuItems[1:]...,
					)...,
				)
			}
		}
	}

	menuItems = append(menuItems, []*types.MenuItem{
		{
			Label:   self.c.Tr.SavePatch,
			Tooltip: self.c.Tr.SavePatchTooltip,
			OnPress: self.handleSavePatchToFile,
			Key:     's',
		},
		{
			Label:   self.c.Tr.CopyPatchToClipboard,
			OnPress: func() error { return self.copyPatchToClipboard() },
			Keys:    menuKey('y'),
		},
	}...)

	return self.c.Menu(types.CreateMenuOptions{Title: self.c.Tr.PatchOptionsTitle, Items: menuItems})
}

func (self *CustomPatchOptionsMenuAction) getPatchCommitIndex() int {
	for index, commit := range self.c.Model().Commits {
		if commit.Hash() == self.c.Git().Patch.PatchBuilder.To {
			return index
		}
	}
	return -1
}

// isPatchFromCommitOfOtherBranch reports whether the commit that the patch was
// built from is a commit of another branch, which a rebase of the current branch
// can't change. This is the case if the commit was on the current branch when the
// patch was built, but another branch was checked out since.
func (self *CustomPatchOptionsMenuAction) isPatchFromCommitOfOtherBranch() bool {
	commitIndex := self.getPatchCommitIndex()
	return commitIndex != -1 && self.c.Model().Commits[commitIndex].NotOnCurrentBranch
}

func (self *CustomPatchOptionsMenuAction) isPatchFromMergeCommit() bool {
	commitIndex := self.getPatchCommitIndex()
	return commitIndex != -1 && self.c.Model().Commits[commitIndex].IsMerge()
}

func (self *CustomPatchOptionsMenuAction) handleDeletePatchFromCommit() error {
	commits := self.c.Model().Commits
	commitIndex := self.getPatchCommitIndex()
	return self.c.WithWaitingStatus(self.c.Tr.RebasingStatus, func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.Actions.RemovePatchFromCommit)
		err := self.c.Git().Patch.DeletePatchesFromCommit(commits, commitIndex)
		return self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(err)
	})
}

func (self *CustomPatchOptionsMenuAction) handleMovePatchToSelectedCommit() error {
	commits := self.c.Model().Commits
	commitIndex := self.getPatchCommitIndex()
	toCommitIndex := self.c.Contexts().LocalCommits.GetSelectedLineIdx()
	return self.c.WithWaitingStatus(self.c.Tr.RebasingStatus, func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.Actions.MovePatchToSelectedCommit)
		err := self.c.Git().Patch.MovePatchToSelectedCommit(commits, commitIndex, toCommitIndex)
		return self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(err)
	})
}

func (self *CustomPatchOptionsMenuAction) handleMovePatchIntoWorkingTree() error {
	mustStash := self.c.Helpers().WorkingTree.IsWorkingTreeDirtyExceptSubmodules()
	return self.c.ConfirmIf(mustStash, types.ConfirmOpts{
		Title:  self.c.Tr.MustStashTitle,
		Prompt: self.c.Tr.MustStashWarning,
		HandleConfirm: func() error {
			commits := self.c.Model().Commits
			commitIndex := self.getPatchCommitIndex()
			return self.c.WithWaitingStatus(self.c.Tr.RebasingStatus, func(gocui.Task) error {
				self.c.LogAction(self.c.Tr.Actions.MovePatchIntoIndex)
				err := self.c.Git().Patch.MovePatchIntoIndex(commits, commitIndex, mustStash)
				return self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(err)
			})
		},
	})
}

func (self *CustomPatchOptionsMenuAction) handlePullPatchIntoNewCommit() error {
	return self.pullPatchIntoNewCommit(false)
}

func (self *CustomPatchOptionsMenuAction) handlePullPatchIntoNewCommitBefore() error {
	return self.pullPatchIntoNewCommit(true)
}

func (self *CustomPatchOptionsMenuAction) pullPatchIntoNewCommit(beforeOriginalCommit bool) error {
	commitIndex := self.getPatchCommitIndex()
	self.c.Helpers().Commits.OpenCommitMessagePanel(
		&helpers.OpenCommitMessagePanelOpts{
			// Pass a commit index of one less than the moved-from commit, so that
			// you can press up arrow once to recall the original commit message:
			CommitIndex:      commitIndex - 1,
			InitialMessage:   "",
			SummaryTitle:     self.c.Tr.CommitSummaryTitle,
			DescriptionTitle: self.c.Tr.CommitDescriptionTitle,
			PreserveMessage:  false,
			SkipHooks:        self.c.Git().Commit.ShouldSkipHooks,
			OnConfirm: func(summary string, description string) error {
				commits := self.c.Model().Commits
				self.c.Helpers().Commits.CloseCommitMessagePanel()
				return self.c.WithWaitingStatus(self.c.Tr.RebasingStatus, func(gocui.Task) error {
					self.c.LogAction(self.c.Tr.Actions.MovePatchIntoNewCommit)
					var result error
					if beforeOriginalCommit {
						result = self.c.Git().Patch.PullPatchIntoNewCommitBefore(commits, commitIndex, summary, description)
					} else {
						result = self.c.Git().Patch.PullPatchIntoNewCommit(commits, commitIndex, summary, description)
					}
					if err := self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(result); err != nil {
						return err
					}
					// If the rebase stopped at conflicts, CheckMergeOrRebase has asked the
					// user how to handle them; focusing the commits view would close that
					// popup.
					if result != nil {
						return nil
					}
					self.c.OnUIThread(func() error {
						self.c.Context().Push(self.c.Contexts().LocalCommits, types.OnFocusOpts{})
						return nil
					})
					return nil
				})
			},
		},
	)

	return nil
}

func (self *CustomPatchOptionsMenuAction) handleApplyPatch(reverse bool) error {
	affectedUnstagedFiles := self.getAffectedUnstagedFiles()

	mustStageFiles := len(affectedUnstagedFiles) > 0
	return self.c.ConfirmIf(mustStageFiles, types.ConfirmOpts{
		Title:  self.c.Tr.MustStageFilesAffectedByPatchTitle,
		Prompt: self.c.Tr.MustStageFilesAffectedByPatchWarning,
		HandleConfirm: func() error {
			action := self.c.Tr.Actions.ApplyPatch
			if reverse {
				action = "Apply patch in reverse"
			}
			self.c.LogAction(action)

			if mustStageFiles {
				if err := self.c.Git().WorkingTree.StageFiles(affectedUnstagedFiles, nil); err != nil {
					return err
				}
			}

			if err := self.c.Git().Patch.ApplyCustomPatch(reverse, true); err != nil {
				return err
			}

			self.c.Refresh(types.RefreshOptions{})
			return nil
		},
	})
}

func (self *CustomPatchOptionsMenuAction) handleSavePatchToFile() error {
	patch := self.c.Git().Patch.PatchBuilder.RenderAggregatedPatch(true)

	self.c.Prompt(types.PromptOpts{
		Title: self.c.Tr.SavePatchTitle,
		HandleConfirm: func(path string) error {
			path = strings.TrimSpace(path)
			if !filepath.IsAbs(path) {
				path = filepath.Join(self.c.Git().RepoPaths.WorktreePath(), path)
			}
			path = filepath.Clean(path)

			self.c.LogAction(self.c.Tr.Actions.SavePatchToFile)
			if err := self.c.OS().CreateFileWithContent(path, patch); err != nil {
				return err
			}

			self.c.Toast(fmt.Sprintf(self.c.Tr.PatchSavedToFile, path))
			return nil
		},
	})

	return nil
}

func (self *CustomPatchOptionsMenuAction) copyPatchToClipboard() error {
	patch := self.c.Git().Patch.PatchBuilder.RenderAggregatedPatch(true)

	self.c.LogAction(self.c.Tr.Actions.CopyPatchToClipboard)
	if err := self.c.OS().CopyToClipboard(patch); err != nil {
		return err
	}

	self.c.Toast(self.c.Tr.PatchCopiedToClipboard)

	return nil
}

// Returns a list of files that have unstaged changes and are contained in the patch.
func (self *CustomPatchOptionsMenuAction) getAffectedUnstagedFiles() []string {
	unstagedFiles := set.NewFromSlice(lo.FilterMap(self.c.Model().Files, func(f *models.File, _ int) (string, bool) {
		if f.GetHasUnstagedChanges() {
			return f.GetPath(), true
		}
		return "", false
	}))

	return lo.Filter(self.c.Git().Patch.PatchBuilder.AllFilesInPatch(), func(patchFile string, _ int) bool {
		return unstagedFiles.Includes(patchFile)
	})
}
