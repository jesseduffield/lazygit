package types

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/sasha-s/go-deadlock"
)

type HelperCommon struct {
	*ContextCommon
}

type ContextCommon struct {
	*common.Common
	IGuiCommon
}

type IGuiCommon interface {
	IPopupHandler
	IWaitingStatus

	LogAction(action string)
	LogCommand(cmdStr string, isCommandLine bool)
	// we call this when we want to refetch some models and render the result. Internally calls PostRefreshUpdate
	Refresh(RefreshOptions)
	// Like Refresh, but withholds keyboard input until the refreshed state is
	// in place: keys pressed while the refresh is in flight are buffered and
	// replayed once its model and view updates have run, instead of being
	// handled against the stale, pre-refresh state. Use it when the very next
	// keypress may depend on what the refresh produces — e.g. staging a hunk,
	// where the refresh moves the selection to the next stageable hunk that
	// the next press is meant to stage. Keep it to quick, narrow-scoped
	// refreshes: one that includes COMMITS (or refreshes everything) can take
	// very long in large repos and should usually not block input unless
	// there's a very good reason (switching repos is one such example).
	RefreshBlockingInput(RefreshOptions)
	// Like Refresh, but for callers running on a worker goroutine (e.g. inside
	// a WithWaitingStatus handler) rather than the UI thread. The refresh
	// captures the model/context state it needs on the UI thread before doing
	// its git work; knowing which thread the caller is on lets it capture
	// inline (UI thread) or hop across (worker) without racing or deadlocking.
	RefreshFromWorker(RefreshOptions)
	// we call this when we've changed something in the view model but not the actual model,
	// e.g. expanding or collapsing a folder in a file view. Calling 'Refresh' in this
	// case would be overkill, although refresh will internally call 'PostRefreshUpdate'.
	// It re-focuses the context's selection, which scrolls it into view.
	PostRefreshUpdate(Context)
	// Like PostRefreshUpdate, with control over scrolling and whether to update
	// the main view.
	PostRefreshUpdateWithOptions(Context, OnFocusOpts)

	// renders string to a view without resetting its origin
	SetViewContent(view *gocui.View, content string)
	// resets cursor and origin of view. Often used before calling SetViewContent
	ResetViewOrigin(view *gocui.View)

	// this just re-renders the screen
	Render()
	// allows rendering to main views (i.e. the ones to the right of the side panel)
	// in such a way that avoids concurrency issues when there are slow commands
	// to display the output of
	RenderToMainViews(opts RefreshMainOpts)
	// used purely for the sake of RenderToMainViews to provide the pair of main views we want to render to
	MainViewPairs() MainViewPairs

	// return the view buffer manager for the given view, or nil if it doesn't have one
	GetViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager

	// return the view buffer manager for the given view, making one if the view has
	// never rendered anything, for saying something about a render still to come
	GetOrCreateViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager

	// read enough lines into the given view's buffer to fill it at its current
	// scroll position, plus some read-ahead for smooth scrolling
	ReadLinesToFillView(view *gocui.View)

	// returns true if command completed successfully
	RunSubprocess(cmdObj *oscommands.CmdObj) (bool, error)
	RunSubprocessAndRefresh(*oscommands.CmdObj) error

	Suspend() error
	Resume() error

	// Pause or resume the background routines. Calls nest, so every pause must be balanced
	// by a resume.
	PauseBackgroundRefreshes(pause bool)

	// NextFilesRefreshToken atomically increments and retruns the files refresh
	// token. Used by file-staging operations in SVN repos to cancel stale
	// in-flight file refreshes: each staging operation calls this to get a new
	// token, and a refresh whose token no longer matches the current value is
	// dropped before it can overwrite the model with stale data.
	NextFilesRefreshToken() int64

	// ResetFilesRefreshToken sets the files refresh token back to 0 only if it
	// still equals token, so that subsequent background timer refreshes (which
	// carry token=0) apply normally without clobbering a newer staging
	// operation's token. Called when a staging operation fails before it can
	// dispatch its own refresh.
	ResetFilesRefreshToken(token int64)

	Context() IContextMgr
	ContextForKey(key ContextKey) Context

	GetConfig() config.AppConfigurer
	// Reads state.yml. If it can't be read, logs the error and returns the defaults.
	ReadAppState() *config.AppState
	// Calls update to change state.yml, and logs any error.
	UpdateAppState(update func(state *config.AppState))

	// Runs the given function on the UI thread (this is for things like showing a popup asking a user for input).
	// Only necessary to call if you're not already on the UI thread i.e. you're inside a goroutine.
	// All controller handlers are executed on the UI thread.
	OnUIThread(f func() error)
	// Like OnUIThread, but for work triggered by a background routine, so it
	// doesn't count towards lazygit being busy (see the *Background methods on
	// gocui.Gui and repo-switch safety).
	OnUIThreadBackground(f func() error)
	// Like OnUIThread, but signals that the callback only modifies view
	// content (e.g. spinner), allows the event loop to skip
	// the expensive layout recalculation when only content changed.
	OnUIThreadContentOnly(f func() error)
	// Like OnUIThreadContentOnly, but for background work (see OnUIThreadBackground).
	OnUIThreadContentOnlyBackground(f func() error)
	// Runs a function in a goroutine. Use this whenever you want to run a goroutine and keep track of the fact
	// that lazygit is still busy. See docs/dev/Busy.md
	OnWorker(f func(gocui.Task) error)
	// Like OnWorker, but for a background routine (or work it triggers), so it
	// doesn't count towards lazygit being busy (see OnUIThreadBackground).
	OnWorkerBackground(f func(gocui.Task) error)
	// Function to call at the end of our 'layout' function which renders views
	// For example, you may want a view's line to be focused only after that view is
	// resized, if in accordion mode.
	AfterLayout(f func() error)

	// returns the gocui Gui struct. There is a good chance you don't actually want to use
	// this struct and instead want to use another method above
	GocuiGui() *gocui.Gui

	Views() Views

	Git() *commands.GitCommand
	OS() *oscommands.OSCommand
	Model() *Model

	Modes() *Modes

	Mutexes() *Mutexes

	State() IStateAccessor

	KeybindingsOpts() KeybindingsOpts
	CallKeybindingHandler(binding *Binding) error

	ResetKeybindings()

	// hopefully we can remove this once we've moved all our keybinding stuff out of the gui god struct.
	GetInitialKeybindingsWithCustomCommands() ([]*Binding, []*gocui.ViewMouseBinding)

	// Returns true if we're running an integration test
	RunningIntegrationTest() bool

	// Returns true if we're in a demo recording/playback
	InDemo() bool
}

