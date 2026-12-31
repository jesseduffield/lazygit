package gui

import (
	goContext "context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazycore/pkg/boxlayout"
	appTypes "github.com/jesseduffield/lazygit/pkg/app/types"
	"github.com/jesseduffield/lazygit/pkg/cleanup"
	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/cherrypicking"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/diffing"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/marked_base_commit"
	"github.com/jesseduffield/lazygit/pkg/gui/popup"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/services/custom_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/status"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/integration/components"
	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
	"github.com/jesseduffield/lazygit/pkg/ipc"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/updates"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
)

const StartupPopupVersion = 5

// OverlappingEdges determines if panel edges overlap
var OverlappingEdges = false

type Repo string

// Gui wraps the gocui Gui object which handles rendering and events
type Gui struct {
	*common.Common
	g          *gocui.Gui
	gitVersion *git_commands.GitVersion
	git        *commands.GitCommand
	os         *oscommands.OSCommand

	// this is the state of the GUI for the current repo
	State *GuiRepoState

	// The keys that the user assigned to bindings, as of the last
	// resetKeybindings, for the options view to know which keys other
	// bindings lose to them
	userKeyPrecedence *userKeyPrecedence

	diffRendererConfig *config.DiffRendererConfigManager

	diffOptionsManager *config.DiffOptionsManager

	CustomCommandsClient *custom_commands.Client

	// Unlike the other modes, the cherry-picking mode is shared by all repo
	// states, so that you can copy commits in one worktree or repo and paste
	// them in another.
	cherryPicking *cherrypicking.CherryPicking

	// this is a mapping of repos to gui states, so that we can restore the original
	// gui state when returning from a subrepo.
	// In repos with multiple worktrees, we store a separate repo state per worktree.
	RepoStateMap         map[Repo]*GuiRepoState
	Config               config.AppConfigurer
	Updater              *updates.Updater
	statusManager        *status.StatusManager
	waitForIntro         sync.WaitGroup
	viewBufferManagerMap map[string]*tasks.ViewBufferManager
	// holds a mapping of the main section's view names to the writers that link the
	// files named in the diffstat of what is rendered into them
	diffStatLinkWriterMap map[string]*helpers.DiffStatLinkWriter
	// holds a mapping of view names to the widths that the views had when the
	// command output in them was rendered
	widthsAtRender map[string]int
	// decides when to render the main views again after their width has changed
	mainViewWidthWatcher *mainViewWidthWatcher
	stopChan             chan struct{}

	// Lets the requests that other lazygit processes send run on the UI thread
	requestGate *requestGate

	// when lazygit is opened outside a git directory we want to open to the most
	// recent repo with the recent repos popup showing
	showRecentRepos bool

	// The line of a file whose origin to show once the repo that lazygit
	// started in has loaded, as the --blame option asks. path is "" if there is
	// none.
	blameOnStartup struct {
		path string
		line int
	}

	// The range of lines of the file of the filter that the --line-range
	// option asks to filter the commits by, as lines of the file in the
	// working tree, or nil if there is none. The commits are filtered by these
	// lines once the repo that lazygit started in has loaded.
	filterLinesOnStartup *models.LineRange

	Mutexes types.Mutexes

	// when you enter into a submodule we'll append the superproject's location to
	// this array so that you can return to the superproject
	RepoPathStack *utils.Stack[types.RepoLocation]

	// this tells us whether our views have been initially set up
	ViewsSetup bool

	// the label for the key that focuses the main view, worn by whichever of the two
	// main panes that key focuses (see showFocusMainViewJumpLabelOn)
	focusMainViewJumpLabel string

	Views types.Views

	// Log of the commands/actions logged in the Command Log panel.
	GuiLog []string

	// the extras window contains things like the command log
	ShowExtrasWindow bool

	// The sizes of the side panels that the user set, for each layout (see
	// config.AppState.SidePanelSizes)
	SidePanelSizes map[config.SidePanelLayout][]config.SidePanelSize

	// The repos of multi-repo mode. It lives here and not in GuiRepoState
	// because it must survive switching between the repos it lists.
	repoList []*models.Repo

	// Numbers the loads of repoList, so that a slow load can't overwrite a
	// newer one. It lives here because the helpers that start a load are
	// rebuilt on every repo switch.
	repoListLoadSeq atomic.Int64

	// The directory that multi-repo mode lists repos from. Empty when the mode is off.
	multiRepoRoot string

	// When true, the repos list shows only the repos that are behind their
	// upstream. It lives here for the same reason as repoList.
	showOnlyReposBehind bool

	PopupHandler types.IPopupHandler

	// Bumped every time we switch to a different repository (in resetState).
	// Used to drop refresh results that were computed for a repo we've since
	// navigated away from. See RefreshHelper.onUIThreadUnlessRepoChanged.
	repoGeneration atomic.Int32

	// we use this to decide whether we'll return to the original directory that
	// lazygit was opened in, or if we'll retain the one we're currently in.
	RetainOriginalDir bool

	// stores long-running operations associated with items (e.g. when a branch
	// is being pushed). At the moment the rule is to use an item operation when
	// we need to talk to the remote.
	itemOperations      map[string]types.ItemOperation
	itemOperationsMutex deadlock.Mutex

	PrevLayout PrevLayout

	// this is the initial dir we are in upon opening lazygit. We hold onto this
	// in case we want to restore it before quitting for users who have set up
	// the feature for changing directory upon quit.
	// The reason we don't just wait until quit time to handle changing directories
	// is because some users want to keep track of the current lazygit directory in an outside
	// process
	InitialDir string

	BackgroundRoutineMgr *BackgroundRoutineMgr
	// for accessing the gui's state from outside this package
	stateAccessor *StateAccessor

	c       *helpers.HelperCommon
	helpers *helpers.Helpers

	previousLanguageConfig string

	integrationTest integrationTypes.IntegrationTest

	// The file that writeFocusStateFile writes to, or empty if there is none
	focusStateFile string

	afterLayoutFuncs chan func() error
}

type StateAccessor struct {
	gui *Gui
}

var _ types.IStateAccessor = new(StateAccessor)

func (self *StateAccessor) GetRepoPathStack() *utils.Stack[types.RepoLocation] {
	return self.gui.RepoPathStack
}

func (self *StateAccessor) GetRepoState() types.IRepoStateAccessor {
	return self.gui.State
}

func (self *StateAccessor) GetRepoGeneration() int {
	return int(self.gui.repoGeneration.Load())
}

func (self *StateAccessor) GetDiffRendererConfigManager() *config.DiffRendererConfigManager {
	return self.gui.diffRendererConfig
}

func (self *StateAccessor) GetDiffOptionsManager() *config.DiffOptionsManager {
	return self.gui.diffOptionsManager
}

