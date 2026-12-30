package app

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/integrii/flaggy"
	"github.com/jesseduffield/lazygit/pkg/app/daemon"
	appTypes "github.com/jesseduffield/lazygit/pkg/app/types"
	"github.com/jesseduffield/lazygit/pkg/cleanup"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/env"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/integration/components"
	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
	"github.com/jesseduffield/lazygit/pkg/ipc"
	"github.com/jesseduffield/lazygit/pkg/logs/tail"
	"github.com/jesseduffield/lazygit/pkg/updates"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
	"gopkg.in/yaml.v3"
)

type cliArgs struct {
	RepoPath           string
	FilterPath         string
	LineRange          string
	GitArg             string
	UseConfigDir       string
	WorkTree           string
	GitDir             string
	CustomConfigFile   string
	BaseConfigFile     string
	OverrideConfigFile string
	ScreenMode         string
	Blame              string
	Listen             string
	Server             string
	PrintVersionInfo   bool
	Debug              bool
	TailLogs           bool
	Profile            bool
	PrintDefaultConfig bool
	PrintConfigDir     bool
}

type BuildInfo struct {
	Commit      string
	Date        string
	Version     string
	BuildSource string
}

func Start(buildInfo *BuildInfo, integrationTest integrationTypes.IntegrationTest) {
	defer waitForKeyOnPanic()

	cliArgs := parseCliArgsAndEnvVars()

	// disable deadlock reporting if we're not running in debug mode, or if
	// we're debugging an integration test. In this latter case, stopping at
	// breakpoints and stepping through code can easily take more than 30s.
	// This must happen before lazygit starts any goroutine, because the deadlock
	// package reads it without synchronization whenever a mutex is locked.
	deadlock.Opts.Disable = !cliArgs.Debug || os.Getenv(components.WAIT_FOR_DEBUGGER_ENV_VAR) != ""

	// The program that runs lazygit with --server reads its exit code and
	// stderr. Waiting for a key would only hold it up, for example before it
	// starts a new lazygit because none listens at the socket.
	if cliArgs.Server != "" {
		os.Unsetenv(pauseOnErrorEnvVar)
	}

	// The commit that last changed the line may not be in the filtered list
	if cliArgs.Blame != "" && cliArgs.FilterPath != "" {
		fatal("--blame and --filter can't be used together")
	}

	if cliArgs.LineRange != "" && cliArgs.FilterPath == "" {
		fatal("--line-range needs --filter")
	}

	if cliArgs.Server != "" {
		sendRequestToServer(cliArgs)
	}

	goBuildInfo, _ := debug.ReadBuildInfo()
	mergeBuildInfo(buildInfo, goBuildInfo)

	if cliArgs.CustomConfigFile != "" {
		os.Setenv("LG_CONFIG_FILE", cliArgs.CustomConfigFile)
	}

	appendToConfigFileList("LG_BASE_CONFIG_FILE", cliArgs.BaseConfigFile)
	appendToConfigFileList("LG_OVERRIDE_CONFIG_FILE", cliArgs.OverrideConfigFile)

	if cliArgs.UseConfigDir != "" {
		os.Setenv("CONFIG_DIR", cliArgs.UseConfigDir)
	}

	// Before we change the directory below
	if err := makeConfigFilePathsAbsolute("LG_CONFIG_FILE", "LG_BASE_CONFIG_FILE", "LG_OVERRIDE_CONFIG_FILE"); err != nil {
		fatal(err)
	}
	if err := makeConfigDirAbsolute(); err != nil {
		fatal(err)
	}

	// Like the path of --blame, the path is relative to the directory that
	// lazygit was started in
	listenPath := ""
	if cliArgs.Listen != "" {
		var err error
		if listenPath, err = filepath.Abs(cliArgs.Listen); err != nil {
			fatal(err)
		}
	}

	// The path is relative to the directory that lazygit was started in, so
	// read it before changing to another one
	blamePath, blameLine := "", 0
	if cliArgs.Blame != "" {
		var err error
		blamePath, blameLine, err = parseBlameArg(cliArgs.Blame)
		if err != nil {
			fatal(err)
		}
	}

	focusStateFile, err := takeFocusStateFilePath()
	if err != nil {
		fatal(err)
	}

	if cliArgs.RepoPath != "" {
		if cliArgs.WorkTree != "" || cliArgs.GitDir != "" {
			fatal("--path option is incompatible with the --work-tree and --git-dir options")
		}

		absRepoPath, err := filepath.Abs(cliArgs.RepoPath)
		if err != nil {
			fatal(err)
		}

		if isRepo, err := isDirectoryAGitRepository(absRepoPath); err != nil || !isRepo {
			fatal(absRepoPath + " is not a valid git repository.")
		}

		cliArgs.GitDir = filepath.Join(absRepoPath, ".git")
		err = os.Chdir(absRepoPath)
		if err != nil {
			fatalf("Failed to change directory to %s: %v", absRepoPath, err)
		}
	} else if cliArgs.WorkTree != "" {
		env.SetWorkTreeEnv(cliArgs.WorkTree)

		if err := os.Chdir(cliArgs.WorkTree); err != nil {
			fatalf("Failed to change directory to %s: %v", cliArgs.WorkTree, err)
		}
	}

	// With --path or --work-tree, lazygit has changed to that directory
	// already, and a relative path is relative to it
	filterPath := absFilterPath(cliArgs.FilterPath)
	filterLines, err := parseLineRangeArg(cliArgs.LineRange, filterPath)
	if err != nil {
		fatal(err)
	}

	// Open the repo that the file of --blame or the path of --filter is in,
	// unless the user named one
	targetPath := cmp.Or(blamePath, filterPath)
	if targetPath != "" && cliArgs.RepoPath == "" && cliArgs.WorkTree == "" && cliArgs.GitDir == "" {
		// The path of --filter may be a directory, or a file that doesn't exist
		// any more, in a directory that may be gone too
		dir := utils.NearestExistingDir(targetPath)
		if err := os.Chdir(dir); err != nil {
			fatalf("Failed to change directory to %s: %v", dir, err)
		}
	}

	if cliArgs.GitDir != "" {
		env.SetGitDirEnv(cliArgs.GitDir)
	}

	// The log file lives in the config dir, so this must come after setting the
	// CONFIG_DIR env var above.
	logger := NewLogger(cliArgs.Debug)

	if daemon.InDaemonMode() {
		daemon.Handle(logger)
		return
	}

	if cliArgs.PrintVersionInfo {
		gitVersion := getGitVersionInfo()
		fmt.Printf("commit=%s, build date=%s, build source=%s, version=%s, os=%s, arch=%s, git version=%s\n", buildInfo.Commit, buildInfo.Date, buildInfo.BuildSource, buildInfo.Version, runtime.GOOS, runtime.GOARCH, gitVersion)
		exit(0)
	}

	if cliArgs.PrintDefaultConfig {
		var buf bytes.Buffer
		encoder := yaml.NewEncoder(&buf)
		err := encoder.Encode(config.GetDefaultConfigForPlatform(config.KeybindingPlatform()))
		if err != nil {
			fatal(err.Error())
		}
		fmt.Printf("%s\n", buf.String())
		exit(0)
	}

	if cliArgs.PrintConfigDir {
		fmt.Printf("%s\n", config.ConfigDir())
		exit(0)
	}

	if cliArgs.TailLogs {
		logPath, err := config.LogPath()
		if err != nil {
			fatal(err.Error())
		}

		tail.TailLogs(logPath)
		exit(0)
	}

	cleanup.HandleTerminationSignals()

	tempDirBase := getTempDirBase()
	tempDir, err := os.MkdirTemp(tempDirBase, "lazygit-*")
	if err != nil {
		if os.IsPermission(err) {
			fatalf("Your temp directory (%s) is not writeable. Try if rebooting your machine fixes this.", tempDirBase)
		}

		fatal(err.Error())
	}
	defer os.RemoveAll(tempDir)
	cleanup.OnTermination(func() { _ = os.RemoveAll(tempDir) })

	appConfig, err := config.NewAppConfig("lazygit", buildInfo.Version, buildInfo.Commit, buildInfo.Date, buildInfo.BuildSource, cliArgs.Debug, tempDir)
	if err != nil {
		fatal(err.Error())
	}

	if integrationTest != nil {
		integrationTest.SetupConfig(appConfig)

		// Preserve the changes that the test setup just made to the config, so
		// they don't get lost when we reload the config while running the test
		// (which happens when switching between repos, going in and out of
		// submodules, etc).
		appConfig.SaveGlobalUserConfig()
	}

	common, err := NewCommon(appConfig, logger)
	if err != nil {
		fatal(err)
	}

	if cliArgs.Profile {
		go utils.Safe(func() {
			if err := http.ListenAndServe("localhost:6060", nil); err != nil {
				log.Fatal(err)
			}
		})
	}

	parsedGitArg := parseGitArg(cliArgs.GitArg)

	Run(appConfig, common, appTypes.NewStartArgs(
		filterPath, filterLines, parsedGitArg, cliArgs.ScreenMode, blamePath, blameLine, listenPath,
		focusStateFile, integrationTest))
}

