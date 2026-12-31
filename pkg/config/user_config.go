package config

import (
	"time"

	"github.com/karimkhaleel/jsonschema"
)

type UserConfig struct {
	// Config relating to the Lazygit UI
	Gui GuiConfig `yaml:"gui"`
	// Config relating to git
	Git GitConfig `yaml:"git"`
	// Config relating to git worktrees
	Worktree WorktreeConfig `yaml:"worktree"`
	// Config relating to multi-repo mode, which lazygit uses when you start it in a directory that is not a git repo but contains git repos
	MultiRepo MultiRepoConfig `yaml:"multiRepo"`
	// Periodic update checks
	Update UpdateConfig `yaml:"update"`
	// Background refreshes
	Refresher RefresherConfig `yaml:"refresher"`
	// If true, show a confirmation popup before quitting Lazygit
	ConfirmOnQuit bool `yaml:"confirmOnQuit"`
	// If true, exit Lazygit when the user presses escape in a context where there is nothing to cancel/close
	QuitOnTopLevelReturn bool `yaml:"quitOnTopLevelReturn"`
	// Config relating to things outside of Lazygit like how files are opened, copying to clipboard, etc
	OS OSConfig `yaml:"os,omitempty"`
	// If true, don't display introductory popups upon opening Lazygit.
	DisableStartupPopups bool `yaml:"disableStartupPopups"`
	// User-configured commands that can be invoked from within Lazygit
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Custom_Command_Keybindings.md
	CustomCommands []CustomCommand `yaml:"customCommands" jsonschema:"uniqueItems=true"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-pull-request-urls
	Services map[string]string `yaml:"services"`
	// What to do when opening Lazygit outside of a git repo.
	// - 'prompt': (default) ask whether to initialize a new repo or open in the most recent repo
	// - 'create': initialize a new repo
	// - 'skip': open most recent repo
	// - 'quit': exit Lazygit
	NotARepository string `yaml:"notARepository" jsonschema:"enum=prompt,enum=create,enum=skip,enum=quit"`
	// If true, display a confirmation when subprocess terminates. This allows you to view the output of the subprocess before returning to Lazygit.
	PromptToReturnFromSubprocess bool `yaml:"promptToReturnFromSubprocess"`
	// Keybindings.
	// Each binding can be a single key or a list of keys; see https://github.com/jesseduffield/lazygit/blob/master/docs/keybindings/Custom_Keybindings.md for the syntax.
	Keybinding KeybindingConfig `yaml:"keybinding"`
}

type RefresherConfig struct {
	// File/submodule refresh interval in seconds.
	// Auto-refresh can be disabled via option 'git.autoRefresh'.
	RefreshInterval int `yaml:"refreshInterval" jsonschema:"exclusiveMinimum=0"`
	// Re-fetch interval in seconds.
	// Auto-fetch can be disabled via option 'git.autoFetch'.
	FetchInterval int `yaml:"fetchInterval" jsonschema:"exclusiveMinimum=0"`
	// Interval in seconds at which lazygit polls for external ref changes (commits, branch updates, checkouts made outside lazygit).
	// Detection can be disabled via option 'git.autoDetectExternalChanges'.
	ExternalChangeCheckInterval int `yaml:"externalChangeCheckInterval" jsonschema:"exclusiveMinimum=0"`
}

func (c *RefresherConfig) RefreshIntervalDuration() time.Duration {
	return time.Second * time.Duration(c.RefreshInterval)
}

func (c *RefresherConfig) FetchIntervalDuration() time.Duration {
	return time.Second * time.Duration(c.FetchInterval)
}

func (c *RefresherConfig) ExternalChangeCheckIntervalDuration() time.Duration {
	return time.Second * time.Duration(c.ExternalChangeCheckInterval)
}

type GuiConfig struct {
	// Custom icons for filenames and file extensions
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-files-icon--color
	CustomIcons CustomIconsConfig `yaml:"customIcons"`
	// The number of lines you scroll by when scrolling the main window
	ScrollHeight int `yaml:"scrollHeight" jsonschema:"minimum=1"`
	// If true, allow scrolling past the bottom of the content in the main window
	ScrollPastBottom bool `yaml:"scrollPastBottom"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#scroll-off-margin
	ScrollOffMargin int `yaml:"scrollOffMargin"`
	// One of: 'margin' (default) | 'jump'
	ScrollOffBehavior string `yaml:"scrollOffBehavior"`
	// The number of spaces per tab; used for everything that's shown in the main view, but probably mostly relevant for diffs.
	// Note that when using a diff renderer, the renderer has its own tab width setting, so you need to pass it separately in the renderer command.
	TabWidth int `yaml:"tabWidth" jsonschema:"minimum=1"`
	// If true, capture mouse events.
	// When mouse events are captured, it's a little harder to select text: e.g. requiring you to hold the option key when on macOS.
	MouseEvents bool `yaml:"mouseEvents"`
	// If true, do not show a warning when amending a commit.
	SkipAmendWarning bool `yaml:"skipAmendWarning"`
	// If true, do not show a warning when discarding changes from a focused diff.
	SkipDiscardChangeWarning bool `yaml:"skipDiscardChangeWarning"`
	// If true, do not show warning when applying/popping the stash
	SkipStashWarning bool `yaml:"skipStashWarning"`
	// If true, do not show a warning when attempting to commit without any staged files; instead stage all unstaged files.
	SkipNoStagedFilesWarning bool `yaml:"skipNoStagedFilesWarning"`
	// If true, do not show a warning when rewording a commit via an external editor
	SkipRewordInEditorWarning bool `yaml:"skipRewordInEditorWarning"`
	// If true, switch to a different worktree without confirmation when checking out a branch that is checked out in that worktree
	SkipSwitchWorktreeOnCheckoutWarning bool `yaml:"skipSwitchWorktreeOnCheckoutWarning"`
	// Deprecated: drag the boundary between the side panels and the main view with the mouse instead.
	// Until you do that, this is the fraction of the screen width (or of its height in portrait mode) that the side panels take up.
	SidePanelWidth float64 `yaml:"sidePanelWidth" jsonschema:"deprecated,maximum=1,minimum=0"`
	// If true, increase the height of the focused side window; creating an accordion effect.
	ExpandFocusedSidePanel bool `yaml:"expandFocusedSidePanel"`
	// The weight of the expanded side panel, relative to the other panels. 2 means twice as tall as the other panels. Only relevant if `expandFocusedSidePanel` is true.
	ExpandedSidePanelWeight int `yaml:"expandedSidePanelWeight"`
	// If true, don't give a side panel more height than it needs to show its content; when all panels fit, the leftover height is shared among them so that they still fill the screen.
	ShrinkSidePanelsToContent bool `yaml:"shrinkSidePanelsToContent"`
	// The side panels, in the order they appear from top to bottom.
	// Each entry is a list of one or more names that share a single panel as tabs (cycle through them with the next-tab/previous-tab keys).
	// Omit a name to hide it; give a name its own one-element list to promote a tab to a top-level panel.
	// Valid names are: 'status', 'files', 'worktrees', 'submodules', 'branches', 'remotes', 'tags', 'commits', 'reflog', 'stash'. 'files', 'branches', and 'commits' must always be included; they can't be hidden.
	SidePanels []SidePanel `yaml:"sidePanels"`
	// Sometimes the main window is split in two (e.g. when the selected file has both staged and unstaged changes). This setting controls how the two sections are split.
	// Options are:
	// - 'horizontal': split the window horizontally
	// - 'vertical': split the window vertically
	// - 'flexible': (default) split the window horizontally if the window is wide enough, otherwise split vertically
	MainPanelSplitMode string `yaml:"mainPanelSplitMode" jsonschema:"enum=horizontal,enum=flexible,enum=vertical"`
	// How the window is split when in half screen mode (i.e. after hitting '+' once).
	// Possible values:
	// - 'left': split the window horizontally (side panel on the left, main view on the right)
	// - 'top': split the window vertically (side panel on top, main view below)
	EnlargedSideViewLocation string `yaml:"enlargedSideViewLocation"`
	// If true, wrap lines in focused diffs to the width of the view. This makes it much easier to work with diffs that have long lines, e.g. paragraphs of markdown text.
	// If false, scroll a focused diff sideways with the scrollLeft and scrollRight keys (H and L by default).
	WrapLinesInDiffView bool `yaml:"wrapLinesInDiffView"`
	// If true, hunk selection mode will be enabled by default when focusing a diff.
	UseHunkModeInDiffView bool `yaml:"useHunkModeInDiffView"`
	// One of 'auto' (default) | 'en' | 'zh-CN' | 'zh-TW' | 'pl' | 'nl' | 'ja' | 'ko' | 'ru' | 'pt' | 'es'
	Language string `yaml:"language" jsonschema:"enum=auto,enum=en,enum=zh-TW,enum=zh-CN,enum=pl,enum=nl,enum=ja,enum=ko,enum=ru,enum=pt,enum=es"`
	// Format used when displaying time e.g. commit time.
	// Uses Go's time format syntax: https://pkg.go.dev/time#Time.Format
	TimeFormat string `yaml:"timeFormat"`
	// Format used when displaying time if the time is less than 24 hours ago.
	// Uses Go's time format syntax: https://pkg.go.dev/time#Time.Format
	ShortTimeFormat string `yaml:"shortTimeFormat"`
	// Whether the terminal has a dark or a light background. This decides whether 'darkTheme' or 'lightTheme' applies, and the colors of authors are picked to stand out against it.
	// One of: 'auto' (default) | 'dark' | 'light'
	// With 'auto', lazygit asks the terminal, and assumes a dark background if the terminal doesn't tell.
	ColorScheme string `yaml:"colorScheme" jsonschema:"enum=auto,enum=dark,enum=light"`
	// Config relating to colors and styles.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#color-attributes
	Theme ThemeConfig `yaml:"theme"`
	// Colors and styles that override those in 'theme' when the terminal has a dark background. It has the same fields as 'theme'.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#themes-for-dark-and-light-backgrounds
	DarkTheme ThemeConfig `yaml:"darkTheme"`
	// Colors and styles that override those in 'theme' when the terminal has a light background. It has the same fields as 'theme'.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#themes-for-dark-and-light-backgrounds
	LightTheme ThemeConfig `yaml:"lightTheme"`
	// Config relating to the commit length indicator
	CommitLength CommitLengthConfig `yaml:"commitLength"`
	// If true, show the '5 of 20' footer at the bottom of list views
	ShowListFooter bool `yaml:"showListFooter"`
	// If true, display the files in the file views as a tree. If false, display the files as a flat list.
	// This can be toggled from within Lazygit with the '`' key, but that will not change the default.
	ShowFileTree bool `yaml:"showFileTree"`
	// If true, add a "/" root item in the file tree representing the root of the repository. It is only added when necessary, i.e. when there is more than one item at top level.
	ShowRootItemInFileTree bool `yaml:"showRootItemInFileTree"`
	// How to sort files and directories in the file tree.
	// One of: 'mixed' (default) | 'filesFirst' | 'foldersFirst'
	FileTreeSortOrder string `yaml:"fileTreeSortOrder" jsonschema:"enum=mixed,enum=filesFirst,enum=foldersFirst"`
	// If true (default), sort the file tree case-sensitively.
	FileTreeSortCaseSensitive bool `yaml:"fileTreeSortCaseSensitive"`
	// If true, show the number of lines changed per file in the Files view
	ShowNumstatInFilesView bool `yaml:"showNumstatInFilesView"`
	// If true, the Files view shows the files with unstaged changes and the files with staged changes in two separate sections. A file that has both appears in both sections.
	// The main view then shows only the changes of the selected row's section, so 'splitDiff' doesn't apply to the Files view.
	SeparateStagedAndUnstagedFiles bool `yaml:"separateStagedAndUnstagedFiles"`
	// If true, show a random tip in the command log when Lazygit starts
	ShowRandomTip bool `yaml:"showRandomTip"`
	// If true, show the command log
	ShowCommandLog bool `yaml:"showCommandLog"`
	// If true, show the bottom line that contains keybinding info and useful buttons. If false, this line will be hidden except to display a loader for an in-progress action.
	ShowBottomLine bool `yaml:"showBottomLine"`
	// If true, show jump-to-window keybindings in window titles.
	ShowPanelJumps bool `yaml:"showPanelJumps"`
	// Deprecated: use nerdFontsVersion instead
	ShowIcons bool `yaml:"showIcons" jsonschema:"deprecated"`
	// Nerd fonts version to use.
	// One of: '2' | '3' | empty string (default)
	// If empty, do not show icons.
	NerdFontsVersion string `yaml:"nerdFontsVersion" jsonschema:"enum=2,enum=3,enum="`
	// If true (default), file icons are shown in the file views. Only relevant if NerdFontsVersion is not empty.
	ShowFileIcons bool `yaml:"showFileIcons"`
	// How the commit graph is drawn.
	// One of: 'auto' (default) | 'classic' | 'detailed'
	// 'detailed' connects the lines to the commit circles, and shows exactly where branches fork off and merge. It draws the graph with the git branch drawing symbols (U+F5D0 to U+F60D), so it needs a terminal that draws these itself: kitty, Ghostty, Rex, WezTerm (nightly builds), Contour, or VS Code's terminal with GPU acceleration. Other terminals need a font that contains them, such as https://github.com/rbong/flog-symbols.
	// 'auto' uses 'detailed' if lazygit recognizes the terminal as one that draws these symbols (kitty, Ghostty and Rex), and 'classic' otherwise.
	CommitGraphStyle string `yaml:"commitGraphStyle" jsonschema:"enum=auto,enum=classic,enum=detailed"`
	// Length of author name in (non-expanded) commits view. 2 means show initials only.
	CommitAuthorShortLength int `yaml:"commitAuthorShortLength"`
	// Length of author name in expanded commits view. 2 means show initials only.
	CommitAuthorLongLength int `yaml:"commitAuthorLongLength"`
	// Length of commit hash in commits view. 0 shows '*' if NF icons aren't on.
	CommitHashLength int `yaml:"commitHashLength" jsonschema:"minimum=0"`
	// If true, show commit hashes alongside branch names in the branches view.
	ShowBranchCommitHash bool `yaml:"showBranchCommitHash"`
	// Whether to show the divergence from the base branch in the branches view.
	// One of: 'none' | 'onlyArrow'  | 'arrowAndNumber'
	ShowDivergenceFromBaseBranch string `yaml:"showDivergenceFromBaseBranch" jsonschema:"enum=none,enum=onlyArrow,enum=arrowAndNumber"`
	// Height of the command log view
	CommandLogSize int `yaml:"commandLogSize" jsonschema:"minimum=0"`
	// Whether to split the main window when viewing file changes.
	// One of: 'auto' | 'always'
	// If 'auto', only split the main window when a file has both staged and unstaged changes
	SplitDiff string `yaml:"splitDiff" jsonschema:"enum=auto,enum=always"`
	// Default size for focused window. Can be changed from within Lazygit with '+' and '_' (but this won't change the default).
	// One of: 'normal' (default) | 'half' | 'full'
	ScreenMode string `yaml:"screenMode" jsonschema:"enum=normal,enum=half,enum=full"`
	// Window border style.
	// One of 'rounded' (default) | 'single' | 'double' | 'hidden' | 'bold'
	Border string `yaml:"border" jsonschema:"enum=single,enum=double,enum=rounded,enum=hidden,enum=bold"`
	// If true, show a seriously epic explosion animation when nuking the working tree.
	AnimateExplosion bool `yaml:"animateExplosion"`
	// Whether to stack UI components on top of each other.
	// One of 'auto' (default) | 'always' | 'never'
	PortraitMode string `yaml:"portraitMode"`
	// In 'auto' mode, portrait mode will be used if the window width is less than or equal to portraitModeAutoMaxWidth and the window height is greater than or equal to portraitModeAutoMinHeight. Unused when portraitMode is not 'auto'.
	PortraitModeAutoMaxWidth int `yaml:"portraitModeAutoMaxWidth"`
	// In 'auto' mode, portrait mode will be used if the window width is less than or equal to portraitModeAutoMaxWidth and the window height is greater than or equal to portraitModeAutoMinHeight. Unused when portraitMode is not 'auto'.
	PortraitModeAutoMinHeight int `yaml:"portraitModeAutoMinHeight"`
	// How things are filtered when typing '/'.
	// One of 'substring' (default) | 'fuzzy'
	FilterMode string `yaml:"filterMode" jsonschema:"enum=substring,enum=fuzzy"`
	// Config relating to the spinner.
	Spinner SpinnerConfig `yaml:"spinner"`
	// Status panel view.
	// One of 'dashboard' (default) | 'allBranchesLog'
	StatusPanelView string `yaml:"statusPanelView" jsonschema:"enum=dashboard,enum=allBranchesLog"`
	// If true, jump to the Files panel after popping a stash
	SwitchToFilesAfterStashPop bool `yaml:"switchToFilesAfterStashPop"`
	// If true, jump to the Files panel after applying a stash
	SwitchToFilesAfterStashApply bool `yaml:"switchToFilesAfterStashApply"`
	// If true, when using the panel jump keys (default 1 through 5) and target panel is already active, go to next tab instead
	SwitchTabsWithPanelJumpKeys bool `yaml:"switchTabsWithPanelJumpKeys"`
}