func (self *StateAccessor) GetShowExtrasWindow() bool {
	return self.gui.ShowExtrasWindow
}

func (self *StateAccessor) SetShowExtrasWindow(value bool) {
	self.gui.ShowExtrasWindow = value
}

func (self *StateAccessor) GetSidePanelSizes() map[config.SidePanelLayout][]config.SidePanelSize {
	return self.gui.SidePanelSizes
}

func (self *StateAccessor) SetSidePanelSizes(value map[config.SidePanelLayout][]config.SidePanelSize) {
	self.gui.SidePanelSizes = value
}

func (self *StateAccessor) GetRepoList() []*models.Repo {
	return self.gui.repoList
}

func (self *StateAccessor) NextRepoListLoadSeq() int64 {
	return self.gui.repoListLoadSeq.Add(1)
}

func (self *StateAccessor) IsLatestRepoListLoad(seq int64) bool {
	return self.gui.repoListLoadSeq.Load() == seq
}

func (self *StateAccessor) GetMultiRepoRoot() string {
	return self.gui.multiRepoRoot
}

func (self *StateAccessor) SetRepoList(repos []*models.Repo) {
	self.gui.repoList = repos
}

func (self *StateAccessor) GetShowOnlyReposBehind() bool {
	return self.gui.showOnlyReposBehind
}

func (self *StateAccessor) SetShowOnlyReposBehind(value bool) {
	self.gui.showOnlyReposBehind = value
}

func (self *StateAccessor) GetRetainOriginalDir() bool {
	return self.gui.RetainOriginalDir
}

func (self *StateAccessor) SetRetainOriginalDir(value bool) {
	self.gui.RetainOriginalDir = value
}

func (self *StateAccessor) GetItemOperation(item types.HasUrn) types.ItemOperation {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	return self.gui.itemOperations[item.URN()]
}

func (self *StateAccessor) SetItemOperation(item types.HasUrn, operation types.ItemOperation) {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	self.gui.itemOperations[item.URN()] = operation
}

func (self *StateAccessor) ClearItemOperation(item types.HasUrn) {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	delete(self.gui.itemOperations, item.URN())
}

// we keep track of some stuff from one render to the next to see if certain
// things have changed
type PrevLayout struct {
	Information string
}

type GuiRepoState struct {
	Model *types.Model
	Modes *types.Modes

	MainPanes types.MainPanes
	// The logs that the user can cycle through, if the main view shows one of
	// them
	MainViewLogs *types.MainViewLogs

	SearchState *types.SearchState
	// Lets us not load everything at once. Written and read from refresh
	// workers (the reflog/branches load transitions it INITIAL->COMPLETE), so
	// it's atomic. Holds a types.StartupStage.
	startupStage atomic.Int32

	ContextMgr *ContextMgr
	Contexts   *context.ContextTree

	// WindowViewNameMap is a mapping of windows to the current view of that window.
	// Some views move between windows for example the commitFiles view and when cycling through
	// side windows we need to know which view to give focus to for a given window
	WindowViewNameMap *utils.ThreadSafeMap[string, string]

	// tells us whether we've set up our views for the current repo. We'll need to
	// do this whenever we switch back and forth between repos to get the views
	// back in sync with the repo state
	ViewsSetup bool

	ScreenMode types.ScreenMode

	CurrentPopupOpts *types.CreatePopupPanelOpts

	LastBackgroundFetchTime time.Time

	// Whether the rebase/merge/cherry-pick/revert that's currently in progress
	// was started from within lazygit (as opposed to being started externally,
	// e.g. in another terminal or by a coding agent). We only auto-prompt to
	// continue such an operation once its conflicts are resolved if we started
	// it ourselves; for an externally started one, popping up unbidden would be
	// confusing. Reset whenever we observe that no operation is in progress.
	//
	// Written from both the files refresh worker and the merge/rebase result
	// path (which runs on a worker for the async callers), and read from the
	// files refresh worker, so it's atomic.
	mergeOrRebaseStartedInLazygit atomic.Bool

	// Whether lazygit has offered to write a commit-graph for the repo in
	// this session. Read and written on the UI thread.
	commitGraphOffered bool
}

var _ types.IRepoStateAccessor = new(GuiRepoState)

func (self *GuiRepoState) GetViewsSetup() bool {
	return self.ViewsSetup
}

func (self *GuiRepoState) GetWindowViewNameMap() *utils.ThreadSafeMap[string, string] {
	return self.WindowViewNameMap
}

func (self *GuiRepoState) GetStartupStage() types.StartupStage {
	return types.StartupStage(self.startupStage.Load())
}

func (self *GuiRepoState) SetStartupStage(value types.StartupStage) {
	self.startupStage.Store(int32(value))
}

func (self *GuiRepoState) GetCurrentPopupOpts() *types.CreatePopupPanelOpts {
	return self.CurrentPopupOpts
}

func (self *GuiRepoState) SetCurrentPopupOpts(value *types.CreatePopupPanelOpts) {
	self.CurrentPopupOpts = value
}

func (self *GuiRepoState) GetMergeOrRebaseStartedInLazygit() bool {
	return self.mergeOrRebaseStartedInLazygit.Load()
}

func (self *GuiRepoState) SetMergeOrRebaseStartedInLazygit(value bool) {
	self.mergeOrRebaseStartedInLazygit.Store(value)
}

func (self *GuiRepoState) GetCommitGraphOffered() bool {
	return self.commitGraphOffered
}

func (self *GuiRepoState) SetCommitGraphOffered(value bool) {
	self.commitGraphOffered = value
}

func (self *GuiRepoState) GetScreenMode() types.ScreenMode {
	return self.ScreenMode
}

func (self *GuiRepoState) SetScreenMode(value types.ScreenMode) {
	self.ScreenMode = value
}

func (self *GuiRepoState) InSearchPrompt() bool {
	return self.SearchState.SearchType() != types.SearchTypeNone
}

func (self *GuiRepoState) GetSearchState() *types.SearchState {
	return self.SearchState
}

func (self *GuiRepoState) SetMainPanes(value types.MainPanes) {
	self.MainPanes = value
}

func (self *GuiRepoState) GetMainPanes() types.MainPanes {
	return self.MainPanes
}

func (self *GuiRepoState) GetMainViewLogs() *types.MainViewLogs {
	return self.MainViewLogs
}

func (gui *Gui) onSwitchToNewRepo(startArgs appTypes.StartArgs, contextKey types.ContextKey) error {
	err := gui.onNewRepo(startArgs, contextKey)
	if err == nil && gui.UserConfig().Git.AutoFetch && gui.UserConfig().Refresher.FetchInterval > 0 {
		if time.Since(gui.State.LastBackgroundFetchTime) > gui.UserConfig().Refresher.FetchIntervalDuration() {
			gui.BackgroundRoutineMgr.triggerImmediateFetch()
		}
	}
	return err
}