// The exit code of --server if no lazygit listens at its socket. Go exits with
// 2 after a panic.
const exitCodeNoLazygitListening = 3

// sendRequestToServer sends the request that the command line asks for to the
// lazygit that listens at the socket of the --server option, and quits. The
// request is the one of --blame or of --filter, together with --line-range if
// it is given. It quits with exit code 0 if
// that lazygit accepted the request, and with exitCodeNoLazygitListening if no
// lazygit listens there. Otherwise, it prints why on stderr, for example
// because that lazygit has a popup open, or didn't take the request in time,
// and quits with exit code 1.
func sendRequestToServer(cliArgs *cliArgs) {
	var request ipc.Request
	switch {
	case cliArgs.Blame != "":
		path, line, err := parseBlameArg(cliArgs.Blame)
		if err != nil {
			fatal(err)
		}
		request.Blame = &ipc.BlameRequest{Path: path, Line: line}
	case cliArgs.FilterPath != "":
		path := absFilterPath(cliArgs.FilterPath)
		lines, err := parseLineRangeArg(cliArgs.LineRange, path)
		if err != nil {
			fatal(err)
		}
		request.Filter = &ipc.FilterRequest{Path: path}
		if lines != nil {
			request.Filter.Lines = &ipc.LineRange{Start: lines.Start, End: lines.End}
		}
	default:
		fatal("--server needs --blame or --filter")
	}

	if err := ipc.Send(cliArgs.Server, request); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, ipc.ErrNotListening) {
			exit(exitCodeNoLazygitListening)
		}
		exit(1)
	}
	exit(0)
}

