package gui

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/services/custom_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/status"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

func (gui *Gui) Helpers() *helpers.Helpers {
	return gui.helpers
}

// Note, the order of controllers determines the order in which keybindings appear
// in the keybinding menu: the earlier that the controller is attached to a context,
// the lower in the list the keybindings will appear.
func (gui *Gui) resetHelpersAndControllers() {
	if gui.helpers != nil {
		// The commits that a jump waits for in the repo that we leave won't
		// arrive any more
		gui.helpers.CommitJump.EndWaitingJump()
	}

	for _, context := range gui.Contexts().Flatten() {
		context.ClearAllAttachedControllerFunctions()
	}

	helperCommon := gui.c
	recordDirectoryHelper := helpers.NewRecordDirectoryHelper(helperCommon)
	reposHelper := helpers.NewRecentReposHelper(helperCommon, recordDirectoryHelper, gui.onSwitchToNewRepo)
	rebaseHelper := helpers.NewMergeAndRebaseHelper(helperCommon)
	refsHelper := helpers.NewRefsHelper(helperCommon, rebaseHelper)
	suggestionsHelper := helpers.NewSuggestionsHelper(helperCommon)
	worktreeHelper := helpers.NewWorktreeHelper(helperCommon, reposHelper, refsHelper, suggestionsHelper)

	setCommitSummary := gui.getCommitMessageSetTextareaTextFn(func() *gocui.View { return gui.Views.CommitMessage })
	setCommitDescription := gui.getCommitMessageSetTextareaTextFn(func() *gocui.View { return gui.Views.CommitDescription })
	getCommitSummary := func() string {
		return gui.Views.CommitMessage.TextArea.GetContent()
	}

	getCommitDescription := func() string {
		return gui.Views.CommitDescription.TextArea.GetContent()
	}
	getUnwrappedCommitDescription := func() string {
		return gui.Views.CommitDescription.TextArea.GetUnwrappedContent()
	}
	commitsHelper := helpers.NewCommitsHelper(helperCommon,
		getCommitSummary,
		setCommitSummary,
		getCommitDescription,
		getUnwrappedCommitDescription,
		setCommitDescription,
	)

	gpgHelper := helpers.NewGpgHelper(helperCommon)
	viewHelper := helpers.NewViewHelper(helperCommon, gui.State.Contexts)
	customPatchHelper := helpers.NewCustomPatchHelper(helperCommon)
	mergeConflictsHelper := helpers.NewMergeConflictsHelper(helperCommon)
	// The refresh helper needs the search helper, so it is created after it
	var refreshHelper *helpers.RefreshHelper
	handPickedRefsHelper := helpers.NewHandPickedRefsHelper(helperCommon)
	searchHelper := helpers.NewSearchHelper(helperCommon, func(context types.Context) bool {
		return refreshHelper.HasMoreToLoad(context)
	})

	refreshHelper = helpers.NewRefreshHelper(
		helperCommon,
		refsHelper,
		rebaseHelper,
		mergeConflictsHelper,
		worktreeHelper,
		searchHelper,
		helpers.NewCommitGraphHelper(helperCommon),
		handPickedRefsHelper,
		reposHelper,
	)
	diffLineHelper := helpers.NewDiffLineHelper(helperCommon)
	filesHelper := helpers.NewFilesHelper(helperCommon)
	diffHelper := helpers.NewDiffHelper(helperCommon, diffLineHelper, filesHelper)
	cherryPickHelper := helpers.NewCherryPickHelper(
		helperCommon,
		rebaseHelper,
	)
	bisectHelper := helpers.NewBisectHelper(helperCommon)
	windowHelper := helpers.NewWindowHelper(helperCommon, viewHelper)
	confirmationHelper := helpers.NewConfirmationHelper(helperCommon)
	modeHelper := helpers.NewModeHelper(
		helperCommon,
		diffHelper,
		customPatchHelper,
		cherryPickHelper,
		rebaseHelper,
		bisectHelper,
	)
	appStatusHelper := helpers.NewAppStatusHelper(
		helperCommon,
		func() *status.StatusManager { return gui.statusManager },
		modeHelper,
	)
	commitJumpHelper := helpers.NewCommitJumpHelper(helperCommon, refreshHelper, diffLineHelper, appStatusHelper,
		mergeConflictsHelper)
	subCommitsHelper := helpers.NewSubCommitsHelper(helperCommon, refreshHelper)
	lineOriginHelper := helpers.NewLineOriginHelper(helperCommon, commitJumpHelper, subCommitsHelper)
	conflictOriginHelper := helpers.NewConflictOriginHelper(helperCommon, lineOriginHelper, commitJumpHelper,
		subCommitsHelper)
	requestsHelper := helpers.NewRequestsHelper(
		helperCommon, lineOriginHelper, reposHelper, diffHelper, modeHelper, windowHelper)

	gui.helpers = &helpers.Helpers{
		Refs:            refsHelper,
		Host:            helpers.NewHostHelper(helperCommon),
		CustomPatch:     customPatchHelper,
		Bisect:          bisectHelper,
		Suggestions:     suggestionsHelper,
		Files:           filesHelper,
		WorkingTree:     helpers.NewWorkingTreeHelper(helperCommon, refsHelper, commitsHelper, gpgHelper, rebaseHelper),
		Tags:            helpers.NewTagsHelper(helperCommon, commitsHelper, gpgHelper),
		BranchesHelper:  helpers.NewBranchesHelper(helperCommon, worktreeHelper),
		BranchLog:       helpers.NewBranchLogHelper(helperCommon),
		GPG:             helpers.NewGpgHelper(helperCommon),
		MergeAndRebase:  rebaseHelper,
		MergeConflicts:  mergeConflictsHelper,
		CherryPick:      cherryPickHelper,
		Upstream:        helpers.NewUpstreamHelper(helperCommon, suggestionsHelper.GetRemoteBranchesSuggestionsFunc),
		AmendHelper:     helpers.NewAmendHelper(helperCommon, gpgHelper),
		FixupHelper:     helpers.NewFixupHelper(helperCommon),
		Commits:         commitsHelper,
		SuspendResume:   helpers.NewSuspendResumeHelper(helperCommon),
		Snake:           helpers.NewSnakeHelper(helperCommon),
		Diff:            diffHelper,
		DiffLine:        diffLineHelper,
		CommitJump:      commitJumpHelper,
		LineOrigin:      lineOriginHelper,
		ConflictOrigin:  conflictOriginHelper,
		Requests:        requestsHelper,
		Repos:           reposHelper,
		RecordDirectory: recordDirectoryHelper,
		Update:          helpers.NewUpdateHelper(helperCommon, gui.Updater, gui.waitForIntro.Wait),
		Window:          windowHelper,
		View:            viewHelper,
		Refresh:         refreshHelper,
		Confirmation:    confirmationHelper,
		Mode:            modeHelper,
		AppStatus:       appStatusHelper,
		InlineStatus:    helpers.NewInlineStatusHelper(helperCommon, windowHelper),
		SidePanelResize: helpers.NewSidePanelResizeHelper(helperCommon, windowHelper, confirmationHelper),
		WindowArrangement: helpers.NewWindowArrangementHelper(
			gui.c,
			windowHelper,
			modeHelper,
			appStatusHelper,
		),
		Search:               searchHelper,
		Worktree:             worktreeHelper,
		SubCommits:           subCommitsHelper,
		CommitMessageOverlay: helpers.NewCommitMessageOverlayHelper(helperCommon),
		HandPickedRefs:       handPickedRefsHelper,
	}

	gui.CustomCommandsClient = custom_commands.NewClient(
		helperCommon,
		gui.helpers,
	)

	common := controllers.NewControllerCommon(helperCommon, gui)

	listControllerFactory := controllers.NewListControllerFactory(common)
	menuListController := listControllerFactory.Create(gui.State.Contexts.Menu)

	syncController := controllers.NewSyncController(
		common,
	)

	submodulesController := controllers.NewSubmodulesController(common)

	commitMessageController := controllers.NewCommitMessageController(
		common,
	)

	commitDescriptionController := controllers.NewCommitDescriptionController(
		common,
	)

	remoteBranchesController := controllers.NewRemoteBranchesController(common)

	menuController := controllers.NewMenuController(common, menuListController)
	localCommitsController := controllers.NewLocalCommitsController(common, syncController.HandlePull)
	tagsController := controllers.NewTagsController(common)
	filesController := controllers.NewFilesController(
		common,
	)
	mergeConflictsController := controllers.NewMergeConflictsController(common)
	remotesController := controllers.NewRemotesController(
		common,
		func(branches []*models.RemoteBranch) { gui.State.Model.RemoteBranches = branches },
	)
	worktreesController := controllers.NewWorktreesController(common)
	reposController := controllers.NewReposController(common)
	undoController := controllers.NewUndoController(common)
	globalController := controllers.NewGlobalController(common)
	contextLinesController := controllers.NewContextLinesController(common)
	renameSimilarityThresholdController := controllers.NewRenameSimilarityThresholdController(common)
	verticalScrollControllerFactory := controllers.NewVerticalScrollControllerFactory(common)
	horizontalScrollControllerFactory := controllers.NewHorizontalScrollControllerFactory(common)

	branchesController := controllers.NewBranchesController(common)
	gitFlowController := controllers.NewGitFlowController(common)
	stashController := controllers.NewStashController(common)
	commitFilesController := controllers.NewCommitFilesController(common)
	mainViewController := controllers.NewMainViewController(common, gui.State.Contexts.Normal, gui.State.Contexts.NormalSecondary)
	secondaryViewController := controllers.NewMainViewController(common, gui.State.Contexts.NormalSecondary, gui.State.Contexts.Normal)
	snakeController := controllers.NewSnakeController(common)
	reflogCommitsController := controllers.NewReflogCommitsController(common)
	subCommitsController := controllers.NewSubCommitsController(common)
	statusController := controllers.NewStatusController(common)
	commandLogController := controllers.NewCommandLogController(common)
	confirmationController := controllers.NewConfirmationController(common)
	commitMessageOverlayController := controllers.NewCommitMessageOverlayController(common)
	promptController := controllers.NewPromptController(common)
	suggestionsController := controllers.NewSuggestionsController(common)
	jumpToSideWindowController := controllers.NewJumpToSideWindowController(common, gui.handleNextTab)

	sideWindowControllerFactory := controllers.NewSideWindowControllerFactory(common)

	filterControllerFactory := controllers.NewFilterControllerFactory(common)
	for _, context := range gui.c.Context().AllFilterable() {
		controllers.AttachControllers(context, filterControllerFactory.Create(context))
	}

	searchControllerFactory := controllers.NewSearchControllerFactory(common)
	for _, context := range gui.c.Context().AllSearchable() {
		controllers.AttachControllers(context, searchControllerFactory.Create(context))
	}

	// allow for navigating between side window contexts
	for _, context := range []types.Context{
		gui.State.Contexts.Status,
		gui.State.Contexts.Repos,
		gui.State.Contexts.Remotes,
		gui.State.Contexts.Worktrees,
		gui.State.Contexts.Tags,
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Files,
		gui.State.Contexts.Submodules,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.CommitFiles,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.Stash,
	} {
		controllers.AttachControllers(context, sideWindowControllerFactory.Create(context))
	}

	for _, context := range []controllers.CanSwitchToSubCommits{
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Tags,
		gui.State.Contexts.ReflogCommits,
	} {
		controllers.AttachControllers(context, controllers.NewSwitchToSubCommitsController(
			common, context,
		))
	}

	for _, context := range []controllers.CanSwitchToDiffFiles{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.Stash,
	} {
		controllers.AttachControllers(context, controllers.NewSwitchToDiffFilesController(
			common, context,
		))
	}

	for _, context := range []types.Context{
		gui.State.Contexts.Status,
		gui.State.Contexts.Files,
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Tags,
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.CommitFiles,
		gui.State.Contexts.Stash,
	} {
		controllers.AttachControllers(context, controllers.NewSwitchToFocusedMainViewController(
			common, context,
		))
	}

	for _, context := range []controllers.ContainsCommits{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.SubCommits,
	} {
		controllers.AttachControllers(context, controllers.NewBasicCommitsController(common, context))
	}

	for _, context := range []types.Context{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.Files,
		gui.State.Contexts.MergeConflicts,
		gui.State.Contexts.Normal,
		gui.State.Contexts.NormalSecondary,
	} {
		controllers.AttachControllers(context, controllers.NewJumpHistoryController(common, context))
	}

	controllers.AttachControllers(gui.State.Contexts.ReflogCommits,
		reflogCommitsController,
	)

	controllers.AttachControllers(gui.State.Contexts.SubCommits,
		subCommitsController,
	)

	// TODO: add scroll controllers for main panels (need to bring some more functionality across for that e.g. reading more from the currently displayed git command)
	controllers.AttachControllers(gui.State.Contexts.MergeConflicts,
		mergeConflictsController,
		horizontalScrollControllerFactory.Create(gui.State.Contexts.MergeConflicts),
	)

	controllers.AttachControllers(gui.State.Contexts.Normal,
		mainViewController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.Normal),
		horizontalScrollControllerFactory.Create(gui.State.Contexts.Normal),
	)

	controllers.AttachControllers(gui.State.Contexts.NormalSecondary,
		secondaryViewController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.NormalSecondary),
		horizontalScrollControllerFactory.Create(gui.State.Contexts.NormalSecondary),
	)

	controllers.AttachControllers(gui.State.Contexts.Files,
		filesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Tags,
		tagsController,
	)

	controllers.AttachControllers(gui.State.Contexts.Submodules,
		submodulesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Branches,
		branchesController,
		gitFlowController,
	)

	controllers.AttachControllers(gui.State.Contexts.LocalCommits,
		localCommitsController,
	)

	for _, context := range []controllers.CanBisect{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Tags,
	} {
		controllers.AttachControllers(context, controllers.NewBisectController(common, context))
	}

	controllers.AttachControllers(gui.State.Contexts.CommitFiles,
		commitFilesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Remotes,
		remotesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Worktrees,
		worktreesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Repos,
		reposController,
	)

	controllers.AttachControllers(gui.State.Contexts.Stash,
		stashController,
	)

	controllers.AttachControllers(gui.State.Contexts.Menu,
		menuController,
		menuListController,
		horizontalScrollControllerFactory.Create(gui.State.Contexts.Menu),
	)

	controllers.AttachControllers(gui.State.Contexts.CommitMessage,
		commitMessageController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommitDescription,
		commitDescriptionController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.CommitDescription),
	)

	controllers.AttachControllers(gui.State.Contexts.RemoteBranches,
		remoteBranchesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Status,
		statusController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommandLog,
		commandLogController,
	)

	controllers.AttachControllers(gui.State.Contexts.Confirmation,
		confirmationController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommitMessageOverlay,
		commitMessageOverlayController,
		horizontalScrollControllerFactory.Create(gui.State.Contexts.CommitMessageOverlay),
	)

	controllers.AttachControllers(gui.State.Contexts.Prompt,
		promptController,
	)

	controllers.AttachControllers(gui.State.Contexts.Suggestions,
		suggestionsController,
	)

	controllers.AttachControllers(gui.State.Contexts.Search,
		controllers.NewSearchPromptController(common),
	)

	controllers.AttachControllers(gui.State.Contexts.Global,
		undoController,
		globalController,
		contextLinesController,
		renameSimilarityThresholdController,
		jumpToSideWindowController,
		syncController,
	)

	controllers.AttachControllers(gui.State.Contexts.Snake,
		snakeController,
	)

	// this must come last so that we've got our click handlers defined against the context
	for _, context := range gui.c.Context().AllList() {
		if context == gui.State.Contexts.Menu {
			// already attached above, next to the menu controller that delegates to it
			continue
		}
		controllers.AttachControllers(context,
			listControllerFactory.Create(context),
			horizontalScrollControllerFactory.Create(context),
		)
	}
}

func (gui *Gui) getCommitMessageSetTextareaTextFn(getView func() *gocui.View) func(string) {
	return func(text string) {
		// using a getView function so that we don't need to worry about when the view is created
		view := getView()
		view.ClearTextArea()
		view.TextArea.TypeString(text)
		view.RenderTextArea()
	}
}