func (gui *Gui) onNewRepo(startArgs appTypes.StartArgs, contextKey types.ContextKey) error {
	// Don't assign to gui.git until we know we have one: this also runs when
	// switching repos, and leaving the field nil would take down the repo we
	// were in before, which is where the error puts us back.
	git, err := commands.NewGitCommand(
		gui.Common,
		gui.gitVersion,
		gui.os,
		git_config.NewStdCachedGitConfig(gui.Log),
		gui.diffRendererConfig,
		gui.diffOptionsManager,
	)
	if err != nil {
		return err
	}
	gui.git = git

	err = gui.Config.ReloadUserConfigForRepo(gui.getPerRepoConfigFiles())
	if err != nil {
		return err
	}

	err = gui.onUserConfigLoaded()
	if err != nil {
		return err
	}

	contextToPush := gui.resetState(startArgs)

	gui.resetHelpersAndControllers()
	gui.resetKeybindings()
	gui.toastIgnoredConfigFiles()

	gui.g.SetFocusHandler(func(Focused bool) error {
		gui.writeFocusStateFile(Focused)

		if Focused {
			gui.git.Config.DropConfigCache()

			// Another lazygit instance may have changed the sizes of the side panels
			gui.loadSidePanelSizes()
			gui.helpers.HandPickedRefs.Reload()

			oldConfig := gui.Config.GetUserConfig()
			reloadErr, didChange := gui.Config.ReloadChangedUserConfigFiles()
			if didChange && reloadErr == nil {
				gui.c.Log.Info("User config changed - reloading")
				reloadErr = gui.onUserConfigLoaded()
				gui.reloadSidePanels()
				gui.resetKeybindings()
				gui.toastIgnoredConfigFiles()

				if err := gui.checkForChangedConfigsThatDontAutoReload(oldConfig, gui.Config.GetUserConfig()); err != nil {
					return err
				}
			}

			gui.c.Log.Info("Receiving focus - refreshing")
			gui.helpers.Refresh.Refresh(types.RefreshOptions{DontBlockRepoSwitch: true})
			return reloadErr
		}

		gui.helpers.SidePanelResize.OnFocusLost()
		return nil
	})

	gui.g.SetOpenHyperlinkFunc(func(url string, viewname string) error {
		if strings.HasPrefix(url, "lazygit-edit:") {
			re := regexp.MustCompile(`^lazygit-edit://(.+?)(?::(\d*))?$`)
			matches := re.FindStringSubmatch(url)
			if matches == nil {
				return fmt.Errorf(gui.Tr.InvalidLazygitEditURL, url)
			}
			filepath := matches[1]
			if matches[2] != "" {
				lineNumber := utils.MustConvertToInt(matches[2])
				return gui.helpers.Diff.EditFileOfDiffAtLine(filepath, lineNumber, viewname)
			}
			return gui.helpers.Diff.EditFilesOfDiff([]string{filepath})
		}

		if url == helpers.UpdateNoteLink {
			return gui.helpers.Update.ShowUpdateMenu()
		}

		if entry, ok := strings.CutPrefix(url, helpers.DiffStatLinkScheme); ok {
			view, err := gui.g.View(viewname)
			if err != nil {
				return nil
			}
			if pane := gui.mainContextForView(view); pane != nil {
				gui.helpers.DiffLine.JumpToFileNamedInDiffStat(pane, entry)
			}
			return nil
		}

		if err := gui.os.OpenLink(url); err != nil {
			return fmt.Errorf(gui.Tr.FailedToOpenURL, url, err)
		}

		return nil
	})

	gui.g.SetUpdateQueueHighWaterMarkHandler(func(depth int) {
		gui.c.Log.Infof("User-event queue reached a new high-water mark: %d", depth)
	})

	gui.g.SetOnSelectSearchResultFunc(func(v *gocui.View, selectedLineIdx int) {
		ctx, ok := gui.helpers.View.ContextForView(v.Name())
		if ok {
			if searchableContext, ok := ctx.(types.ISearchableContext); ok {
				searchableContext.OnSearchSelect(selectedLineIdx)
			}
		}
	})

	gui.g.SetRenderSearchStatusFunc(func(v *gocui.View, index int, total int) {
		ctx, ok := gui.helpers.View.ContextForView(v.Name())
		if ok {
			if searchableContext, ok := ctx.(types.ISearchableContext); ok {
				gui.helpers.Search.RenderSearchMatchStatus(searchableContext, index, total)
			}
		}
	})

	// if a context key has been given, push that instead, and set its index to 0
	if contextKey != context.NO_CONTEXT {
		contextToPush = gui.c.ContextForKey(contextKey)
		// when we pass a list context, the expectation is that our cursor goes to the top,
		// because e.g. with worktrees, we'll show the current worktree at the top of the list.
		listContext, ok := contextToPush.(types.IListContext)
		if ok {
			listContext.GetList().SetSelection(0)
		}
	}

	gui.c.Context().Push(contextToPush, types.OnFocusOpts{})

	gui.render()

	return nil
}

func (gui *Gui) getPerRepoConfigFiles() []*config.ConfigFile {
	repoConfigFiles := []*config.ConfigFile{
		// TODO: add filepath.Join(gui.git.RepoPaths.RepoPath(), ".lazygit.yml"),
		// with trust prompt
		{
			Path:   filepath.Join(gui.git.RepoPaths.RepoGitDirPath(), "lazygit.yml"),
			Policy: config.ConfigFilePolicySkipIfMissing,
		},
	}

	prevDir := gui.c.Git().RepoPaths.RepoPath()
	dir := filepath.Dir(prevDir)
	for dir != prevDir {
		repoConfigFiles = utils.Prepend(repoConfigFiles, &config.ConfigFile{
			Path:         filepath.Join(dir, ".lazygit.yml"),
			Policy:       config.ConfigFilePolicySkipIfMissing,
			ShouldIgnore: gui.isTrackedByEnclosingRepo,
		})
		prevDir = dir
		dir = filepath.Dir(dir)
	}
	return repoConfigFiles
}

// A .lazygit.yml in a parent directory is for config that the user wants to
// apply to all repos below that directory. If git tracks the file, it comes
// from a repository's content instead; for example, the parent directories of
// a submodule include the superproject's working tree. Anybody who can commit
// to that repository could then make lazygit run commands of their choosing,
// so we don't load such a file.
func (gui *Gui) isTrackedByEnclosingRepo(path string) bool {
	isTracked, err := git_commands.IsTrackedByEnclosingRepo(gui.os.Cmd, path)
	if err != nil {
		gui.c.Log.WithError(err).Warnf("Couldn't tell whether git tracks %s, so we don't load it", path)
		return true
	}
	return isTracked
}