// parseBlameArg splits the value of the --blame option, <path>:<line>, into the
// absolute path of the file and the line number. Like the filter path, the
// path is relative to the directory that lazygit was started in, and symlinks
// in its directory are resolved now (see absFilterPath).
func parseBlameArg(arg string) (string, int, error) {
	colon := strings.LastIndex(arg, ":")
	if colon <= 0 {
		return "", 0, fmt.Errorf("--blame expects <path>:<line>, got %q", arg)
	}
	line, err := strconv.Atoi(arg[colon+1:])
	if err != nil || line < 1 {
		return "", 0, fmt.Errorf("--blame expects <path>:<line>, got %q", arg)
	}

	path, err := filepath.Abs(arg[:colon])
	if err != nil {
		return "", 0, err
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		path = filepath.Join(dir, filepath.Base(path))
	}
	return path, line, nil
}

// parseLineRangeArg parses the value of the --line-range option,
// <start>,<end>, for the absolute path of the --filter option. It returns nil
// if the value is empty.
func parseLineRangeArg(arg string, filterPath string) (*models.LineRange, error) {
	if arg == "" {
		return nil, nil
	}

	// The lines are lines of the file in the working tree
	info, err := os.Stat(filterPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("--line-range needs --filter to name a file, but %s doesn't exist", filterPath)
	}
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("--line-range needs --filter to name a file, but %s is a directory", filterPath)
	}

	startArg, endArg, found := strings.Cut(arg, ",")
	start, startErr := strconv.Atoi(startArg)
	end, endErr := strconv.Atoi(endArg)
	if !found || startErr != nil || endErr != nil || start < 1 || end < start {
		return nil, fmt.Errorf("--line-range expects <start>,<end>, got %q", arg)
	}
	return &models.LineRange{Start: start, End: end}, nil
}