type IModeMgr interface {
	IsAnyModeActive() bool
}

type IPopupHandler interface {
	// The global error handler for gocui. Not to be used by application code.
	ErrorHandler(err error) error
	// Shows a notification popup with the given title and message to the user.
	//
	// This is a convenience wrapper around Confirm(), thus the popup can be closed using both 'Enter' and 'ESC'.
	Alert(title string, message string)
	// Shows a popup asking the user for confirmation.
	Confirm(opts ConfirmOpts)
	// Shows a popup asking the user for confirmation if condition is true; otherwise, the HandleConfirm function is called directly.
	ConfirmIf(condition bool, opts ConfirmOpts) error
	// Shows a popup prompting the user for input.
	Prompt(opts PromptOpts)
	Menu(opts CreateMenuOptions) error
	Toast(message string)
	ErrorToast(message string)
	SetToastFunc(func(string, ToastKind))
	GetPromptInput() string
}

type IWaitingStatus interface {
	// WithWaitingStatus wraps a function and shows a waiting status while the
	// function is still executing. The function runs on a worker and counts as
	// lazygit being busy, so lazygit refuses to switch repos until it returns.
	// The background routines pause in the meantime, so that they don't refresh
	// from an intermediate state of the operation.
	WithWaitingStatus(message string, f func(gocui.Task) error) error

	// WithBackgroundWaitingStatus shows a waiting status while f runs on a worker.
	// Unlike WithWaitingStatus, it doesn't count as lazygit being busy, and it
	// doesn't pause the background routines. Use it for work that has nothing to
	// do with the repo, e.g. downloading an update, so that the user can keep
	// working and even switch repos in the meantime.
	WithBackgroundWaitingStatus(message string, f func() error) error

	// WithWaitingStatusBlockingInput is like WithWaitingStatus, but it also blocks
	// keyboard input for the whole duration of the operation: keys the user presses
	// while it runs are buffered and replayed against the post-operation state (see
	// gocui.BeginBlockingEvents). Use it for operations whose following keypress
	// depends on the state they produce, e.g. ones that manipulate an in-progress
	// rebase or otherwise rewrite commits, where a racing keypress would target the
	// wrong commit or todo.
	//
	// Must be called on the UI thread, so that no keypress can slip through
	// before input is blocked.
	WithWaitingStatusBlockingInput(opts WaitingStatusOpts, f func(gocui.Task) error) error

	// Wraps a function, attaching the given operation to the given item while
	// the function is executing, and also causes the given context to be
	// redrawn periodically. This allows the operation to be visualized with a
	// spinning loader animation (e.g. when a branch is being pushed).
	//
	// Like WithWaitingStatus, the function runs on a worker and counts as
	// lazygit being busy, and the background routines pause until it returns.
	WithInlineStatus(item HasUrn, operation ItemOperation, contextKey ContextKey, f func(gocui.Task) error) error
}