func (gui *Gui) toastIgnoredConfigFiles() {
	paths := gui.Config.GetIgnoredUserConfigPaths()
	if len(paths) == 0 {
		return
	}

	gui.c.ErrorToast(utils.ResolvePlaceholderString(gui.c.Tr.IgnoredTrackedConfigFiles, map[string]string{
		"paths": strings.Join(paths, ", "),
	}))
}

func (gui *Gui) onUserConfigLoaded() error {
	userConfig := gui.Config.GetUserConfig()
	if gui.multiRepoRoot != "" {
		userConfig.Gui.SidePanels = config.SidePanelsForMultiRepo(userConfig.Gui.SidePanels)
	}
	gui.Common.SetUserConfig(userConfig)
	gui.diffOptionsManager.ResetToConfig(userConfig)

	if gui.previousLanguageConfig != userConfig.Gui.Language {
		tr, err := i18n.NewTranslationSetFromConfig(gui.Log, userConfig.Gui.Language)
		if err != nil {
			return err
		}
		gui.c.Tr = tr
		gui.previousLanguageConfig = userConfig.Gui.Language
	}

	gui.applyTheme()
	gui.configureViewProperties()

	gui.g.SearchEscapeKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.Return)
	gui.g.NextSearchMatchKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.NextMatch)
	gui.g.PrevSearchMatchKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.PrevMatch)

	gui.g.SetEditKeybindings(
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.MoveWordLeft),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.MoveWordRight),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.BackspaceWord),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.ForwardDeleteWord),
	)

	gui.g.ShowListFooter = userConfig.Gui.ShowListFooter

	gui.g.Mouse = userConfig.Gui.MouseEvents

	// originally we could only hide the command log permanently via the config
	// but now we do it via state. So we need to still support the config for the
	// sake of backwards compatibility. We're making use of short circuiting here
	gui.ShowExtrasWindow = userConfig.Gui.ShowCommandLog && !gui.c.ReadAppState().HideCommandLog

	if userConfig.Gui.NerdFontsVersion != "" {
		icons.SetNerdFontsVersion(userConfig.Gui.NerdFontsVersion)
	} else if userConfig.Gui.ShowIcons {
		icons.SetNerdFontsVersion("2")
	} else {
		icons.SetNerdFontsVersion("")
	}

	return nil
}

func (gui *Gui) checkForChangedConfigsThatDontAutoReload(oldConfig *config.UserConfig, newConfig *config.UserConfig) error {
	configsThatDontAutoReload := []string{
		"Git.AutoFetch",
		"Git.AutoRefresh",
		"Git.AutoDetectExternalChanges",
		"Refresher.RefreshInterval",
		"Refresher.FetchInterval",
		"Refresher.ExternalChangeCheckInterval",
		"Update.Method",
		"Update.Days",
	}

	changedConfigs := []string{}
	for _, config := range configsThatDontAutoReload {
		old := reflect.ValueOf(oldConfig).Elem()
		new := reflect.ValueOf(newConfig).Elem()
		fieldNames := strings.Split(config, ".")
		userFacingPath := make([]string, 0, len(fieldNames))
		// navigate to the leaves in old and new config
		for _, fieldName := range fieldNames {
			f, _ := old.Type().FieldByName(fieldName)
			userFacingName := f.Tag.Get("yaml")
			if userFacingName == "" {
				userFacingName = fieldName
			}
			userFacingPath = append(userFacingPath, userFacingName)
			old = old.FieldByName(fieldName)
			new = new.FieldByName(fieldName)
		}
		// if the value has changed, ...
		if !old.Equal(new) {
			// ... append it to the list of changed configs
			changedConfigs = append(changedConfigs, strings.Join(userFacingPath, "."))
		}
	}

	if len(changedConfigs) == 0 {
		return nil
	}

	message := utils.ResolvePlaceholderString(
		gui.c.Tr.NonReloadableConfigWarning,
		map[string]string{
			"configs": strings.Join(changedConfigs, "\n"),
		},
	)
	gui.c.Confirm(types.ConfirmOpts{
		Title:  gui.c.Tr.NonReloadableConfigWarningTitle,
		Prompt: message,
	})

	return nil
}

// resetState reuses the repo state from our repo state map, if the repo was
// open before; otherwise it creates a new one.
func (gui *Gui) resetState(startArgs appTypes.StartArgs) types.Context {
	// Bump the repo generation so that any refresh still in flight for the
	// previous repo drops its model update instead of applying it here (see
	// RefreshHelper.onUIThreadUnlessRepoChanged).
	gui.repoGeneration.Add(1)

	worktreePath := gui.git.RepoPaths.WorktreePath()

	if state := gui.RepoStateMap[Repo(worktreePath)]; state != nil {
		gui.State = state
		gui.State.ViewsSetup = false

		// Another worktree of the repo may have changed them while it was shown
		gui.State.Model.HandPickedRefs = helpers.LoadHandPickedRefs(gui.c.ReadAppState(), gui.git.RepoPaths.RepoGitDirPath())

		// The repo we're switching to may have a per-repo config with a different
		// side panel layout, so re-apply it to this repo's contexts.
		gui.applySidePanelConfig()

		// setting this to nil so we don't get stuck based on a popup that was
		// previously opened
		gui.State.CurrentPopupOpts = nil

		return gui.c.Context().Current()
	}

	contextTree := gui.contextTree()

	initialScreenMode := initialScreenMode(startArgs, gui.Config)

	gui.State = &GuiRepoState{
		ViewsSetup: false,
		Model: &types.Model{
			CommitFiles:           nil,
			Files:                 make([]*models.File, 0),
			Commits:               make([]*models.Commit, 0),
			StashEntries:          make([]*models.StashEntry, 0),
			FilteredReflogCommits: make([]*models.Commit, 0),
			ReflogCommits:         make([]*models.Commit, 0),
			BisectInfo:            git_commands.NewNullBisectInfo(),
			Authors:               map[string]*models.Author{},
			MainBranches:          git_commands.NewMainBranches(gui.c.Common, gui.os.Cmd),
			HashPool:              &utils.StringPool{},
			PullRequests:          gui.loadCachedPullRequests(),
			PullRequestsMap:       make(map[string]*models.GithubPullRequest),
			HandPickedRefs:        helpers.LoadHandPickedRefs(gui.c.ReadAppState(), gui.git.RepoPaths.RepoGitDirPath()),
		},
		Modes: &types.Modes{
			Filtering:        filtering.New(startArgs.FilterPath, "", worktreePath),
			CherryPicking:    gui.cherryPicking,
			Diffing:          diffing.New(),
			MarkedBaseCommit: marked_base_commit.New(),
		},
		ScreenMode: initialScreenMode,
		// TODO: only use contexts from context manager
		ContextMgr:  NewContextMgr(gui, contextTree),
		Contexts:    contextTree,
		SearchState: types.NewSearchState(),
	}

	gui.RepoStateMap[Repo(worktreePath)] = gui.State

	gui.applySidePanelConfig()

	return initialContext(contextTree, startArgs, gui.git.Bisect.GetInfo().Started(), gui.multiRepoRoot != "")
}