// The filter path is relative to the directory that lazygit was started in,
// but lazygit changes to the root of the worktree before it uses the path.
// Make the path absolute so that it keeps pointing at the same file. Resolve
// symlinks in the directory now, because git reports the worktree path with
// symlinks resolved, and they can't be resolved later if the file doesn't
// exist any more.
func absFilterPath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}

	dir, err := os.Getwd()
	if err != nil {
		return path
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}

	return filepath.Join(dir, path)
}

func parseCliArgsAndEnvVars() *cliArgs {
	flaggy.DefaultParser.ShowVersionWithVersionFlag = false

	repoPath := ""
	flaggy.String(&repoPath, "p", "path", "Path of git repo. (equivalent to --work-tree=<path> --git-dir=<path>/.git/)")

	filterPath := ""
	flaggy.String(&filterPath, "f", "filter", "Path to filter on in `git log -- <path>`. When in filter mode, the commits, reflog, and stash are filtered based on the given path, and some operations are restricted. Opens the repo that the path is in, unless another option names one.")

	lineRange := ""
	flaggy.String(&lineRange, "", "line-range", "Log only the commits that change a range of lines of the file of --filter, given as <start>,<end>, as `git log -L` does. The lines are lines of the file in the working tree.")

	blame := ""
	flaggy.String(&blame, "b", "blame", "Show the commit that last changed a line of a file, given as <path>:<line>, with the line selected in its diff. Changes to the file that aren't staged don't count. Opens the repo that the file is in, unless another option names one.")

	listen := ""
	flaggy.String(&listen, "", "listen", "Listen for requests from other lazygit processes at the Unix domain socket at this path. See --server.")

	server := ""
	flaggy.String(&server, "", "server", "Don't start the UI, but send a request to the lazygit that runs with --listen at the Unix domain socket at this path. Currently supported for --blame and --filter (with --line-range, if given).")

	gitArg := ""
	flaggy.AddPositionalValue(&gitArg, "git-arg", 1, false, "Panel to focus upon opening lazygit. Accepted values (based on git terminology): status, branch, log, stash. Ignored if --filter arg is passed.")

	printVersionInfo := false
	flaggy.Bool(&printVersionInfo, "v", "version", "Print the current version")

	debug := false
	flaggy.Bool(&debug, "d", "debug", "Run in debug mode with logging (see --logs flag below). Use the LOG_LEVEL env var to set the log level (debug/info/warn/error)")

	tailLogs := false
	flaggy.Bool(&tailLogs, "l", "logs", "Tail lazygit logs (intended to be used when `lazygit --debug` is called in a separate terminal tab)")

	profile := false
	flaggy.Bool(&profile, "", "profile", "Start the profiler and serve it on http port 6060. See CONTRIBUTING.md for more info.")

	printDefaultConfig := false
	flaggy.Bool(&printDefaultConfig, "c", "config", "Print the default config")

	printConfigDir := false
	flaggy.Bool(&printConfigDir, "cd", "print-config-dir", "Print the config directory")

	useConfigDir := ""
	flaggy.String(&useConfigDir, "ucd", "use-config-dir", "override default config directory with provided directory")

	workTree := os.Getenv("GIT_WORK_TREE")
	flaggy.String(&workTree, "w", "work-tree", "equivalent of the --work-tree git argument")

	gitDir := os.Getenv("GIT_DIR")
	flaggy.String(&gitDir, "g", "git-dir", "equivalent of the --git-dir git argument")

	customConfigFile := ""
	flaggy.String(&customConfigFile, "ucf", "use-config-file", "Comma separated list to custom config file(s)")

	baseConfigFile := ""
	flaggy.String(&baseConfigFile, "", "base-config-file", "Comma separated list of config files that the user's config files can override (for editor integrations)")

	overrideConfigFile := ""
	flaggy.String(&overrideConfigFile, "", "override-config-file", "Comma separated list of config files that override all other config files (for editor integrations)")

	screenMode := ""
	flaggy.String(&screenMode, "sm", "screen-mode", "The initial screen-mode, which determines the size of the focused panel. Valid options: 'normal' (default), 'half', 'full'")

	flaggy.Parse()

	if os.Getenv("DEBUG") == "TRUE" {
		debug = true
	}

	return &cliArgs{
		RepoPath:           repoPath,
		FilterPath:         filterPath,
		LineRange:          lineRange,
		GitArg:             gitArg,
		PrintVersionInfo:   printVersionInfo,
		Debug:              debug,
		TailLogs:           tailLogs,
		Profile:            profile,
		PrintDefaultConfig: printDefaultConfig,
		PrintConfigDir:     printConfigDir,
		UseConfigDir:       useConfigDir,
		WorkTree:           workTree,
		GitDir:             gitDir,
		CustomConfigFile:   customConfigFile,
		BaseConfigFile:     baseConfigFile,
		OverrideConfigFile: overrideConfigFile,
		ScreenMode:         screenMode,
		Blame:              blame,
		Listen:             listen,
		Server:             server,
	}
}