type WaitingStatusOpts struct {
	// The message shown alongside the spinner while the operation runs.
	Message string

	// When set, the working tree state mode (the yellow
	// "Rebasing"/"Merging"/"Cherry-picking"/"Reverting" indicator, along with
	// its abort button) stays hidden until the operation is done. Set it for
	// operations that drive such a state themselves: the state they leave on
	// disk while they run is transient, so surfacing it would flash the
	// indicator on and offer to abort a sequence that lazygit is in the middle
	// of running.
	HideWorkingTreeState bool
}

type ToastKind int

const (
	ToastKindStatus ToastKind = iota
	ToastKindError
)

type CreateMenuOptions struct {
	Title                      string
	Prompt                     string // a message that will be displayed above the menu options
	Items                      []*MenuItem
	HideCancel                 bool
	OnCancel                   func() error // called when the menu is dismissed without selecting an item
	ColumnAlignment            []utils.Alignment
	AllowFilteringKeybindings  bool
	KeepConflictingKeybindings bool // if true, the keybindings that match essential bindings such as confirm or return will not be removed from menu items
	// Keys that close the menu like cancelling does, in addition to the ones
	// configured for that. In a menu that filters as you type, the printable ones
	// among them stop closing it once the user starts typing a filter, because
	// from then on they are filter text.
	CloseKeys []gocui.Key
	// if true, the menu has a filter row of its own and filters its items as the
	// user types, instead of being filtered through the search prompt. Only for
	// menus whose items don't have keybindings of their own, because those keys
	// would clash with typing.
	FilterAsYouType bool
	// Called on the UI thread right before the menu is created; if it returns
	// true, the menu isn't created. For menus that lazygit opens on its own,
	// to check whether they would get in the user's way by then.
	Skip func() bool
	// The index of the item that is selected when the menu opens
	SelectedIdx int
}

type CreatePopupPanelOpts struct {
	HasLoader              bool
	Editable               bool
	Title                  string
	Prompt                 string
	HandleConfirm          func() error
	HandleConfirmPrompt    func(string) error
	HandleClose            func() error
	HandleDeleteSuggestion func(int) error

	FindSuggestionsFunc func(string) []*Suggestion
	Mask                bool
	AllowEditSuggestion bool
	AllowEmptyInput     bool
	PreserveWhitespace  bool
}

type ConfirmOpts struct {
	Title               string
	Prompt              string
	HandleConfirm       func() error
	HandleClose         func() error
	FindSuggestionsFunc func(string) []*Suggestion
	Editable            bool
	Mask                bool
}

type PromptOpts struct {
	Title               string
	InitialContent      string
	FindSuggestionsFunc func(string) []*Suggestion
	HandleConfirm       func(string) error
	AllowEditSuggestion bool
	AllowEmptyInput     bool
	PreserveWhitespace  bool
	// CAPTURE THIS
	HandleClose            func() error
	HandleDeleteSuggestion func(int) error
	Mask                   bool
}

type MenuSection struct {
	Title  string
	Column int // The column that this section title should be aligned with
}

type DisabledReason struct {
	Text string

	// When trying to invoke a disabled key binding or menu item, we normally
	// show the disabled reason as a toast; setting this to true shows it as an
	// error panel instead. This is useful if the text is very long, or if it is
	// important enough to show it more prominently, or both.
	ShowErrorInPanel bool

	// If true, the keybinding dispatch mechanism will continue to look for
	// other handlers for the keypress.
	AllowFurtherDispatching bool
}

