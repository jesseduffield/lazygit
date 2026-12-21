package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type HelperCommon struct {
	*common.Common
	types.IGuiCommon
	IGetContexts
}

type IGetContexts interface {
	Contexts() *context.ContextTree
}

type Helpers struct {
	Refs           *RefsHelper
	Bisect         *BisectHelper
	Suggestions    *SuggestionsHelper
	Files          *FilesHelper
	WorkingTree    *WorkingTreeHelper
	BranchesHelper *BranchesHelper
	BranchLog      *BranchLogHelper
	Tags           *TagsHelper
	MergeAndRebase *MergeAndRebaseHelper
	MergeConflicts *MergeConflictsHelper
	CherryPick     *CherryPickHelper
	Host           *HostHelper
	CustomPatch    *CustomPatchHelper
	GPG            *GpgHelper
	Upstream       *UpstreamHelper
	AmendHelper    *AmendHelper
	FixupHelper    *FixupHelper
	Commits        *CommitsHelper
	SuspendResume  *SuspendResumeHelper
	Snake          *SnakeHelper
	// lives in context package because our contexts need it to render to main
	Diff                 *DiffHelper
	DiffLine             *DiffLineHelper
	CommitJump           *CommitJumpHelper
	LineOrigin           *LineOriginHelper
	ConflictOrigin       *ConflictOriginHelper
	Requests             *RequestsHelper
	Repos                *ReposHelper
	RecordDirectory      *RecordDirectoryHelper
	Update               *UpdateHelper
	Window               *WindowHelper
	View                 *ViewHelper
	Refresh              *RefreshHelper
	Confirmation         *ConfirmationHelper
	Mode                 *ModeHelper
	AppStatus            *AppStatusHelper
	InlineStatus         *InlineStatusHelper
	WindowArrangement    *WindowArrangementHelper
	SidePanelResize      *SidePanelResizeHelper
	Search               *SearchHelper
	Worktree             *WorktreeHelper
	SubCommits           *SubCommitsHelper
	CommitMessageOverlay *CommitMessageOverlayHelper
	HandPickedRefs       *HandPickedRefsHelper
}

func NewStubHelpers() *Helpers {
	return &Helpers{
		Refs:                 &RefsHelper{},
		Bisect:               &BisectHelper{},
		Suggestions:          &SuggestionsHelper{},
		Files:                &FilesHelper{},
		WorkingTree:          &WorkingTreeHelper{},
		BranchLog:            &BranchLogHelper{},
		Tags:                 &TagsHelper{},
		MergeAndRebase:       &MergeAndRebaseHelper{},
		MergeConflicts:       &MergeConflictsHelper{},
		CherryPick:           &CherryPickHelper{},
		Host:                 &HostHelper{},
		CustomPatch:          &CustomPatchHelper{},
		GPG:                  &GpgHelper{},
		Upstream:             &UpstreamHelper{},
		AmendHelper:          &AmendHelper{},
		FixupHelper:          &FixupHelper{},
		Commits:              &CommitsHelper{},
		Snake:                &SnakeHelper{},
		Diff:                 &DiffHelper{},
		DiffLine:             &DiffLineHelper{},
		CommitJump:           &CommitJumpHelper{},
		LineOrigin:           &LineOriginHelper{},
		ConflictOrigin:       &ConflictOriginHelper{},
		Requests:             &RequestsHelper{},
		Repos:                &ReposHelper{},
		RecordDirectory:      &RecordDirectoryHelper{},
		Update:               &UpdateHelper{},
		Window:               &WindowHelper{},
		View:                 &ViewHelper{},
		Refresh:              &RefreshHelper{},
		Confirmation:         &ConfirmationHelper{},
		Mode:                 &ModeHelper{},
		AppStatus:            &AppStatusHelper{},
		InlineStatus:         &InlineStatusHelper{},
		WindowArrangement:    &WindowArrangementHelper{},
		SidePanelResize:      &SidePanelResizeHelper{},
		Search:               &SearchHelper{},
		Worktree:             &WorktreeHelper{},
		SubCommits:           &SubCommitsHelper{},
		CommitMessageOverlay: &CommitMessageOverlayHelper{},
		HandPickedRefs:       &HandPickedRefsHelper{},
	}
}