func (gui *Gui) loadCachedPullRequests() []*models.GithubPullRequest {
	repoPath := gui.git.RepoPaths.RepoPath()
	cachedPRs, err := gui.Config.GetCachedGithubPullRequests(repoPath)
	if err != nil {
		gui.Log.Warnf("error loading GitHub pull request cache: %v", err)
	}

	return lo.Map(cachedPRs, func(cached config.CachedPullRequest, _ int) *models.GithubPullRequest {
		return &models.GithubPullRequest{
			HeadRefName: cached.HeadRefName,
			Number:      cached.Number,
			Title:       cached.Title,
			State:       cached.State,
			ChecksState: cached.ChecksState,
			Url:         cached.Url,
			HeadRepositoryOwner: models.GithubRepositoryOwner{
				Login: cached.HeadRepositoryOwner,
			},
		}
	})
}

func (gui *Gui) getViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager {
	manager, ok := gui.viewBufferManagerMap[view.Name()]
	if !ok {
		return nil
	}

	return manager
}

// When scrolling a lazy-loaded view, we read enough lines to fill the viewport
// plus this many extra screenfuls, so that further scrolling has some runway
// and doesn't have to block on reading (and re-rendering) more lines on every
// wheel notch.
const scrollReadAheadScreenfuls = 3

// readLinesToFillView reads enough lines into the view's buffer to cover
// everything currently scrolled into view, plus a few screenfuls of read-ahead.
// Reading is idempotent (see ViewBufferManager.ReadLines), so if the buffer
// already extends far enough this does nothing.
func (gui *Gui) readLinesToFillView(view *gocui.View) {
	if manager := gui.getViewBufferManagerForView(view); manager != nil {
		viewportBottom := view.OriginY() + view.InnerHeight()
		manager.ReadLines(viewportBottom + scrollReadAheadScreenfuls*view.InnerHeight())
	}
}

func (gui *Gui) initialWindowViewNameMap(contextTree *context.ContextTree) *utils.ThreadSafeMap[string, string] {
	result := utils.NewThreadSafeMap[string, string]()

	for _, context := range contextTree.Flatten() {
		result.Set(context.GetWindowName(), context.GetViewName())
	}

	// A side panel's window shows its first configured tab by default, which is
	// not necessarily the context that won the loop above.
	for _, panel := range gui.c.UserConfig().Gui.SidePanels {
		result.Set(panel[0], sidePanelViewNames[panel[0]])
	}

	return result
}

func initialScreenMode(startArgs appTypes.StartArgs, config config.AppConfigurer) types.ScreenMode {
	if startArgs.ScreenMode != "" {
		return types.ParseScreenMode(startArgs.ScreenMode)
	} else if startArgs.FilterPath != "" || startArgs.GitArg != appTypes.GitArgNone {
		return types.SCREEN_HALF
	}

	return types.ParseScreenMode(config.GetUserConfig().Gui.ScreenMode)
}

func initialContext(contextTree *context.ContextTree, startArgs appTypes.StartArgs, bisectStarted bool, multiRepo bool) types.IListContext {
	var initialContext types.IListContext = contextTree.Files
	if multiRepo {
		initialContext = contextTree.Repos
	}

	if startArgs.BlamePath != "" || startArgs.FilterPath != "" {
		initialContext = contextTree.LocalCommits
	} else if startArgs.GitArg != appTypes.GitArgNone {
		switch startArgs.GitArg {
		case appTypes.GitArgStatus:
			initialContext = contextTree.Files
		case appTypes.GitArgBranch:
			initialContext = contextTree.Branches
		case appTypes.GitArgLog:
			initialContext = contextTree.LocalCommits
		case appTypes.GitArgStash:
			initialContext = contextTree.Stash
		default:
			panic("unhandled git arg")
		}
	} else if bisectStarted {
		// The commits panel shows how far the bisect has got, and the user
		// marks the commits to test there
		initialContext = contextTree.LocalCommits
	}

	return initialContext
}

func (gui *Gui) Contexts() *context.ContextTree {
	return gui.State.Contexts
}

// for now the split view will always be on
// NewGui builds a new gui handler
func NewGui(
	cmn *common.Common,
	configurer config.AppConfigurer,
	gitVersion *git_commands.GitVersion,
	updater *updates.Updater,
	showRecentRepos bool,
	initialDir string,
	multiRepoRoot string,
	test integrationTypes.IntegrationTest,
) (*Gui, error) {
	gui := &Gui{
		Common:                cmn,
		gitVersion:            gitVersion,
		Config:                configurer,
		Updater:               updater,
		statusManager:         status.NewStatusManager(),
		viewBufferManagerMap:  map[string]*tasks.ViewBufferManager{},
		diffStatLinkWriterMap: map[string]*helpers.DiffStatLinkWriter{},
		widthsAtRender:        map[string]int{},
		showRecentRepos:       showRecentRepos,
		RepoPathStack:         &utils.Stack[types.RepoLocation]{},
		RepoStateMap:          map[Repo]*GuiRepoState{},
		cherryPicking:         cherrypicking.New(),
		requestGate:           newRequestGate(),
		GuiLog:                []string{},

		// initializing this to true for the time being; it will be reset to the
		// real value after loading the user config:
		ShowExtrasWindow: true,

		InitialDir:       initialDir,
		multiRepoRoot:    multiRepoRoot,
		afterLayoutFuncs: make(chan func() error, 1000),

		itemOperations: make(map[string]types.ItemOperation),
	}

	gui.mainViewWidthWatcher = newMainViewWidthWatcher(time.Now, gui.startWidthSettleTimer)

	gui.PopupHandler = popup.NewPopupHandler(
		cmn,
		// Raising a popup or menu pushes a context and mutates the popup views,
		// and it can be triggered from a worker goroutine (e.g. a
		// WithWaitingStatus handler that hits a merge conflict and asks the user
		// how to proceed). Bounce the creation onto the UI thread so it can't
		// race the layout/draw code. Doing it here, at the one point where these
		// producers are injected, keeps every caller oblivious to the threading.
		func(ctx goContext.Context, opts types.CreatePopupPanelOpts) {
			gui.onUIThread(func() error {
				gui.helpers.Confirmation.CreatePopupPanel(ctx, opts)
				return nil
			})
		},
		func() error { gui.c.Refresh(types.RefreshOptions{}); return nil },
		func() { gui.State.ContextMgr.Pop() },
		func() types.Context { return gui.State.ContextMgr.Current() },
		func(opts types.CreateMenuOptions) error {
			gui.onUIThread(func() error { return gui.createMenu(opts) })
			return nil
		},
		func(message string, kind types.ToastKind) { gui.helpers.AppStatus.Toast(message, kind) },
		func() string { return gui.Views.Prompt.TextArea.GetContent() },
		func() bool { return gui.c.InDemo() },
	)

	guiCommon := &guiCommon{gui: gui, IPopupHandler: gui.PopupHandler}
	helperCommon := &helpers.HelperCommon{IGuiCommon: guiCommon, Common: cmn, IGetContexts: gui}

	credentialsHelper := helpers.NewCredentialsHelper(helperCommon)

	guiIO := oscommands.NewGuiIO(
		cmn.Log,
		gui.LogCommand,
		gui.getCmdWriter,
		credentialsHelper.PromptUserForCredential,
	)

	osCommand := oscommands.NewOSCommand(cmn, configurer, oscommands.GetPlatform(), guiIO)

	gui.os = osCommand

	// storing this stuff on the gui for now to ease refactoring
	// TODO: reset these controllers upon changing repos due to state changing
	gui.c = helperCommon

	gui.BackgroundRoutineMgr = &BackgroundRoutineMgr{gui: gui}
	gui.stateAccessor = &StateAccessor{gui: gui}

	gui.loadSidePanelSizes()

	gui.diffRendererConfig = config.NewDiffRendererConfigManager(func() *config.UserConfig { return gui.UserConfig() })
	gui.diffOptionsManager = config.NewDiffOptionsManager(gui.UserConfig())

	return gui, nil
}