type MenuWidget int

const (
	MenuWidgetNone MenuWidget = iota
	MenuWidgetRadioButtonSelected
	MenuWidgetRadioButtonUnselected
	MenuWidgetCheckboxSelected
	MenuWidgetCheckboxUnselected
)

func MakeMenuRadioButton(value bool) MenuWidget {
	if value {
		return MenuWidgetRadioButtonSelected
	}
	return MenuWidgetRadioButtonUnselected
}

func MakeMenuCheckBox(value bool) MenuWidget {
	if value {
		return MenuWidgetCheckboxSelected
	}
	return MenuWidgetCheckboxUnselected
}

type MenuItem struct {
	Label string

	// alternative to Label. Allows specifying columns which will be auto-aligned
	LabelColumns []string

	// The strings that filtering the menu matches against, for menus that
	// abbreviate their columns to keep them narrow. If nil, LabelColumns are
	// matched, so that a menu only needs to set this if what it displays is not
	// the full text.
	FilterColumns []string

	OnPress func() error

	// Only applies when Label is used
	OpensMenu bool

	// If Keys is non-empty, the user can press any of these keys to invoke the
	// menu item, as opposed to having to navigate to it. Only the first key is
	// shown in the menu; the alternates are matched silently.
	Keys []gocui.Key

	// A widget to show in front of the menu item. Supported widget types are
	// checkboxes and radio buttons,
	// This only handles the rendering of the widget; the behavior needs to be
	// provided by the client.
	Widget MenuWidget

	// The tooltip will be displayed upon highlighting the menu item
	Tooltip string

	// If non-nil, show this in a tooltip, style the menu item as disabled,
	// and refuse to invoke the command
	DisabledReason *DisabledReason

	// Can be used to group menu items into sections with headers. MenuItems
	// with the same Section should be contiguous, and will automatically get a
	// section header. If nil, the item is not part of a section.
	// Note that pointer comparison is used to determine whether two menu items
	// belong to the same section, so make sure all your items in a given
	// section point to the same MenuSection instance.
	Section *MenuSection
}

// Defining this for the sake of conforming to the HasID interface, which is used
// in list contexts.
func (self *MenuItem) ID() string {
	return self.Label
}

// HandPickedRefs are the sorted full names of the refs whose commits the user
// picked for the commits panel to show (see HandPickedRefsHelper)
type HandPickedRefs []string

// Includes returns whether the user picked ref
func (self HandPickedRefs) Includes(ref models.Ref) bool {
	_, found := slices.BinarySearch(self, ref.FullRefName())
	return found
}

type Model struct {
	CommitFiles     []*models.CommitFile
	Files           []*models.File
	Submodules      []*models.SubmoduleConfig
	Branches        []*models.Branch
	Commits         []*models.Commit
	StashEntries    []*models.StashEntry
	SubCommits      []*models.Commit
	Remotes         []*models.Remote
	Worktrees       []*models.Worktree
	PullRequests    []*models.GithubPullRequest
	PullRequestsMap map[string]*models.GithubPullRequest

	// FilteredReflogCommits are the ones that appear in the reflog panel.
	// When in filtering mode we only include the ones that match the given path
	FilteredReflogCommits []*models.Commit
	// ReflogCommits are the ones used by the branches panel to obtain recency values,
	// and for the undo functionality.
	// If we're not in filtering mode, CommitFiles and FilteredReflogCommits will be
	// one and the same
	ReflogCommits []*models.Commit

	// The commits of Commits that git log returned, with what the next
	// refresh needs to reuse them; nil if it can't
	CommitLog *git_commands.CommitLog
	// The same for SubCommits
	SubCommitLog *git_commands.CommitLog

	BisectInfo                          *git_commands.BisectInfo
	WorkingTreeStateAtLastCommitRefresh models.WorkingTreeState
	CommitsWereFilteredAtLastRefresh    bool
	RemoteBranches                      []*models.RemoteBranch
	Tags                                []*models.Tag

	// The state of the working tree at the time of the last refresh, whatever
	// its scope was. This is for rendering; to find out what state an operation
	// has left the working tree in, call Git().Status.WorkingTreeState().
	WorkingTreeState models.WorkingTreeState

	// Name of the currently checked out branch. This will be set even when
	// we're on a detached head because we're rebasing or bisecting.
	CheckedOutBranch string

	// The list is replaced when it changes, never modified
	HandPickedRefs HandPickedRefs

	MainBranches *git_commands.MainBranches

	Authors map[string]*models.Author

	HashPool *utils.StringPool
}