// Adds a comma separated list of config files to the end of the list in the
// given environment variable. This way, an editor can set the variable for all
// its terminals, and still pass more files to a lazygit that it starts itself.
func appendToConfigFileList(envVarName string, configFiles string) {
	if configFiles == "" {
		return
	}

	if existing := os.Getenv(envVarName); existing != "" {
		configFiles = existing + "," + configFiles
	}
	os.Setenv(envVarName, configFiles)
}

// Makes the paths in the comma separated lists of config files in the given
// environment variables absolute. Relative paths are relative to the directory
// that lazygit was started in. Lazygit changes the directory when it is started
// with --path or --work-tree, and when it switches repos. The lazygit processes
// that it starts also inherit the environment variables.
func makeConfigFilePathsAbsolute(envVarNames ...string) error {
	for _, envVarName := range envVarNames {
		value := os.Getenv(envVarName)
		if value == "" {
			continue
		}

		paths := strings.Split(value, ",")
		for i, path := range paths {
			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			paths[i] = absPath
		}
		os.Setenv(envVarName, strings.Join(paths, ","))
	}

	return nil
}

// Makes the path in the CONFIG_DIR environment variable absolute, for the same
// reasons as in makeConfigFilePathsAbsolute.
func makeConfigDirAbsolute() error {
	configDir := os.Getenv("CONFIG_DIR")
	if configDir == "" {
		return nil
	}

	absConfigDir, err := filepath.Abs(configDir)
	if err != nil {
		return err
	}
	os.Setenv("CONFIG_DIR", absConfigDir)
	return nil
}

// The environment variable in which an editor integration names the file that
// lazygit writes the focus state of its terminal to
const focusStateFileEnvVar = "LAZYGIT_FOCUS_STATE_FILE"

// Returns the path in the LAZYGIT_FOCUS_STATE_FILE environment variable, made
// absolute for the same reasons as in makeConfigFilePathsAbsolute, or an empty
// string if the variable isn't set. It removes the variable, so that the
// programs that lazygit runs don't inherit it. Otherwise, a lazygit that the
// user starts in lazygit's terminal, for example from a shell that a custom
// command opens, would write to the same file.
func takeFocusStateFilePath() (string, error) {
	path := os.Getenv(focusStateFileEnvVar)
	_ = os.Unsetenv(focusStateFileEnvVar)
	if path == "" {
		return "", nil
	}

	return filepath.Abs(path)
}

func parseGitArg(gitArg string) appTypes.GitArg {
	typedArg := appTypes.GitArg(gitArg)

	// using switch so that linter catches when a new git arg value is defined but not handled here
	switch typedArg {
	case appTypes.GitArgNone, appTypes.GitArgStatus, appTypes.GitArgBranch, appTypes.GitArgLog, appTypes.GitArgStash:
		return typedArg
	}

	permittedValues := []string{
		string(appTypes.GitArgStatus),
		string(appTypes.GitArgBranch),
		string(appTypes.GitArgLog),
		string(appTypes.GitArgStash),
	}

	fatalf("Invalid git arg value: '%s'. Must be one of the following values: %s. e.g. 'lazygit status'. See 'lazygit --help'.",
		gitArg,
		strings.Join(permittedValues, ", "),
	)

	panic("unreachable")
}