func (gui *Gui) loadSidePanelSizes() {
	gui.SidePanelSizes = helpers.ValidSidePanelSizes(gui.c.ReadAppState().SidePanelSizes)
}

var RuneReplacements = map[rune]string{
	// for the commit graph
	graph.MergeSymbol:  "M",
	graph.CommitSymbol: "o",
}

func (gui *Gui) initGocui(headless bool, test integrationTypes.IntegrationTest) (*gocui.Gui, error) {
	runInSandbox := os.Getenv(components.SANDBOX_ENV_VAR) == "true"
	playRecording := test != nil && !runInSandbox

	width, height := 0, 0
	if test != nil {
		if test.RequiresHeadless() {
			if runInSandbox {
				panic("Test requires headless, can't run in sandbox")
			}
			headless = true
		}
		width, height = test.HeadlessDimensions()
	}

	g, err := gocui.NewGui(gocui.NewGuiOpts{
		OutputMode:       gocui.OutputTrue,
		SupportOverlaps:  OverlappingEdges,
		PlayRecording:    playRecording,
		Headless:         headless,
		RuneReplacements: RuneReplacements,
		Width:            width,
		Height:           height,
	})
	if err != nil {
		return nil, err
	}

	return g, nil
}

func (gui *Gui) viewTabMap() map[string][]context.TabView {
	titles := gui.sidePanelTabTitles()
	result := map[string][]context.TabView{}
	for _, panel := range gui.c.UserConfig().Gui.SidePanels {
		if len(panel) < 2 {
			// A single-tab panel shows its view's own title, not a tab strip.
			continue
		}
		result[panel[0]] = lo.Map(panel, func(name string, _ int) context.TabView {
			return context.TabView{
				Tab:      titles[name],
				ViewName: sidePanelViewNames[name],
			}
		})
	}

	return result
}

// The views that each popup panel is made up of. A panel's views share the
// keyboard focus, so clicking from one of them to another stays within the
// panel.
var popupPanelViewGroups = [][]string{
	{"commitMessage", "commitDescription"},
	{"prompt", "suggestions"},
	{"menu", "menuFilterFrame", "menuFilter"},
}

func viewsBelongToSamePopupPanel(viewName string, otherViewName string) bool {
	return lo.SomeBy(popupPanelViewGroups, func(group []string) bool {
		return lo.Contains(group, viewName) && lo.Contains(group, otherViewName)
	})
}

// Run: setup the gui with keybindings and start the mainloop
func (gui *Gui) Run(startArgs appTypes.StartArgs) error {
	// Before the UI takes over the terminal, so that the user can read the
	// error
	var requestListener net.Listener
	if startArgs.ListenPath != "" {
		var err error
		requestListener, err = ipc.Listen(startArgs.ListenPath)
		if err != nil {
			return &types.ErrQuitWithMessage{Message: utils.ResolvePlaceholderString(gui.c.Tr.CantListenForRequests,
				map[string]string{"path": startArgs.ListenPath, "error": err.Error()})}
		}
		defer requestListener.Close()
		cleanup.OnTermination(func() { requestListener.Close() })
	}

	g, err := gui.initGocui(Headless(), startArgs.IntegrationTest)
	if err != nil {
		return err
	}
	cleanup.StopHandlingInterrupts()

	gui.g = g
	defer gui.g.Close()

	g.ErrorHandler = gui.PopupHandler.ErrorHandler

	gui.focusStateFile = startArgs.FocusStateFile
	gui.writeFocusStateFile(g.IsFocused())

	terminalName, terminalVersion := g.Terminal()
	gui.c.Log.Infof("Terminal: %s %s", terminalName, terminalVersion)
	gui.c.Log.Infof("Terminal color scheme: %s", g.DetectedColorScheme())
	g.SetColorSchemeChangeHandler(func(colorScheme gocui.DetectedColorScheme) error {
		gui.c.Log.Infof("Terminal color scheme changed: %s", colorScheme)
		gui.applyTheme()
		gui.configureViewProperties()
		for _, context := range gui.c.Context().AllList() {
			context.HandleRender()
		}
		gui.helpers.Refresh.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.STATUS}})
		gui.helpers.Diff.RenderToMainAgain()
		return nil
	})

	gui.g.OnMouseMove = func(x, y int) {
		gui.helpers.SidePanelResize.OnMouseMove(x, y)
		gui.helpers.CommitMessageOverlay.OnMouseMove(x, y)
	}
	gui.g.InterceptMouse = func(ev gocui.MouseEvent) bool {
		return gui.helpers.SidePanelResize.InterceptMouse(ev)
	}

	gui.g.ShouldHandleMouseEvent = func(view *gocui.View, key gocui.KeyName) bool {
		if gui.helpers.Confirmation.IsPopupPanelFocused() && gui.currentViewName() != view.Name() &&
			!gocui.IsMouseScrollKey(key) {
			// we ignore click events on views that aren't popup panels, when a popup
			// panel is focused. Unless the clicked-on view is part of the same popup
			// panel as the current one, because we want to allow switching between the
			// views of a panel by clicking.
			if !viewsBelongToSamePopupPanel(gui.currentViewName(), view.Name()) {
				return false
			}
		}

		return true
	}

	// if the deadlock package wants to report a deadlock, we first need to
	// close the gui so that we can actually read what it prints.
	deadlock.Opts.LogBuf = utils.NewOnceWriter(os.Stderr, func() {
		gui.g.Close()
	})

	gui.g.OnSearchEscape = func() error { gui.helpers.Search.Cancel(); return nil }

	gui.g.SetManager(gocui.ManagerFunc(gui.layout))

	if err := gui.createAllViews(); err != nil {
		return err
	}

	gui.blameOnStartup.path, gui.blameOnStartup.line = startArgs.BlamePath, startArgs.BlameLine
	gui.filterLinesOnStartup = startArgs.FilterLines

	// onNewRepo must be called after g.SetManager because SetManager deletes keybindings
	if err := gui.onNewRepo(startArgs, context.NO_CONTEXT); err != nil {
		return err
	}

	gui.waitForIntro.Add(1)

	// With --blame, lazygit is started to show where a line came from, and a
	// fetch doesn't help with that. The fetches at the fetch interval still
	// happen, since the user may go on to use lazygit for other things.
	gui.BackgroundRoutineMgr.startBackgroundRoutines(startArgs.BlamePath == "")

	gui.Helpers().SuspendResume.InstallResumeSignalHandler()

	if requestListener != nil {
		go utils.Safe(func() { ipc.Serve(requestListener, gui.handleRequest) })
	}

	gui.c.Log.Info("starting main loop")

	// setting here so we can use it in layout.go
	gui.integrationTest = startArgs.IntegrationTest

	err = gui.g.MainLoop()
	if errors.Is(err, gocui.ErrQuit) {
		// Give the focused context a chance to clean up before we tear down the app.
		gui.c.Context().Current().HandleQuit()
	}
	return err
}