func (c *GuiConfig) UseFuzzySearch() bool {
	return c.FilterMode == "fuzzy"
}

type ThemeConfig struct {
	// Border color of focused window
	ActiveBorderColor []string `yaml:"activeBorderColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Border color of non-focused windows
	InactiveBorderColor []string `yaml:"inactiveBorderColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Border color of focused window when searching in that window
	SearchingActiveBorderColor []string `yaml:"searchingActiveBorderColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Color of keybindings help text in the bottom line
	OptionsTextColor []string `yaml:"optionsTextColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Color and attributes of the text of the selected line. The attributes are added to those of the text, and a color replaces the colors of the text.
	// Set it to 'default' to leave the text as it is, e.g. if you don't want the selected line in bold.
	SelectedLineFgColor []string `yaml:"selectedLineFgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Background color of selected line.
	// Default: 'blue' if the terminal has a dark background, or a suitable RGB blue computed from the background color if it is light.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#highlighting-the-selected-line
	SelectedLineBgColor []string `yaml:"selectedLineBgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Background color of selected line when view doesn't have focus.
	// Default: a suitable RGB grey computed from the terminal's background color.
	InactiveViewSelectedLineBgColor []string `yaml:"inactiveViewSelectedLineBgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Foreground color of copied commit
	CherryPickedCommitFgColor []string `yaml:"cherryPickedCommitFgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Background color of copied commit
	CherryPickedCommitBgColor []string `yaml:"cherryPickedCommitBgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Foreground color of marked base commit (for rebase)
	MarkedBaseCommitFgColor []string `yaml:"markedBaseCommitFgColor"`
	// Background color of marked base commit (for rebase)
	MarkedBaseCommitBgColor []string `yaml:"markedBaseCommitBgColor"`
	// Color for file with unstaged changes
	UnstagedChangesColor []string `yaml:"unstagedChangesColor" jsonschema:"minItems=1,uniqueItems=true"`
	// Default text color
	DefaultFgColor []string `yaml:"defaultFgColor" jsonschema:"minItems=1,uniqueItems=true"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-author-color
	AuthorColors map[string]string `yaml:"authorColors"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-branch-color
	BranchColorPatterns ColorPatterns `yaml:"branchColorPatterns"`
	// Colors of the builtin diff renderer, and whether deleted and added lines have a colored background or colored text.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Custom_DiffRenderers.md#colors
	DiffColors DiffColorsConfig `yaml:"diffColors"`
}

// The colors of the builtin diff renderer. What is not set gets its default from
// the renderer.
type DiffColorsConfig struct {
	// How deleted and added lines are shown.
	// One of: 'coloredBackground' (default) | 'coloredText'
	// 'coloredText' is similar to git's own diffs. It uses the red and green of the terminal's palette, and shows - and + signs in front of the lines.
	Scheme string `yaml:"scheme" jsonschema:"enum=coloredBackground,enum=coloredText"`
	// Deleted lines
	DeletedLine StyleConfig `yaml:"deletedLine"`
	// The words that changed within a deleted line
	DeletedWords StyleConfig `yaml:"deletedWords"`
	// Deleted lines that were moved elsewhere. Git only looks for these if its diff.colorMoved config is set.
	MovedFrom StyleConfig `yaml:"movedFrom"`
	// Like movedFrom, for every other one of several moved blocks that follow each other
	MovedFromAlternative StyleConfig `yaml:"movedFromAlternative"`
	// Added lines
	AddedLine StyleConfig `yaml:"addedLine"`
	// The words that changed within an added line
	AddedWords StyleConfig `yaml:"addedWords"`
	// Added lines that were moved from elsewhere. Git only looks for these if its diff.colorMoved config is set.
	MovedTo StyleConfig `yaml:"movedTo"`
	// Like movedTo, for every other one of several moved blocks that follow each other
	MovedToAlternative StyleConfig `yaml:"movedToAlternative"`
	// Whitespace errors, such as trailing spaces
	WhitespaceError StyleConfig `yaml:"whitespaceError"`
	// The bar above each side of a merge conflict
	ConflictHeader StyleConfig `yaml:"conflictHeader"`
	// The name of the branch or commit in that bar
	ConflictHeaderNote StyleConfig `yaml:"conflictHeaderNote"`
	// The line at the end of a merge conflict
	ConflictEnd StyleConfig `yaml:"conflictEnd"`
	// The name of a file
	FileHeader StyleConfig `yaml:"fileHeader"`
	// The text next to the name of a file, e.g. its old name if it was renamed
	FileHeaderNote StyleConfig `yaml:"fileHeaderNote"`
	// The line after the name of a file
	FileHeaderRule StyleConfig `yaml:"fileHeaderRule"`
	// The position of a hunk
	HunkHeader StyleConfig `yaml:"hunkHeader"`
	// The name of the function that a hunk is in
	HunkHeaderNote StyleConfig `yaml:"hunkHeaderNote"`
	// Text that matters less than the diff itself, such as line numbers
	Faint StyleConfig `yaml:"faint"`
}

// The style of some text. A field that is not set keeps its default, so it is
// possible to change only one of them.
type StyleConfig struct {
	// Color of the text, and attributes such as 'bold'
	Fg []string `yaml:"fg" jsonschema:"minItems=1,uniqueItems=true"`
	// Background color
	Bg string `yaml:"bg"`
}

type CommitLengthConfig struct {
	// If true, show an indicator of commit message length
	Show bool `yaml:"show"`
}

type SpinnerConfig struct {
	// The frames of the spinner animation.
	Frames []string `yaml:"frames"`
	// The "speed" of the spinner in milliseconds.
	Rate int `yaml:"rate" jsonschema:"minimum=1"`
}

type GitConfig struct {
	// Array of diff renderers. If it is empty, lazygit uses its builtin renderer. Each entry has the following format:
	// [dev] The following documentation is duplicated from the DiffRendererConfig struct below.
	//
	//   # The type of diff renderer. One of: 'stdinFilter' (default) | 'extDiff'
	//   # | 'rawGit' | 'builtin'
	//   type: "stdinFilter"
	//
	//   # A name for the diff renderer, shown in the notification when cycling
	//   # renderers. If not set, the name is derived from the first word of the
	//   # renderer command.
	//   name: ""
	//
	//   # Value of the --color arg in the git diff command. Only used for type
	//   # 'stdinFilter'. Some renderers want this to be set to 'always' and some
	//   # want it set to 'never'.
	//   colorArg: "always"
	//
	//   # The command to use for rendering diffs. This is either a stdinFilter or
	//   # an external diff command, depending on the type field; not applicable if
	//   # the type is 'rawGit' or 'builtin'.
	//   # e.g.
	//   # diff-so-fancy
	//   # delta --dark --paging=never
	//   # ydiff -p cat
	//   # difft --color=always
	//   command: ""
	//
	//   # Extra arguments (array of strings) passed to the git command. Only
	//   # applicable if the type is 'rawGit'.
	//   args: []
	//
	//   # Whether to show line numbers next to the lines of the diff. Only
	//   # applicable if the type is 'builtin'.
	//   lineNumbers: false
	//
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Custom_DiffRenderers.md for more information.
	DiffRenderers []DiffRendererConfig `yaml:"diffRenderers"`
	// Config relating to committing
	Commit CommitConfig `yaml:"commit"`
	// Config relating to merging
	Merging MergingConfig `yaml:"merging"`
	// list of branches that are considered 'main' branches, used when displaying commits
	MainBranches []string `yaml:"mainBranches" jsonschema:"uniqueItems=true"`
	// Prefixes to use when skipping hooks. E.g. if set to ['WIP'], then pre-commit hooks will be skipped when the commit message starts with 'WIP'. The first entry in the array will be used for the "Commit changes without pre-commit hook" command.
	SkipHookPrefixes []string `yaml:"skipHookPrefixes" jsonschema:"uniqueItems=true"`
	// If true, periodically fetch from remote
	AutoFetch bool `yaml:"autoFetch"`
	// If true, periodically refresh files and submodules
	AutoRefresh bool `yaml:"autoRefresh"`
	// If true, poll the repo periodically for external ref changes (commits, branch updates, checkouts made outside lazygit) and refresh when one is detected. Independent of autoRefresh, which only governs the files panel.
	AutoDetectExternalChanges bool `yaml:"autoDetectExternalChanges"`
	// If not "none", lazygit will automatically fast-forward local branches to match their upstream after fetching. Applies to branches that are not the currently checked out branch, and only to those that are strictly behind their upstream (as opposed to diverged). A branch that is checked out in another worktree is fast-forwarded there, unless that worktree has changes to tracked files or is in the middle of a rebase or bisect.
	// Possible values: 'none' | 'onlyMainBranches' | 'allBranches'
	AutoForwardBranches string `yaml:"autoForwardBranches" jsonschema:"enum=none,enum=onlyMainBranches,enum=allBranches"`
	// If true, pass the --all arg to git fetch
	FetchAll bool `yaml:"fetchAll"`
	// If true, lazygit will automatically stage files that used to have merge conflicts but no longer do; and it will also ask you if you want to continue a merge or rebase if you've resolved all conflicts. If false, it won't do either of these things.
	AutoStageResolvedConflicts bool `yaml:"autoStageResolvedConflicts"`
	// The logs that the main window shows for the branch, remote branch or tag that is selected in its panel. With more than one, `|` and `\` cycle through them. Each entry has the following format:
	// [dev] The following documentation is duplicated from the BranchLogConfig struct below.
	//
	//   # A name for the log, shown in the title of the main view.
	//   name: ""
	//
	//   # The command that prints the log. In git.branchLogs, '{{branchName}}'
	//   # stands for the selected branch, remote branch or tag. Without a
	//   # command, lazygit shows the log itself, with the commit graph of the
	//   # commits panel.
	//   customLogCommand: ""
	//
	//   # Whether long lines of the log wrap. Turn this off for a log with a
	//   # graph, because a line that wraps breaks up the graph. Only for a
	//   # customLogCommand; the lines of lazygit's own log never wrap.
	//   wrapLines: true
	//
	//   # If true, lazygit's own log follows only the first parent of each
	//   # merge commit, as git log --first-parent does. In the log of a branch
	//   # that other branches were merged into, it shows the merge commits, but
	//   # not the commits that they brought in. Not for a customLogCommand.
	//   firstParent: false
	BranchLogs []BranchLogConfig `yaml:"branchLogs"`
	// The logs of all branches that the status panel shows in the main window; they are cycled in order of appearance. The entries have the same format as those of branchLogs.
	AllBranchesLogs []BranchLogConfig `yaml:"allBranchesLogs"`
	// If true, git diffs are rendered with the `--ignore-all-space` flag, which ignores whitespace changes. Can be toggled from within Lazygit with `<ctrl+w>`.
	IgnoreWhitespaceInDiffView bool `yaml:"ignoreWhitespaceInDiffView"`
	// The number of lines of context to show around each diff hunk. Can be changed from within Lazygit with the `{` and `}` keys. The `&` key toggles between this and showing whole files.
	DiffContextSize uint64 `yaml:"diffContextSize"`
	// The threshold for considering a file to be renamed, in percent. Can be changed from within Lazygit with the `(` and `)` keys.
	RenameSimilarityThreshold int `yaml:"renameSimilarityThreshold" jsonschema:"minimum=0,maximum=100"`
	// If true, do not spawn a separate process when using GPG
	OverrideGpg bool `yaml:"overrideGpg"`
	// If true, do not allow force pushes
	DisableForcePushing bool `yaml:"disableForcePushing"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#predefined-commit-message-prefix
	CommitPrefix []CommitPrefixConfig `yaml:"commitPrefix"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#predefined-commit-message-prefix
	CommitPrefixes map[string][]CommitPrefixConfig `yaml:"commitPrefixes"`
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#predefined-branch-name-prefix
	BranchPrefix string `yaml:"branchPrefix"`
	// If true, parse emoji strings in commit messages e.g. render :rocket: as 🚀
	// (This should really be under 'gui', not 'git')
	ParseEmoji bool `yaml:"parseEmoji"`
	// Config for showing the log in the commits view
	Log LogConfig `yaml:"log"`
	// How branches are sorted in the local branches view.
	// One of: 'date' (default) | 'recency' | 'alphabetical'
	// Can be changed from within Lazygit with the Sort Order menu (`s`) in the branches panel.
	LocalBranchSortOrder string `yaml:"localBranchSortOrder" jsonschema:"enum=date,enum=recency,enum=alphabetical"`
	// How branches are sorted in the remote branches view.
	// One of: 'date' (default) | 'alphabetical'
	// Can be changed from within Lazygit with the Sort Order menu (`s`) in the remote branches panel.
	RemoteBranchSortOrder string `yaml:"remoteBranchSortOrder" jsonschema:"enum=date,enum=alphabetical"`
	// When copying commit hashes to the clipboard, truncate them to this length. Set to 0 to disable truncation.
	TruncateCopiedCommitHashesTo int `yaml:"truncateCopiedCommitHashesTo"`
}

type DiffRendererCommandType string

func (DiffRendererCommandType) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Examples = []any{
		"delta --dark --paging=never",
		"diff-so-fancy",
		"ydiff -p cat",
		"difft --color=always",
	}
}

// [dev] This documentation is duplicated in the GitConfig struct. If you make changes here, make them there too.
type DiffRendererConfig struct {
	// The type of diff renderer. One of: 'stdinFilter' (default) | 'extDiff' | 'rawGit' | 'builtin'
	Type string `yaml:"type" jsonschema:"enum=stdinFilter,enum=extDiff,enum=rawGit,enum=builtin"`
	// A name for the diff renderer, shown in the notification when cycling renderers. If not set, the name is derived from the first word of the renderer command.
	Name string `yaml:"name"`
	// Value of the --color arg in the git diff command. Only used for type 'stdinFilter'. Some renderers want this to be set to 'always' and some want it set to 'never'.
	ColorArg string `yaml:"colorArg" jsonschema:"enum=always,enum=never"`
	// The command to use for rendering diffs. This is either a stdinFilter or an external diff command, depending on the type field; not applicable if the type is 'rawGit' or 'builtin'.
	// e.g.
	// diff-so-fancy
	// delta --dark --paging=never
	// ydiff -p cat
	// difft --color=always
	Command DiffRendererCommandType `yaml:"command"`
	// Extra arguments (array of strings) passed to the git command. Only applicable if the type is 'rawGit'.
	Args []string `yaml:"args"`
	// Whether to show line numbers next to the lines of the diff. Only applicable if the type is 'builtin'.
	LineNumbers bool `yaml:"lineNumbers"`
}

// [dev] This documentation is duplicated in the GitConfig struct. If you make changes here, make them there too.
type BranchLogConfig struct {
	// A name for the log, shown in the title of the main view.
	Name string `yaml:"name,omitempty"`
	// The command that prints the log. In git.branchLogs, '{{branchName}}' stands for the selected branch, remote branch or tag. Without a command, lazygit shows the log itself, with the commit graph of the commits panel.
	CustomLogCommand string `yaml:"customLogCommand,omitempty"`
	// Whether long lines of the log wrap. Turn this off for a log with a graph, because a line that wraps breaks up the graph. Only for a customLogCommand; the lines of lazygit's own log never wrap. Default: true
	// [dev] Pointer to bool so that we can distinguish unset (nil) from false.
	WrapLines *bool `yaml:"wrapLines,omitempty"`
	// If true, lazygit's own log follows only the first parent of each merge commit, as git log --first-parent does. In the log of a branch that other branches were merged into, it shows the merge commits, but not the commits that they brought in. Not for a customLogCommand.
	FirstParent bool `yaml:"firstParent,omitempty"`
}

func (self *BranchLogConfig) WrapsLines() bool {
	if self.CustomLogCommand == "" {
		return false
	}

	return self.WrapLines == nil || *self.WrapLines
}

type CommitConfig struct {
	// If true, pass '--signoff' flag when committing
	SignOff bool `yaml:"signOff"`
	// Automatic WYSIWYG wrapping of the commit message as you type
	AutoWrapCommitMessage bool `yaml:"autoWrapCommitMessage"`
	// If autoWrapCommitMessage is true, the width to wrap to
	AutoWrapWidth int `yaml:"autoWrapWidth"`
}

type MergingConfig struct {
	// If true, run merges in a subprocess so that if a commit message is required, Lazygit will not hang
	// Only applicable to unix users.
	ManualCommit bool `yaml:"manualCommit"`
	// Extra args passed to `git merge`, e.g. --no-ff
	Args string `yaml:"args" jsonschema:"example=--no-ff"`
	// The commit message to use for a squash merge commit. Can contain "{{selectedRef}}" and "{{currentBranch}}" placeholders.
	// If HEAD is detached, "{{currentBranch}}" is the branch being rebased, or "HEAD" if no rebase is in progress.
	SquashMergeMessage string `yaml:"squashMergeMessage"`
}

type LogConfig struct {
	// One of: 'date-order' | 'author-date-order' | 'topo-order'
	// 'topo-order' makes it easier to read the git log graph, but commits may not appear chronologically. See https://git-scm.com/docs/
	//
	// Can be changed from within Lazygit with `Log menu -> Commit sort order` (`<ctrl+l>` in the commits window by default).
	Order string `yaml:"order" jsonschema:"enum=date-order,enum=author-date-order,enum=topo-order"`
	// This determines whether the git graph is rendered in the commits panel
	// One of 'always' | 'never' | 'when-maximised'
	//
	// Can be toggled from within lazygit with `Log menu -> Show git graph` (`<ctrl+l>` in the commits window by default).
	ShowGraph string `yaml:"showGraph" jsonschema:"enum=always,enum=never,enum=when-maximised"`
	// Displays the whole git graph by default in the commits view: the commits of the branches that 'wholeGraphBranches' names, not only those of the checked-out branch
	//
	// Can be toggled from within lazygit with `Log menu -> Show other branches` (`<ctrl+l>` in the commits window by default).
	ShowWholeGraph bool `yaml:"showWholeGraph"`
	// Which branches the whole git graph shows besides the checked-out branch.
	// One of: 'upstream' | 'local' | 'localAndUpstreams' | 'localAndRemote' | 'all'
	// 'upstream' is the upstream of the checked-out branch, 'localAndUpstreams' the local branches and their upstreams, and 'all' the local and remote branches and the tags.
	//
	// Can be changed from within Lazygit with `Log menu -> Which other branches to show` (`<ctrl+l>` in the commits window by default).
	WholeGraphBranches string `yaml:"wholeGraphBranches" jsonschema:"enum=upstream,enum=local,enum=localAndUpstreams,enum=localAndRemote,enum=all"`
}

type CommitPrefixConfig struct {
	// pattern to match on. E.g. for 'feature/AB-123' to match on the AB-123 use "^\\w+\\/(\\w+-\\w+).*"
	Pattern string `yaml:"pattern" jsonschema:"example=^\\w+\\/(\\w+-\\w+).*"`
	// Replace directive. E.g. for 'feature/AB-123' to start the commit message with 'AB-123 ' use "[$1] "
	Replace string `yaml:"replace" jsonschema:"example=[$1]"`
}

type WorktreeConfig struct {
	// Default parent directory for new worktrees. It is offered as a candidate location alongside the parent directories of any worktrees you already have.
	// A relative path is resolved against the repository's root directory, so "../worktrees" sits beside the repo and ".worktrees" sits inside it.
	// A leading "~" is expanded to your home directory, so "~/worktrees" works.
	DefaultPath string `yaml:"defaultPath"`
}

type MultiRepoConfig struct {
	// How many directory levels below the start directory lazygit searches for git repos. A value of 1 searches only the direct subdirectories.
	MaxDepth int `yaml:"maxDepth" jsonschema:"minimum=1"`
}

type UpdateConfig struct {
	// One of: 'prompt' (default) | 'background' | 'never'
	// 'prompt': check for updates regularly, and remind you when there is one.
	// 'background': like 'prompt', but if lazygit was installed from one of our release archives, install updates without asking.
	// 'never': check for updates, and show a note in the bottom-right corner when there is one, but don't remind you of it. To turn off the checks, set 'days' to 0.
	Method string `yaml:"method" jsonschema:"enum=prompt,enum=background,enum=never"`
	// Period in days between update checks. Set it to 0 to turn off the checks; you can still check for an update with 'u' in the status panel.
	Days int64 `yaml:"days" jsonschema:"minimum=0"`
}

type KeybindingConfig struct {
	Universal      KeybindingUniversalConfig      `yaml:"universal"`
	Status         KeybindingStatusConfig         `yaml:"status"`
	Files          KeybindingFilesConfig          `yaml:"files"`
	Branches       KeybindingBranchesConfig       `yaml:"branches"`
	Commits        KeybindingCommitsConfig        `yaml:"commits"`
	AmendAttribute KeybindingAmendAttributeConfig `yaml:"amendAttribute"`
	Stash          KeybindingStashConfig          `yaml:"stash"`
	CommitFiles    KeybindingCommitFilesConfig    `yaml:"commitFiles"`
	Main           KeybindingMainConfig           `yaml:"main"`
	Submodules     KeybindingSubmodulesConfig     `yaml:"submodules"`
	Repos          KeybindingReposConfig          `yaml:"repos"`
	CommitMessage  KeybindingCommitMessageConfig  `yaml:"commitMessage"`
}

type KeybindingUniversalConfig struct {
	Quit                              Keybinding   `yaml:"quit"`
	SuspendApp                        Keybinding   `yaml:"suspendApp"`
	Return                            Keybinding   `yaml:"return"`
	QuitWithoutChangingDirectory      Keybinding   `yaml:"quitWithoutChangingDirectory"`
	TogglePanel                       Keybinding   `yaml:"togglePanel"`
	PrevItem                          Keybinding   `yaml:"prevItem"`
	NextItem                          Keybinding   `yaml:"nextItem"`
	PrevPage                          Keybinding   `yaml:"prevPage"`
	NextPage                          Keybinding   `yaml:"nextPage"`
	ScrollLeft                        Keybinding   `yaml:"scrollLeft"`
	ScrollRight                       Keybinding   `yaml:"scrollRight"`
	GotoTop                           Keybinding   `yaml:"gotoTop"`
	GotoBottom                        Keybinding   `yaml:"gotoBottom"`
	ToggleRangeSelect                 Keybinding   `yaml:"toggleRangeSelect"`
	RangeSelectDown                   Keybinding   `yaml:"rangeSelectDown"`
	RangeSelectUp                     Keybinding   `yaml:"rangeSelectUp"`
	PrevBlock                         Keybinding   `yaml:"prevBlock"`
	NextBlock                         Keybinding   `yaml:"nextBlock"`
	JumpToBlock                       []Keybinding `yaml:"jumpToBlock"`
	FocusMainView                     Keybinding   `yaml:"focusMainView"`
	JumpToFile                        Keybinding   `yaml:"jumpToFile"`
	JumpBack                          Keybinding   `yaml:"jumpBack"`
	JumpForward                       Keybinding   `yaml:"jumpForward"`
	NextMatch                         Keybinding   `yaml:"nextMatch"`
	PrevMatch                         Keybinding   `yaml:"prevMatch"`
	StartSearch                       Keybinding   `yaml:"startSearch"`
	MoveWordLeft                      Keybinding   `yaml:"moveWordLeft"`      // <alt+left> on Mac
	MoveWordRight                     Keybinding   `yaml:"moveWordRight"`     // <alt+right> on Mac
	BackspaceWord                     Keybinding   `yaml:"backspaceWord"`     // <alt+backspace> on Mac
	ForwardDeleteWord                 Keybinding   `yaml:"forwardDeleteWord"` // <alt+delete> on Mac
	OptionMenu                        Keybinding   `yaml:"optionMenu"`
	Select                            Keybinding   `yaml:"select"`
	GoInto                            Keybinding   `yaml:"goInto"`
	Confirm                           Keybinding   `yaml:"confirm"`
	ConfirmMenu                       Keybinding   `yaml:"confirmMenu"`
	ConfirmSuggestion                 Keybinding   `yaml:"confirmSuggestion"`
	ConfirmInEditor                   Keybinding   `yaml:"confirmInEditor"` // <meta+enter> on Mac
	Remove                            Keybinding   `yaml:"remove"`
	New                               Keybinding   `yaml:"new"`
	NewWorktree                       Keybinding   `yaml:"newWorktree"`
	Edit                              Keybinding   `yaml:"edit"`
	OpenFile                          Keybinding   `yaml:"openFile"`
	ScrollUpMain                      Keybinding   `yaml:"scrollUpMain"`
	ScrollDownMain                    Keybinding   `yaml:"scrollDownMain"`
	ExecuteShellCommand               Keybinding   `yaml:"executeShellCommand"`
	CreateRebaseOptionsMenu           Keybinding   `yaml:"createRebaseOptionsMenu"`
	Push                              Keybinding   `yaml:"pushFiles"` // 'Files' appended for legacy reasons
	Pull                              Keybinding   `yaml:"pullFiles"` // 'Files' appended for legacy reasons
	Refresh                           Keybinding   `yaml:"refresh"`
	CreatePatchOptionsMenu            Keybinding   `yaml:"createPatchOptionsMenu"`
	NextTab                           Keybinding   `yaml:"nextTab"`
	PrevTab                           Keybinding   `yaml:"prevTab"`
	NextScreenMode                    Keybinding   `yaml:"nextScreenMode"`
	PrevScreenMode                    Keybinding   `yaml:"prevScreenMode"`
	CycleDiffRenderers                Keybinding   `yaml:"cycleDiffRenderers"`
	CycleDiffRenderersReverse         Keybinding   `yaml:"cycleDiffRenderersReverse"`
	Undo                              Keybinding   `yaml:"undo"`
	Redo                              Keybinding   `yaml:"redo"`
	FilteringMenu                     Keybinding   `yaml:"filteringMenu"`
	DiffingMenu                       Keybinding   `yaml:"diffingMenu"`
	CopyToClipboard                   Keybinding   `yaml:"copyToClipboard"`
	OpenRecentRepos                   Keybinding   `yaml:"openRecentRepos"`
	SubmitEditorText                  Keybinding   `yaml:"submitEditorText"`
	ExtrasMenu                        Keybinding   `yaml:"extrasMenu"`
	ToggleWhitespaceInDiffView        Keybinding   `yaml:"toggleWhitespaceInDiffView"`
	IncreaseContextInDiffView         Keybinding   `yaml:"increaseContextInDiffView"`
	DecreaseContextInDiffView         Keybinding   `yaml:"decreaseContextInDiffView"`
	ToggleWholeFileInDiffView         Keybinding   `yaml:"toggleWholeFileInDiffView"`
	IncreaseRenameSimilarityThreshold Keybinding   `yaml:"increaseRenameSimilarityThreshold"`
	DecreaseRenameSimilarityThreshold Keybinding   `yaml:"decreaseRenameSimilarityThreshold"`
	OpenDiffTool                      Keybinding   `yaml:"openDiffTool"`
	EditConfig                        Keybinding   `yaml:"editConfig"`
	ShowCommitMessage                 Keybinding   `yaml:"showCommitMessage"`
}

type KeybindingStatusConfig struct {
	CheckForUpdate             Keybinding `yaml:"checkForUpdate"`
	RecentRepos                Keybinding `yaml:"recentRepos"`
	AllBranchesLogGraph        Keybinding `yaml:"allBranchesLogGraph"`
	AllBranchesLogGraphReverse Keybinding `yaml:"allBranchesLogGraphReverse"`
}

type KeybindingFilesConfig struct {
	CommitChanges            Keybinding `yaml:"commitChanges"`
	CommitChangesWithoutHook Keybinding `yaml:"commitChangesWithoutHook"`
	AmendLastCommit          Keybinding `yaml:"amendLastCommit"`
	CommitChangesWithEditor  Keybinding `yaml:"commitChangesWithEditor"`
	FindBaseCommitForFixup   Keybinding `yaml:"findBaseCommitForFixup"`
	ConfirmDiscard           Keybinding `yaml:"confirmDiscard"`
	IgnoreFile               Keybinding `yaml:"ignoreFile"`
	RefreshFiles             Keybinding `yaml:"refreshFiles"`
	StashAllChanges          Keybinding `yaml:"stashAllChanges"`
	ViewStashOptions         Keybinding `yaml:"viewStashOptions"`
	ToggleStagedAll          Keybinding `yaml:"toggleStagedAll"`
	ViewResetOptions         Keybinding `yaml:"viewResetOptions"`
	Fetch                    Keybinding `yaml:"fetch"`
	ToggleTreeView           Keybinding `yaml:"toggleTreeView"`
	OpenMergeOptions         Keybinding `yaml:"openMergeOptions"`
	OpenStatusFilter         Keybinding `yaml:"openStatusFilter"`
	CopyFileInfoToClipboard  Keybinding `yaml:"copyFileInfoToClipboard"`
	CollapseAll              Keybinding `yaml:"collapseAll"`
	ExpandAll                Keybinding `yaml:"expandAll"`
}

type KeybindingBranchesConfig struct {
	CreatePullRequest        Keybinding `yaml:"createPullRequest"`
	ViewPullRequestOptions   Keybinding `yaml:"viewPullRequestOptions"`
	OpenPullRequestInBrowser Keybinding `yaml:"openPullRequestInBrowser"`
	CopyPullRequestURL       Keybinding `yaml:"copyPullRequestURL"`
	CheckoutBranchByName     Keybinding `yaml:"checkoutBranchByName"`
	ForceCheckoutBranch      Keybinding `yaml:"forceCheckoutBranch"`
	CheckoutPreviousBranch   Keybinding `yaml:"checkoutPreviousBranch"`
	RebaseBranch             Keybinding `yaml:"rebaseBranch"`
	RenameBranch             Keybinding `yaml:"renameBranch"`
	MergeIntoCurrentBranch   Keybinding `yaml:"mergeIntoCurrentBranch"`
	MoveCommitsToNewBranch   Keybinding `yaml:"moveCommitsToNewBranch"`
	ViewGitFlowOptions       Keybinding `yaml:"viewGitFlowOptions"`
	FastForward              Keybinding `yaml:"fastForward"`
	CreateTag                Keybinding `yaml:"createTag"`
	PushTag                  Keybinding `yaml:"pushTag"`
	SetUpstream              Keybinding `yaml:"setUpstream"`
	FetchRemote              Keybinding `yaml:"fetchRemote"`
	AddForkRemote            Keybinding `yaml:"addForkRemote"`
	SortOrder                Keybinding `yaml:"sortOrder"`
	ToggleShowInGraph        Keybinding `yaml:"toggleShowInGraph"`
}

type KeybindingCommitsConfig struct {
	SquashDown                     Keybinding `yaml:"squashDown"`
	RenameCommit                   Keybinding `yaml:"renameCommit"`
	RenameCommitWithEditor         Keybinding `yaml:"renameCommitWithEditor"`
	ViewResetOptions               Keybinding `yaml:"viewResetOptions"`
	MarkCommitAsFixup              Keybinding `yaml:"markCommitAsFixup"`
	SetFixupMessage                Keybinding `yaml:"setFixupMessage"`
	CreateFixupCommit              Keybinding `yaml:"createFixupCommit"`
	SquashAboveCommits             Keybinding `yaml:"squashAboveCommits"`
	MoveDownCommit                 Keybinding `yaml:"moveDownCommit"`
	MoveUpCommit                   Keybinding `yaml:"moveUpCommit"`
	AmendToCommit                  Keybinding `yaml:"amendToCommit"`
	ResetCommitAuthor              Keybinding `yaml:"resetCommitAuthor"`
	PickCommit                     Keybinding `yaml:"pickCommit"`
	RevertCommit                   Keybinding `yaml:"revertCommit"`
	CherryPickCopy                 Keybinding `yaml:"cherryPickCopy"`
	PasteCommits                   Keybinding `yaml:"pasteCommits"`
	MarkCommitAsBaseForRebase      Keybinding `yaml:"markCommitAsBaseForRebase"`
	CreateTag                      Keybinding `yaml:"tagCommit"`
	CheckoutCommit                 Keybinding `yaml:"checkoutCommit"`
	ResetCherryPick                Keybinding `yaml:"resetCherryPick"`
	CopyCommitAttributeToClipboard Keybinding `yaml:"copyCommitAttributeToClipboard"`
	OpenLogMenu                    Keybinding `yaml:"openLogMenu"`
	OpenInBrowser                  Keybinding `yaml:"openInBrowser"`
	OpenPullRequestInBrowser       Keybinding `yaml:"openPullRequestInBrowser"`
	ViewBisectOptions              Keybinding `yaml:"viewBisectOptions"`
	StartInteractiveRebase         Keybinding `yaml:"startInteractiveRebase"`
	SelectCommitsOfCurrentBranch   Keybinding `yaml:"selectCommitsOfCurrentBranch"`
}

type KeybindingAmendAttributeConfig struct {
	ResetAuthor Keybinding `yaml:"resetAuthor"`
	SetAuthor   Keybinding `yaml:"setAuthor"`
	AddCoAuthor Keybinding `yaml:"addCoAuthor"`
}

type KeybindingStashConfig struct {
	PopStash    Keybinding `yaml:"popStash"`
	RenameStash Keybinding `yaml:"renameStash"`
}

type KeybindingCommitFilesConfig struct {
	CheckoutCommitFile Keybinding `yaml:"checkoutCommitFile"`
}

type KeybindingMainConfig struct {
	PrevHunk             Keybinding `yaml:"prevHunk"`
	NextHunk             Keybinding `yaml:"nextHunk"`
	PrevFile             Keybinding `yaml:"prevFile"`
	NextFile             Keybinding `yaml:"nextFile"`
	ToggleSelectHunk     Keybinding `yaml:"toggleSelectHunk"`
	PickBothHunks        Keybinding `yaml:"pickBothHunks"`
	EditSelectHunk       Keybinding `yaml:"editSelectHunk"`
	ShowOriginOfLine     Keybinding `yaml:"showOriginOfLine"`
	FindMatchingDiffLine Keybinding `yaml:"findMatchingDiffLine"`
}

type KeybindingSubmodulesConfig struct {
	Init     Keybinding `yaml:"init"`
	Update   Keybinding `yaml:"update"`
	BulkMenu Keybinding `yaml:"bulkMenu"`
}

type KeybindingReposConfig struct {
	HalfPageUp       Keybinding `yaml:"halfPageUp"`
	HalfPageDown     Keybinding `yaml:"halfPageDown"`
	FetchAll         Keybinding `yaml:"fetchAll"`
	PullAll          Keybinding `yaml:"pullAll"`
	ToggleOnlyBehind Keybinding `yaml:"toggleOnlyBehind"`
}

type KeybindingCommitMessageConfig struct {
	CommitMenu Keybinding `yaml:"commitMenu"`
}

// OSConfig contains config on the level of the os
type OSConfig struct {
	// Command for editing a file. Should contain "{{filename}}".
	Edit string `yaml:"edit,omitempty"`

	// Command for editing a file at a given line number. Should contain "{{filename}}", and may optionally contain "{{line}}".
	EditAtLine string `yaml:"editAtLine,omitempty"`

	// Same as EditAtLine, except that the command needs to wait until the window is closed.
	EditAtLineAndWait string `yaml:"editAtLineAndWait,omitempty"`

	// Whether lazygit suspends until an edit process returns
	// [dev] Pointer to bool so that we can distinguish unset (nil) from false.
	// [dev] We're naming this `editInTerminal` for backwards compatibility
	SuspendOnEdit *bool `yaml:"editInTerminal,omitempty"`

	// For opening a directory in an editor
	OpenDirInEditor string `yaml:"openDirInEditor,omitempty"`

	// A built-in preset that sets all of the above settings. Supported presets are defined in the getPreset function in editor_presets.go.
	EditPreset string `yaml:"editPreset,omitempty" jsonschema:"example=vim,example=nvim,example=emacs,example=nano,example=vscode,example=sublime,example=kakoune,example=helix,example=xcode,example=zed,example=acme"`

	// Command for opening a file, as if the file is double-clicked. Should contain "{{filename}}", but doesn't support "{{line}}".
	Open string `yaml:"open,omitempty"`

	// Command for opening a link. Should contain "{{link}}".
	OpenLink string `yaml:"openLink,omitempty"`

	// CopyToClipboardCmd is the command for copying to clipboard.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-command-for-copying-to-and-pasting-from-clipboard
	CopyToClipboardCmd string `yaml:"copyToClipboardCmd,omitempty"`

	// ReadFromClipboardCmd is the command for reading the clipboard.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#custom-command-for-copying-to-and-pasting-from-clipboard
	ReadFromClipboardCmd string `yaml:"readFromClipboardCmd,omitempty"`

	// A shell startup file containing shell aliases or shell functions. This will be sourced before running any shell commands, so that shell functions are available in the `:` command prompt or even in custom commands.
	// See https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#using-aliases-or-functions-in-shell-commands
	ShellFunctionsFile string `yaml:"shellFunctionsFile"`
}

type CustomCommandAfterHook struct {
	CheckForConflicts bool `yaml:"checkForConflicts"`
}

type CustomCommand struct {
	// The key to trigger the command. Use a single letter or one of the values from https://github.com/jesseduffield/lazygit/blob/master/docs/keybindings/Custom_Keybindings.md. To bind several alternates to the same command, use a sequence (e.g. `[a, b]`).
	Key Keybinding `yaml:"key"`
	// Instead of defining a single custom command, create a menu of custom commands. Useful for grouping related commands together under a single keybinding, and for keeping them out of the global keybindings menu.
	// When using this, all other fields except Key and Description are ignored and must be empty.
	CommandMenu []CustomCommand `yaml:"commandMenu"`
	// The context in which to listen for the key. Valid values are: status, files, worktrees, localBranches, remotes, remoteBranches, tags, commits, reflogCommits, subCommits, commitFiles, stash, and global. Multiple contexts separated by comma are allowed; most useful for "commits, subCommits" or "files, commitFiles".
	Context string `yaml:"context" jsonschema:"example=status,example=files,example=worktrees,example=localBranches,example=remotes,example=remoteBranches,example=tags,example=commits,example=reflogCommits,example=subCommits,example=commitFiles,example=stash,example=global"`
	// The command to run (using Go template syntax for placeholder values)
	Command string `yaml:"command" jsonschema:"example=git fetch {{.Form.Remote}} {{.Form.Branch}} && git checkout FETCH_HEAD"`
	// A list of prompts that will request user input before running the final command
	Prompts []CustomCommandPrompt `yaml:"prompts"`
	// Text to display while waiting for command to finish
	LoadingText string `yaml:"loadingText" jsonschema:"example=Loading..."`
	// Label for the custom command when displayed in the keybindings menu
	Description string `yaml:"description"`
	// Where the output of the command should go. 'none' discards it, 'terminal' suspends lazygit and runs the command in the terminal (useful for commands that require user input), 'log' streams it to the command log, 'logWithPty' is like 'log' but runs the command in a pseudo terminal (can be useful for commands that produce colored output when the output is a terminal), and 'popup' shows it in a popup.
	Output string `yaml:"output" jsonschema:"enum=none,enum=terminal,enum=log,enum=logWithPty,enum=popup"`
	// The title to display in the popup panel if output is set to 'popup'. If left unset, the command will be used as the title.
	OutputTitle string `yaml:"outputTitle"`
	// Actions to take after the command has completed
	// [dev] Pointer so that we can tell whether it appears in the config file
	After *CustomCommandAfterHook `yaml:"after"`
}

func (c *CustomCommand) GetDescription() string {
	if c.Description != "" {
		return c.Description
	}

	return c.Command
}

type CustomCommandPrompt struct {
	// One of: 'input' | 'menu' | 'confirm' | 'menuFromCommand'
	Type string `yaml:"type"`
	// Used to reference the entered value from within the custom command. E.g. a prompt with `key: 'Branch'` can be referred to as `{{.Form.Branch}}` in the command
	Key string `yaml:"key"`
	// The title to display in the popup panel
	Title string `yaml:"title"`

	// The initial value to appear in the text box.
	// Only for input prompts.
	InitialValue string `yaml:"initialValue"`
	// Shows suggestions as the input is entered
	// Only for input prompts.
	Suggestions CustomCommandSuggestions `yaml:"suggestions"`

	// The message of the confirmation prompt.
	// Only for confirm prompts.
	Body string `yaml:"body" jsonschema:"example=Are you sure you want to push to the remote?"`

	// Menu options.
	// Only for menu prompts.
	Options []CustomCommandMenuOption `yaml:"options"`

	// The command to run to generate menu options
	// Only for menuFromCommand prompts.
	Command string `yaml:"command" jsonschema:"example=git fetch {{.Form.Remote}} {{.Form.Branch}} && git checkout FETCH_HEAD"`
	// The regexp to run specifying groups which are going to be kept from the command's output.
	// Only for menuFromCommand prompts.
	Filter string `yaml:"filter" jsonschema:"example=.*{{.SelectedRemote.Name }}/(?P<branch>.*)"`
	// How to format matched groups from the filter to construct a menu item's value.
	// Only for menuFromCommand prompts.
	ValueFormat string `yaml:"valueFormat" jsonschema:"example={{ .branch }}"`
	// Like valueFormat but for the labels. If `labelFormat` is not specified, `valueFormat` is shown instead.
	// Only for menuFromCommand prompts.
	LabelFormat string `yaml:"labelFormat" jsonschema:"example={{ .branch | green }}"`

	// A Go template expression evaluated against the current form state. If it resolves to empty string or 'false', the prompt is skipped.
	Condition string `yaml:"condition" jsonschema:"example={{ eq .Form.Choice \"yes\" }}"`
}

type CustomCommandSuggestions struct {
	// Uses built-in logic to obtain the suggestions. One of 'authors' | 'branches' | 'files' | 'refs' | 'remotes' | 'remoteBranches' | 'tags'
	Preset string `yaml:"preset" jsonschema:"enum=authors,enum=branches,enum=files,enum=refs,enum=remotes,enum=remoteBranches,enum=tags"`
	// Command to run such that each line in the output becomes a suggestion. Mutually exclusive with 'preset' field.
	Command string `yaml:"command" jsonschema:"example=git fetch {{.Form.Remote}} {{.Form.Branch}} && git checkout FETCH_HEAD"`
}

type CustomCommandMenuOption struct {
	// The first part of the label
	Name string `yaml:"name"`
	// The second part of the label
	Description string `yaml:"description"`
	// The value that will be used in the command
	Value string `yaml:"value" jsonschema:"example=feature,minLength=1"`
	// Keybinding to invoke this menu option without needing to navigate to it. Accepts either a single key or a sequence of alternates.
	Key Keybinding `yaml:"key"`
}

type CustomIconsConfig struct {
	// Map of filenames to icon properties (icon and color)
	Filenames map[string]IconProperties `yaml:"filenames"`
	// Map of file extensions (including the dot) to icon properties (icon and color)
	Extensions map[string]IconProperties `yaml:"extensions"`
}

type IconProperties struct {
	Icon  string `yaml:"icon"`
	Color string `yaml:"color"`
}

func GetDefaultConfig() *UserConfig {
	// This is only for tests; we don't want to use the test runner's host platform in that case,
	// but always use the fallback bindings
	return GetDefaultConfigForPlatform("")
}

func GetDefaultConfigForPlatform(platform string) *UserConfig {
	return &UserConfig{
		Gui: GuiConfig{
			ScrollHeight:              2,
			ScrollPastBottom:          true,
			ScrollOffMargin:           2,
			ScrollOffBehavior:         "margin",
			TabWidth:                  4,
			MouseEvents:               true,
			SkipAmendWarning:          false,
			SkipDiscardChangeWarning:  false,
			SkipStashWarning:          false,
			SidePanelWidth:            0.3333,
			ExpandFocusedSidePanel:    false,
			ExpandedSidePanelWeight:   2,
			ShrinkSidePanelsToContent: false,
			SidePanels: []SidePanel{
				{"status"},
				{"files", "worktrees", "submodules"},
				{"branches", "remotes", "tags"},
				{"commits", "reflog"},
				{"stash"},
			},
			MainPanelSplitMode:       "flexible",
			EnlargedSideViewLocation: "left",
			WrapLinesInDiffView:      true,
			UseHunkModeInDiffView:    true,
			Language:                 "auto",
			TimeFormat:               "02 Jan 06",
			ShortTimeFormat:          time.Kitchen,
			ColorScheme:              "auto",
			Theme: ThemeConfig{
				ActiveBorderColor:          []string{"green", "bold"},
				SearchingActiveBorderColor: []string{"cyan", "bold"},
				InactiveBorderColor:        []string{"default"},
				OptionsTextColor:           []string{"blue"},
				SelectedLineFgColor:        []string{"bold"},
				CherryPickedCommitBgColor:  []string{"cyan"},
				CherryPickedCommitFgColor:  []string{"blue"},
				MarkedBaseCommitBgColor:    []string{"yellow"},
				MarkedBaseCommitFgColor:    []string{"blue"},
				UnstagedChangesColor:       []string{"red"},
				DefaultFgColor:             []string{"default"},
				DiffColors:                 DiffColorsConfig{Scheme: "coloredBackground"},
			},
			CommitLength:                        CommitLengthConfig{Show: true},
			SkipNoStagedFilesWarning:            false,
			ShowListFooter:                      true,
			ShowCommandLog:                      true,
			ShowBottomLine:                      true,
			ShowPanelJumps:                      true,
			ShowFileTree:                        true,
			ShowRootItemInFileTree:              true,
			FileTreeSortOrder:                   "mixed",
			FileTreeSortCaseSensitive:           true,
			ShowNumstatInFilesView:              false,
			SeparateStagedAndUnstagedFiles:      true,
			ShowRandomTip:                       true,
			ShowIcons:                           false,
			NerdFontsVersion:                    "",
			ShowFileIcons:                       true,
			CommitGraphStyle:                    "auto",
			CommitAuthorShortLength:             2,
			CommitAuthorLongLength:              17,
			CommitHashLength:                    8,
			ShowBranchCommitHash:                false,
			ShowDivergenceFromBaseBranch:        "none",
			CommandLogSize:                      8,
			SplitDiff:                           "auto",
			SkipRewordInEditorWarning:           false,
			SkipSwitchWorktreeOnCheckoutWarning: false,
			ScreenMode:                          "normal",
			Border:                              "rounded",
			AnimateExplosion:                    true,
			PortraitMode:                        "auto",
			PortraitModeAutoMaxWidth:            84,
			PortraitModeAutoMinHeight:           46,
			FilterMode:                          "substring",
			Spinner: SpinnerConfig{
				Frames: []string{"●∙∙", "∙●∙", "∙∙●", "∙●∙"},
				Rate:   180,
			},
			StatusPanelView:              "dashboard",
			SwitchToFilesAfterStashPop:   true,
			SwitchToFilesAfterStashApply: true,
			SwitchTabsWithPanelJumpKeys:  false,
		},
		Git: GitConfig{
			Commit: CommitConfig{
				SignOff:               false,
				AutoWrapCommitMessage: true,
				AutoWrapWidth:         72,
			},
			Merging: MergingConfig{
				ManualCommit:       false,
				Args:               "",
				SquashMergeMessage: "Squash merge {{selectedRef}} into {{currentBranch}}",
			},
			Log: LogConfig{
				Order:              "topo-order",
				ShowGraph:          "always",
				ShowWholeGraph:     false,
				WholeGraphBranches: "localAndUpstreams",
			},
			LocalBranchSortOrder:         "date",
			RemoteBranchSortOrder:        "date",
			SkipHookPrefixes:             []string{"WIP"},
			MainBranches:                 []string{"master", "main"},
			AutoFetch:                    true,
			AutoRefresh:                  true,
			AutoDetectExternalChanges:    true,
			AutoForwardBranches:          "onlyMainBranches",
			FetchAll:                     true,
			AutoStageResolvedConflicts:   true,
			BranchLogs:                   []BranchLogConfig{{}},
			AllBranchesLogs:              []BranchLogConfig{{}},
			IgnoreWhitespaceInDiffView:   false,
			DiffContextSize:              3,
			RenameSimilarityThreshold:    50,
			DisableForcePushing:          false,
			CommitPrefixes:               map[string][]CommitPrefixConfig(nil),
			BranchPrefix:                 "",
			ParseEmoji:                   false,
			TruncateCopiedCommitHashesTo: 12,
		},
		Worktree: WorktreeConfig{
			DefaultPath: "",
		},
		MultiRepo: MultiRepoConfig{
			MaxDepth: 2,
		},
		Refresher: RefresherConfig{
			RefreshInterval:             10,
			FetchInterval:               60,
			ExternalChangeCheckInterval: 2,
		},
		Update: UpdateConfig{
			Method: "prompt",
			Days:   1,
		},
		ConfirmOnQuit:                false,
		QuitOnTopLevelReturn:         false,
		OS:                           OSConfig{},
		DisableStartupPopups:         false,
		CustomCommands:               []CustomCommand(nil),
		Services:                     map[string]string(nil),
		NotARepository:               "prompt",
		PromptToReturnFromSubprocess: true,
		Keybinding: KeybindingConfig{
			Universal: KeybindingUniversalConfig{
				Quit:                              defaultKeybinding("q", "<ctrl+c>"),
				SuspendApp:                        defaultKeybinding("<ctrl+z>"),
				Return:                            defaultKeybinding("<esc>"),
				QuitWithoutChangingDirectory:      defaultKeybinding("Q"),
				TogglePanel:                       defaultKeybinding("<tab>"),
				PrevItem:                          defaultKeybinding("<up>", "k"),
				NextItem:                          defaultKeybinding("<down>", "j"),
				PrevPage:                          defaultKeybinding(","),
				NextPage:                          defaultKeybinding("."),
				ScrollLeft:                        defaultKeybinding("H"),
				ScrollRight:                       defaultKeybinding("L"),
				GotoTop:                           defaultKeybinding("<", "<home>"),
				GotoBottom:                        defaultKeybinding(">", "<end>"),
				ToggleRangeSelect:                 defaultKeybinding("v"),
				RangeSelectDown:                   defaultKeybinding("<shift+down>"),
				RangeSelectUp:                     defaultKeybinding("<shift+up>"),
				PrevBlock:                         defaultKeybinding("<left>", "h", "<backtab>"),
				NextBlock:                         defaultKeybinding("<right>", "l", "<tab>"),
				JumpToBlock:                       []Keybinding{defaultKeybinding("1"), defaultKeybinding("2"), defaultKeybinding("3"), defaultKeybinding("4"), defaultKeybinding("5")},
				FocusMainView:                     defaultKeybinding("0"),
				JumpToFile:                        defaultKeybinding("<ctrl+g>"),
				JumpBack:                          defaultKeybinding("<alt+left>", "<alt+b>"),
				JumpForward:                       defaultKeybinding("<alt+right>", "<alt+f>"),
				NextMatch:                         defaultKeybinding("n"),
				PrevMatch:                         defaultKeybinding("N"),
				StartSearch:                       defaultKeybinding("/"),
				MoveWordLeft:                      defaultKeybinding(platformKeyBinding(platform, map[string]string{"darwin": "<alt+left>"}, "<ctrl+left>")),
				MoveWordRight:                     defaultKeybinding(platformKeyBinding(platform, map[string]string{"darwin": "<alt+right>"}, "<ctrl+right>")),
				BackspaceWord:                     defaultKeybinding(platformKeyBinding(platform, map[string]string{"darwin": "<alt+backspace>"}, "<ctrl+backspace>")),
				ForwardDeleteWord:                 defaultKeybinding(platformKeyBinding(platform, map[string]string{"darwin": "<alt+delete>"}, "<ctrl+delete>")),
				OptionMenu:                        defaultKeybinding("?"),
				Select:                            defaultKeybinding("<space>"),
				GoInto:                            defaultKeybinding("<enter>"),
				Confirm:                           defaultKeybinding("<enter>"),
				ConfirmMenu:                       defaultKeybinding("<enter>"),
				ConfirmSuggestion:                 defaultKeybinding("<enter>"),
				ConfirmInEditor:                   defaultKeybinding(platformKeyBinding(platform, map[string]string{"darwin": "<meta+enter>"}, "<ctrl+enter>"), "<ctrl+s>"),
				Remove:                            defaultKeybinding("d"),
				New:                               defaultKeybinding("n"),
				NewWorktree:                       defaultKeybinding("w"),
				Edit:                              defaultKeybinding("e"),
				OpenFile:                          defaultKeybinding("o"),
				OpenRecentRepos:                   defaultKeybinding("<ctrl+r>"),
				ScrollUpMain:                      defaultKeybinding("<pgup>", "K", "<ctrl+u>"),
				ScrollDownMain:                    defaultKeybinding("<pgdown>", "J", "<ctrl+d>"),
				ExecuteShellCommand:               defaultKeybinding(":"),
				CreateRebaseOptionsMenu:           defaultKeybinding("m"),
				Push:                              defaultKeybinding("P"),
				Pull:                              defaultKeybinding("p"),
				Refresh:                           defaultKeybinding("R"),
				CreatePatchOptionsMenu:            defaultKeybinding("<ctrl+p>"),
				NextTab:                           defaultKeybinding("]"),
				PrevTab:                           defaultKeybinding("["),
				NextScreenMode:                    defaultKeybinding("+"),
				PrevScreenMode:                    defaultKeybinding("_"),
				CycleDiffRenderers:                defaultKeybinding("|"),
				CycleDiffRenderersReverse:         defaultKeybinding("\\"),
				Undo:                              defaultKeybinding("z"),
				Redo:                              defaultKeybinding("Z"),
				FilteringMenu:                     defaultKeybinding("<ctrl+s>"),
				DiffingMenu:                       defaultKeybinding("W", "<ctrl+e>"),
				CopyToClipboard:                   defaultKeybinding("<ctrl+o>"),
				SubmitEditorText:                  defaultKeybinding("<enter>"),
				ExtrasMenu:                        defaultKeybinding("@"),
				ToggleWhitespaceInDiffView:        defaultKeybinding("<ctrl+w>"),
				IncreaseContextInDiffView:         defaultKeybinding("}"),
				DecreaseContextInDiffView:         defaultKeybinding("{"),
				ToggleWholeFileInDiffView:         defaultKeybinding("&"),
				IncreaseRenameSimilarityThreshold: defaultKeybinding(")"),
				DecreaseRenameSimilarityThreshold: defaultKeybinding("("),
				OpenDiffTool:                      defaultKeybinding("<ctrl+t>"),
				EditConfig:                        defaultKeybinding("<alt+shift+c>"),
				ShowCommitMessage:                 defaultKeybinding("u"),
			},
			Status: KeybindingStatusConfig{
				CheckForUpdate:             defaultKeybinding("u"),
				RecentRepos:                defaultKeybinding("<enter>"),
				AllBranchesLogGraph:        defaultKeybinding("a"),
				AllBranchesLogGraphReverse: defaultKeybinding("A"),
			},
			Files: KeybindingFilesConfig{
				CommitChanges:            defaultKeybinding("c"),
				CommitChangesWithoutHook: defaultKeybinding("w"),
				AmendLastCommit:          defaultKeybinding("A"),
				CommitChangesWithEditor:  defaultKeybinding("C"),
				FindBaseCommitForFixup:   defaultKeybinding("<ctrl+f>"),
				IgnoreFile:               defaultKeybinding("i"),
				RefreshFiles:             defaultKeybinding("r"),
				StashAllChanges:          defaultKeybinding("s"),
				ViewStashOptions:         defaultKeybinding("S"),
				ToggleStagedAll:          defaultKeybinding("a"),
				ViewResetOptions:         defaultKeybinding("D"),
				Fetch:                    defaultKeybinding("f"),
				ToggleTreeView:           defaultKeybinding("`"),
				OpenMergeOptions:         defaultKeybinding("M"),
				OpenStatusFilter:         defaultKeybinding("<ctrl+b>"),
				ConfirmDiscard:           defaultKeybinding("x"),
				CopyFileInfoToClipboard:  defaultKeybinding("y"),
				CollapseAll:              defaultKeybinding("-"),
				ExpandAll:                defaultKeybinding("="),
			},
			Branches: KeybindingBranchesConfig{
				CopyPullRequestURL:       defaultKeybinding("<ctrl+y>"),
				CreatePullRequest:        defaultKeybinding("o"),
				ViewPullRequestOptions:   defaultKeybinding("O"),
				OpenPullRequestInBrowser: defaultKeybinding("G"),
				CheckoutBranchByName:     defaultKeybinding("c"),
				ForceCheckoutBranch:      defaultKeybinding("F"),
				CheckoutPreviousBranch:   defaultKeybinding("-"),
				RebaseBranch:             defaultKeybinding("r"),
				RenameBranch:             defaultKeybinding("R"),
				MergeIntoCurrentBranch:   defaultKeybinding("M"),
				MoveCommitsToNewBranch:   defaultKeybinding("N"),
				ViewGitFlowOptions:       defaultKeybinding("i"),
				FastForward:              defaultKeybinding("f"),
				CreateTag:                defaultKeybinding("T"),
				PushTag:                  defaultKeybinding("P"),
				SetUpstream:              defaultKeybinding("u"),
				FetchRemote:              defaultKeybinding("f"),
				AddForkRemote:            defaultKeybinding("F"),
				SortOrder:                defaultKeybinding("s"),
				ToggleShowInGraph:        defaultKeybinding("e"),
			},
			Commits: KeybindingCommitsConfig{
				SquashDown:                     defaultKeybinding("s"),
				RenameCommit:                   defaultKeybinding("r"),
				RenameCommitWithEditor:         defaultKeybinding("R"),
				ViewResetOptions:               defaultKeybinding("g"),
				MarkCommitAsFixup:              defaultKeybinding("f"),
				SetFixupMessage:                defaultKeybinding("c"),
				CreateFixupCommit:              defaultKeybinding("F"),
				SquashAboveCommits:             defaultKeybinding("S"),
				MoveDownCommit:                 defaultKeybinding("<ctrl+j>", "<alt-down>"),
				MoveUpCommit:                   defaultKeybinding("<ctrl+k>", "<alt-up>"),
				AmendToCommit:                  defaultKeybinding("A"),
				ResetCommitAuthor:              defaultKeybinding("a"),
				PickCommit:                     defaultKeybinding("p"),
				RevertCommit:                   defaultKeybinding("t"),
				CherryPickCopy:                 defaultKeybinding("C"),
				PasteCommits:                   defaultKeybinding("V"),
				MarkCommitAsBaseForRebase:      defaultKeybinding("B"),
				CreateTag:                      defaultKeybinding("T"),
				CheckoutCommit:                 defaultKeybinding("<space>"),
				ResetCherryPick:                defaultKeybinding("<ctrl+r>"),
				CopyCommitAttributeToClipboard: defaultKeybinding("y"),
				OpenLogMenu:                    defaultKeybinding("<ctrl+l>"),
				OpenInBrowser:                  defaultKeybinding("o"),
				OpenPullRequestInBrowser:       defaultKeybinding("G"),
				ViewBisectOptions:              defaultKeybinding("b"),
				StartInteractiveRebase:         defaultKeybinding("i"),
				SelectCommitsOfCurrentBranch:   defaultKeybinding("*"),
			},
			AmendAttribute: KeybindingAmendAttributeConfig{
				ResetAuthor: defaultKeybinding("a"),
				SetAuthor:   defaultKeybinding("A"),
				AddCoAuthor: defaultKeybinding("c"),
			},
			Stash: KeybindingStashConfig{
				PopStash:    defaultKeybinding("g"),
				RenameStash: defaultKeybinding("r"),
			},
			CommitFiles: KeybindingCommitFilesConfig{
				CheckoutCommitFile: defaultKeybinding("c"),
			},
			Main: KeybindingMainConfig{
				PrevHunk:             defaultKeybinding("<left>", "h"),
				NextHunk:             defaultKeybinding("<right>", "l"),
				PrevFile:             defaultKeybinding("N"),
				NextFile:             defaultKeybinding("n"),
				ToggleSelectHunk:     defaultKeybinding("a"),
				PickBothHunks:        defaultKeybinding("b"),
				EditSelectHunk:       defaultKeybinding("E"),
				ShowOriginOfLine:     defaultKeybinding("<enter>"),
				FindMatchingDiffLine: defaultKeybinding("M"),
			},
			Submodules: KeybindingSubmodulesConfig{
				Init:     defaultKeybinding("i"),
				Update:   defaultKeybinding("u"),
				BulkMenu: defaultKeybinding("b"),
			},
			Repos: KeybindingReposConfig{
				HalfPageUp:       defaultKeybinding("<ctrl+u>"),
				HalfPageDown:     defaultKeybinding("<ctrl+d>"),
				FetchAll:         defaultKeybinding("f"),
				PullAll:          defaultKeybinding("F"),
				ToggleOnlyBehind: defaultKeybinding("<ctrl+b>"),
			},
			CommitMessage: KeybindingCommitMessageConfig{
				CommitMenu: defaultKeybinding("<ctrl+o>"),
			},
		},
	}
}

func platformKeyBinding(platform string, bindingByPlatform map[string]string, fallback string) string {
	if binding, ok := bindingByPlatform[platform]; ok {
		return binding
	}
	return fallback
}