// the buildInfo struct we get passed in is based on what's baked into the lazygit
// binary via the LDFLAGS argument. Some lazygit distributions will make use of these
// arguments and some will not. Go recently started baking in build info
// into the binary by default e.g. the git commit hash. So in this function
// we merge the two together, giving priority to the stuff set by LDFLAGS.
// Note: this mutates the argument passed in
func mergeBuildInfo(buildInfo *BuildInfo, goBuildInfo *debug.BuildInfo) {
	// if the version has already been set by build flags then we'll honour that.
	// chances are it's something like v0.31.0 which is more informative than a
	// commit hash.
	if buildInfo.Version != "" {
		return
	}

	buildInfo.Version = "unversioned"

	if goBuildInfo == nil {
		return
	}

	revision, ok := lo.Find(goBuildInfo.Settings, func(setting debug.BuildSetting) bool {
		return setting.Key == "vcs.revision"
	})
	if ok {
		// Built from a git checkout
		buildInfo.Commit = revision.Value
		buildInfo.Version = devBuildVersion(goBuildInfo.Main.Version, revision.Value)
	} else if _, err := types.ParseVersionNumber(goBuildInfo.Main.Version); err == nil {
		// Built with `go install github.com/jesseduffield/lazygit@<version>`.
		// Go doesn't record any VCS information in this case, but it does
		// record the version of the module.
		buildInfo.Version = strings.TrimPrefix(goBuildInfo.Main.Version, "v")
		buildInfo.BuildSource = updates.BuildSourceGoInstall
	} else if rev, err := module.PseudoVersionRev(goBuildInfo.Main.Version); err == nil {
		// Built with `go install github.com/jesseduffield/lazygit@<branch>`.
		// The module version is a pseudo-version, which contains the commit
		// and the release that it is based on.
		buildInfo.Commit = rev
		buildInfo.Version = devBuildVersion(goBuildInfo.Main.Version, rev)
	}

	// if version hasn't been set we assume that neither has the date
	time, ok := lo.Find(goBuildInfo.Settings, func(setting debug.BuildSetting) bool {
		return setting.Key == "vcs.time"
	})
	if ok {
		buildInfo.Date = time.Value
	}
}

// devBuildVersion returns the version that we show for a build that isn't a
// release: the release that it is based on, and the commit, e.g.
// "v0.66.3+d0d00783", plus "-dirty" if it has uncommitted changes.
// moduleVersion is the version that Go recorded for the main module: a
// pseudo-version, or the tag of the commit, followed by "+dirty" if there were
// uncommitted changes.
func devBuildVersion(moduleVersion string, commit string) string {
	moduleVersion, buildMetadata, _ := strings.Cut(moduleVersion, "+")
	version := utils.ShortHash(commit)
	if base := releaseBaseVersion(moduleVersion); base != "" {
		version = base + "+" + version
	}
	if buildMetadata == "dirty" {
		version += "-dirty"
	}
	return version
}

// releaseBaseVersion returns the release that a module version is, or is based
// on, or "" if there is none
func releaseBaseVersion(moduleVersion string) string {
	if module.IsPseudoVersion(moduleVersion) {
		base, _ := module.PseudoVersionBase(moduleVersion)
		return base
	}
	if semver.IsValid(moduleVersion) {
		return moduleVersion
	}
	return ""
}

func getGitVersionInfo() string {
	cmd := exec.Command("git", "--version")
	stdout, _ := cmd.Output()
	gitVersion := strings.Trim(strings.TrimPrefix(string(stdout), "git version "), " \r\n")
	return gitVersion
}

func getTempDirBase() string {
	tempDir := os.TempDir()

	user, err := user.Current()
	if err != nil || user.Uid == "" {
		return tempDir
	}

	tmpDirBase := filepath.Join(tempDir, "lazygit-"+user.Uid)
	if err := os.MkdirAll(tmpDirBase, 0o700); err != nil {
		return tempDir
	}

	return tmpDirBase
}