func (gui *Gui) RunAndHandleError(startArgs appTypes.StartArgs) error {
	gui.stopChan = make(chan struct{})
	return utils.SafeWithError(func() error {
		if err := gui.Run(startArgs); err != nil {
			for _, manager := range gui.viewBufferManagerMap {
				manager.Close()
			}

			// The pty teardowns spawned by the manager closes above run on
			// background goroutines that won't get to finish before the
			// process exits; reap their process trees synchronously instead
			// so that they don't outlive lazygit.
			oscommands.TerminateLivePtys()

			// Don't exit in the middle of replacing the executable with an
			// update, or the user might be left without a lazygit binary
			gui.Updater.WaitForInstallToFinish()

			close(gui.stopChan)

			if errors.Is(err, gocui.ErrQuit) && !errors.As(err, new(*types.ErrQuitWithMessage)) {
				if gui.c.State().GetRetainOriginalDir() {
					if err := gui.helpers.RecordDirectory.RecordDirectory(gui.InitialDir); err != nil {
						return err
					}
				} else {
					if err := gui.helpers.RecordDirectory.RecordCurrentDirectory(); err != nil {
						return err
					}
				}

				return nil
			}

			return err
		}

		return nil
	})
}

// returns whether command exited without error or not
func (gui *Gui) runSubprocessWithSuspenseAndRefresh(subprocess *oscommands.CmdObj) error {
	_, err := gui.runSubprocessWithSuspense(subprocess)
	if err != nil {
		return err
	}

	gui.c.Refresh(types.RefreshOptions{DontBlockRepoSwitch: true})

	return nil
}

func (gui *Gui) suspend() error {
	if err := gui.g.Suspend(); err != nil {
		return err
	}

	gui.BackgroundRoutineMgr.PauseBackgroundRefreshes(true)
	return nil
}

func (gui *Gui) resume() error {
	if err := gui.g.Resume(); err != nil {
		return err
	}

	gui.BackgroundRoutineMgr.PauseBackgroundRefreshes(false)
	return nil
}

// returns whether command exited without error or not
func (gui *Gui) runSubprocessWithSuspense(subprocess *oscommands.CmdObj) (bool, error) {
	gui.Mutexes.SubprocessMutex.Lock()
	defer gui.Mutexes.SubprocessMutex.Unlock()

	gui.requestGate.block(errors.New(gui.c.Tr.CantHandleRequestWhileSubprocessRuns))
	defer gui.requestGate.unblock()

	if err := gui.suspend(); err != nil {
		return false, err
	}

	cmdErr := gui.runSubprocess(subprocess)

	if err := gui.resume(); err != nil {
		return false, err
	}

	if cmdErr != nil {
		return false, cmdErr
	}

	return true, nil
}

func (gui *Gui) runSubprocess(cmdObj *oscommands.CmdObj) error {
	gui.LogCommand(cmdObj.ToString(), true)

	subprocess := cmdObj.GetCmd()
	subprocess.Stdout = os.Stdout
	subprocess.Stderr = os.Stderr
	subprocess.Stdin = os.Stdin

	fmt.Fprintf(os.Stdout, "\n%s\n\n", style.FgBlue.Sprint("+ "+strings.Join(subprocess.Args, " ")))

	err := subprocess.Run()

	subprocess.Stdout = io.Discard
	subprocess.Stderr = io.Discard
	subprocess.Stdin = nil

	if gui.integrationTest == nil && (gui.Config.GetUserConfig().PromptToReturnFromSubprocess || err != nil) {
		fmt.Fprintf(os.Stdout, "\n%s", style.FgGreen.Sprint(gui.Tr.PressEnterToReturn))

		// scan to buffer to prevent run unintentional operations when TUI resumes.
		var buffer string
		_, _ = fmt.Scanln(&buffer) // wait for enter press
	}

	return err
}

var isFirstRefreshAfterStartup = true

func (gui *Gui) loadNewRepo() error {
	if err := gui.updateRecentRepoList(); err != nil {
		return err
	}

	// Before the refresh, so that it loads the commits that change the lines
	if lines := gui.filterLinesOnStartup; lines != nil {
		gui.filterLinesOnStartup = nil
		filtering := &gui.c.Modes().Filtering
		filtering.SetLines(gui.helpers.Mode.LinesInHead(filtering.GetPath(), *lines))
	}

	// On startup we don't want to block input during the initial refresh (it
	// should be possible to press, say, `4` to jump to the commits panel right
	// after startup without a delay), and we also want panels to show their
	// contents as soon as possible; it doesn't matter so much that it's not in
	// sync, we go from empty to populated here. However, when switching repos
	// it can be confusing that some panels that are slow to update still show
	// the old repo's data while others already show the new one's data, so
	// update the UI only when everything is ready, and also block input to
	// prevent accidentally trying to act on the old, stale data.
	options := types.RefreshOptions{Scope: helpers.DefaultScopesWithRepos(), DontBlockRepoSwitch: true}
	refresh := gui.c.Refresh
	if isFirstRefreshAfterStartup {
		isFirstRefreshAfterStartup = false
	} else {
		options.BatchUIUpdates = true
		refresh = gui.c.RefreshBlockingInput
	}
	refresh(options)

	// The blame doesn't need the commits yet; the jump waits for them
	if blame := gui.blameOnStartup; blame.path != "" {
		gui.blameOnStartup.path = ""
		if err := gui.helpers.LineOrigin.ShowOriginOfFileLine(blame.path, blame.line); err != nil {
			return err
		}
	}

	if err := gui.os.UpdateWindowTitle(); err != nil {
		return err
	}

	return nil
}