type Mutexes struct {
	SubprocessMutex deadlock.Mutex
}

// A long-running operation associated with an item. For example, we'll show
// that a branch is being pushed from so that there's visual feedback about
// what's happening and so that you can see multiple branches' concurrent
// operations
type ItemOperation int

const (
	ItemOperationNone ItemOperation = iota
	ItemOperationPushing
	ItemOperationPulling
	ItemOperationFastForwarding
	ItemOperationDeleting
	ItemOperationFetching
	ItemOperationCheckingOut
)

type HasUrn interface {
	URN() string
}

// RepoLocation is everything it takes to open a repo again: the directory to
// change to, plus the environment telling git where the repo is for the repos
// git can't find from that directory (see RepoPaths.GitLocationEnvVars), which
// is empty for all the others.
type RepoLocation struct {
	Path               string
	GitLocationEnvVars []string
}

type IStateAccessor interface {
	GetRepoPathStack() *utils.Stack[RepoLocation]
	GetRepoState() IRepoStateAccessor
	GetDiffRendererConfigManager() *config.DiffRendererConfigManager
	GetDiffOptionsManager() *config.DiffOptionsManager
	GetShowExtrasWindow() bool
	SetShowExtrasWindow(bool)
	GetSidePanelSizes() map[config.SidePanelLayout][]config.SidePanelSize
	SetSidePanelSizes(map[config.SidePanelLayout][]config.SidePanelSize)
	GetRetainOriginalDir() bool
	SetRetainOriginalDir(bool)
	GetItemOperation(item HasUrn) ItemOperation
	SetItemOperation(item HasUrn, operation ItemOperation)
	ClearItemOperation(item HasUrn)

	// A counter that is bumped every time we switch to a different repository
	// (see Gui.resetState). A refresh captures it when it starts and carries it
	// through to onUIThreadUnlessRepoChanged, so that a model update computed for
	// one repo can be dropped rather than applied to another if the user switched
	// repos while the refresh was in flight.
	GetRepoGeneration() int
}

type IRepoStateAccessor interface {
	GetViewsSetup() bool
	GetWindowViewNameMap() *utils.ThreadSafeMap[string, string]
	GetStartupStage() StartupStage
	SetStartupStage(stage StartupStage)
	GetCurrentPopupOpts() *CreatePopupPanelOpts
	SetCurrentPopupOpts(*CreatePopupPanelOpts)
	GetScreenMode() ScreenMode
	SetScreenMode(ScreenMode)
	InSearchPrompt() bool
	GetSearchState() *SearchState
	SetMainPanes(MainPanes)
	GetMainPanes() MainPanes
	GetMainViewLogs() *MainViewLogs
	GetMergeOrRebaseStartedInLazygit() bool
	SetMergeOrRebaseStartedInLazygit(bool)
	GetCommitGraphOffered() bool
	SetCommitGraphOffered(bool)
}

// startup stages so we don't need to load everything at once
type StartupStage int

const (
	INITIAL StartupStage = iota
	COMPLETE
)

// screen sizing determines how much space your selected window takes up (window
// as in panel, not your terminal's window). Sometimes you want a bit more space
// to see the contents of a panel, and this keeps track of how much maximisation
// you've set
type ScreenMode int

const (
	SCREEN_NORMAL ScreenMode = iota
	SCREEN_HALF
	SCREEN_FULL
)

func ParseScreenMode(screenModeArg string) ScreenMode {
	switch screenModeArg {
	case "half":
		return SCREEN_HALF
	case "full":
		return SCREEN_FULL
	default:
		return SCREEN_NORMAL
	}
}

// Returning this error from a handler quits lazygit like gocui.ErrQuit does,
// and then prints the message in the terminal.
type ErrQuitWithMessage struct {
	Message string
}

func (e *ErrQuitWithMessage) Error() string {
	return e.Message
}

func (e *ErrQuitWithMessage) Unwrap() error {
	return gocui.ErrQuit
}