func (gui *Gui) showIntroPopupMessage() {
	gui.waitForIntro.Add(1)

	gui.c.OnUIThread(func() error {
		onConfirm := func() error {
			gui.c.UpdateAppState(func(state *config.AppState) {
				state.StartupPopupVersion = StartupPopupVersion
			})
			gui.waitForIntro.Done()
			return nil
		}

		introMessage := utils.ResolvePlaceholderString(
			gui.c.Tr.IntroPopupMessage,
			map[string]string{
				"confirmationKey": gui.c.UserConfig().Keybinding.Universal.Confirm.String(),
			},
		)

		gui.c.Confirm(types.ConfirmOpts{
			Title:         "",
			Prompt:        introMessage,
			HandleConfirm: onConfirm,
			HandleClose:   onConfirm,
		})

		return nil
	})
}

func (gui *Gui) showBreakingChangesMessage() {
	_, err := types.ParseVersionNumber(gui.Config.GetVersion())
	if err != nil {
		// We don't have a parseable version, so we'll assume it's a developer
		// build, or a build from HEAD with a version such as 0.40.0-g1234567;
		// in these cases we don't show release notes.
		return
	}

	last := &types.VersionNumber{}
	lastVersionStr := gui.c.ReadAppState().LastVersion
	// If there's no saved last version, we show all release notes. This is for
	// people upgrading from a version before we started to save lastVersion.
	// First time new users won't see the release notes because we show them the
	// intro popup instead.
	if lastVersionStr != "" {
		last, err = types.ParseVersionNumber(lastVersionStr)
		if err != nil {
			// The last version was a developer build, so don't show release
			// notes in this case either.
			return
		}
	}

	// Now collect all release notes texts for versions newer than lastVersion.
	// We don't need to bother checking the current version here, because we
	// can't possibly have texts for versions newer than current.
	type versionAndText struct {
		version *types.VersionNumber
		text    string
	}
	texts := []versionAndText{}
	for versionStr, text := range gui.Tr.BreakingChangesByVersion {
		v, err := types.ParseVersionNumber(versionStr)
		if err != nil {
			// Ignore bogus entries in the BreakingChanges map
			continue
		}
		if last.IsOlderThan(v) {
			texts = append(texts, versionAndText{version: v, text: text})
		}
	}

	if len(texts) > 0 {
		sort.Slice(texts, func(i, j int) bool {
			return texts[i].version.IsOlderThan(texts[j].version)
		})
		message := strings.Join(lo.Map(texts, func(t versionAndText, _ int) string { return t.text }), "\n")

		gui.waitForIntro.Add(1)
		gui.c.OnUIThread(func() error {
			onConfirm := func() error {
				gui.waitForIntro.Done()
				return nil
			}

			gui.c.Confirm(types.ConfirmOpts{
				Title:         gui.Tr.BreakingChangesTitle,
				Prompt:        gui.Tr.BreakingChangesMessage + "\n\n" + message,
				HandleConfirm: onConfirm,
				HandleClose:   onConfirm,
			})
			return nil
		})
	}
}

// applyTheme sets the colors of the app from the theme in the user config,
// with the overrides for the terminal's background applied
func (gui *Gui) applyTheme() {
	themeConfig := gui.themeConfig()
	theme.UpdateTheme(themeConfig)
	authors.SetCustomAuthors(themeConfig.AuthorColors)
	presentation.SetCustomBranches(themeConfig.BranchColorPatterns)

	gui.g.FgColor = theme.InactiveBorderColor
	gui.g.SelFgColor = theme.ActiveBorderColor
	gui.g.FrameColor = theme.InactiveBorderColor
	gui.g.SelFrameColor = theme.ActiveBorderColor

	gui.applyTerminalBackground()
}

// themeConfig returns the theme from the user config, with the overrides for the
// terminal's background applied
func (gui *Gui) themeConfig() config.ThemeConfig {
	return gui.UserConfig().Gui.ThemeForBackground(gui.terminalHasLightBackground(), gui.terminalBackgroundColor())
}

// applyTerminalBackground tells the colors that depend on the terminal's
// background whether it is light.
func (gui *Gui) applyTerminalBackground() {
	authors.SetLightBackground(gui.terminalHasLightBackground())
}

// terminalHasLightBackground goes by gui.colorScheme, or by what the terminal
// tells us if that is 'auto'.
func (gui *Gui) terminalHasLightBackground() bool {
	switch gui.UserConfig().Gui.ColorScheme {
	case "dark":
		return false
	case "light":
		return true
	default:
		return gui.g.DetectedColorScheme().ColorScheme == gocui.ColorSchemeLight
	}
}

// terminalBackgroundColor returns the background color that the terminal told
// us, as #rrggbb. It returns "" if the terminal didn't tell us, or if
// gui.colorScheme disagrees with it about whether the background is light.
func (gui *Gui) terminalBackgroundColor() string {
	detected := gui.g.DetectedColorScheme()
	if (detected.ColorScheme == gocui.ColorSchemeLight) != gui.terminalHasLightBackground() {
		return ""
	}
	return detected.Background
}

func (gui *Gui) onUIThread(f func() error) {
	gui.g.Update(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadBackground(f func() error) {
	gui.g.UpdateBackground(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadContentOnly(f func() error) {
	gui.g.UpdateContentOnly(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadContentOnlyBackground(f func() error) {
	gui.g.UpdateContentOnlyBackground(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onWorker(f func(gocui.Task) error) {
	gui.g.OnWorker(f)
}

func (gui *Gui) onWorkerBackground(f func(gocui.Task) error) {
	gui.g.OnWorkerBackground(f)
}

func (gui *Gui) getWindowDimensions(informationStr string, appStatus string) map[string]boxlayout.Dimensions {
	return gui.helpers.WindowArrangement.GetWindowDimensions(informationStr, appStatus)
}

func (gui *Gui) afterLayout(f func() error) {
	select {
	case gui.afterLayoutFuncs <- f:
	default:
		// hopefully this never happens
		gui.c.Log.Error("afterLayoutFuncs channel is full, skipping function")
	}
}
