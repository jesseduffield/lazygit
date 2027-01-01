package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/adrg/xdg"
	"github.com/jesseduffield/generics/orderedset"
	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/yaml_utils"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"
)

// AppConfig contains the base configuration fields required for lazygit.
type AppConfig struct {
	debug                  bool   `long:"debug" env:"DEBUG" default:"false"`
	version                string `long:"version" env:"VERSION" default:"unversioned"`
	buildDate              string `long:"build-date" env:"BUILD_DATE"`
	name                   string `long:"name" env:"NAME" default:"lazygit"`
	buildSource            string `long:"build-source" env:"BUILD_SOURCE" default:""`
	userConfig             *UserConfig
	baseConfigFiles        []*ConfigFile
	globalUserConfigFiles  []*ConfigFile
	userConfigFiles        []*ConfigFile
	overrideConfigFiles    []*ConfigFile
	userConfigDir          string
	tempDir                string
	appStatePath           string
	githubPullRequestCache *githubPullRequestCache
}

type AppConfigurer interface {
	GetDebug() bool

	// build info
	GetVersion() string
	GetName() string
	GetBuildSource() string

	GetUserConfig() *UserConfig
	GetUserConfigPaths() []string
	GetIgnoredUserConfigPaths() []string
	GetUserConfigDir() string
	ReloadUserConfigForRepo(repoConfigFiles []*ConfigFile) error
	ReloadChangedUserConfigFiles() (error, bool)
	GetTempDir() string

	ReadAppState() (*AppState, error)
	UpdateAppState(update func(state *AppState)) error
	GetCachedGithubPullRequests(repoPath string) ([]CachedPullRequest, error)
	SaveCachedGithubPullRequests(repoPath string, pullRequests []CachedPullRequest) error
}

type ConfigFilePolicy int

const (
	ConfigFilePolicyCreateIfMissing ConfigFilePolicy = iota
	ConfigFilePolicyErrorIfMissing
	ConfigFilePolicySkipIfMissing
)

type ConfigFile struct {
	Path   string
	Policy ConfigFilePolicy

	// If set, it is called each time the file is about to be loaded (but not if
	// it doesn't exist), and the file is not loaded if it returns true.
	ShouldIgnore func(path string) bool

	modDate time.Time
	exists  bool
	ignored bool
}

// NewAppConfig makes a new app config
func NewAppConfig(
	name string,
	version,
	commit,
	date string,
	buildSource string,
	debuggingFlag bool,
	tempDir string,
) (*AppConfig, error) {
	configDir, err := findOrCreateConfigDir()
	if err != nil && !os.IsPermission(err) {
		return nil, err
	}

	// Load user defined config files
	configFiles := configFilesFromEnv("LG_CONFIG_FILE")
	if len(configFiles) == 0 {
		// Load default config files
		path := filepath.Join(configDir, ConfigFilename)
		configFile := &ConfigFile{Path: path, Policy: ConfigFilePolicyCreateIfMissing}
		configFiles = []*ConfigFile{configFile}
	}

	appConfig := &AppConfig{
		name:                  name,
		version:               version,
		buildDate:             date,
		debug:                 debuggingFlag,
		buildSource:           buildSource,
		baseConfigFiles:       configFilesFromEnv("LG_BASE_CONFIG_FILE"),
		globalUserConfigFiles: configFiles,
		userConfigFiles:       configFiles,
		overrideConfigFiles:   configFilesFromEnv("LG_OVERRIDE_CONFIG_FILE"),
		userConfigDir:         configDir,
		tempDir:               tempDir,
	}

	appConfig.userConfig, err = loadUserConfigWithDefaults(appConfig.configFilesToLoad(configFiles), false)
	if err != nil {
		return nil, err
	}

	appConfig.appStatePath, err = appStateFilePath()
	if err != nil {
		return nil, err
	}
	appConfig.githubPullRequestCache = loadGithubPullRequestCache()

	return appConfig, nil
}

// The config files in the comma separated list of paths in the given
// environment variable
func configFilesFromEnv(name string) []*ConfigFile {
	value := os.Getenv(name)
	if value == "" {
		return nil
	}

	return lo.Map(strings.Split(value, ","), func(path string, _ int) *ConfigFile {
		return &ConfigFile{Path: path, Policy: ConfigFilePolicyErrorIfMissing}
	})
}

func ConfigDir() string {
	_, filePath := findConfigFile(ConfigFilename)

	return filepath.Dir(filePath)
}

func findOrCreateConfigDir() (string, error) {
	folder := ConfigDir()
	return folder, os.MkdirAll(folder, 0o755)
}

// KeybindingPlatform returns the platform whose default keybindings should be
// used. Normally this is the OS we're running on, but it can be overridden with
// the LAZYGIT_KEYBINDING_PLATFORM environment variable; this is useful e.g. when
// running lazygit in a Linux container that you access over ssh from a Mac, and
// you'd rather use the Mac keybindings. An unrecognized value falls back to the
// real OS, which gives meaningful bindings, rather than to the (arbitrary)
// non-darwin defaults.
func KeybindingPlatform() string {
	platform := os.Getenv("LAZYGIT_KEYBINDING_PLATFORM")
	if lo.Contains([]string{"darwin", "linux", "windows"}, platform) {
		return platform
	}
	return runtime.GOOS
}

func loadUserConfigWithDefaults(configFiles []*ConfigFile, isGuiInitialized bool) (*UserConfig, error) {
	return loadUserConfig(configFiles, GetDefaultConfigForPlatform(KeybindingPlatform()), isGuiInitialized)
}

func loadUserConfig(configFiles []*ConfigFile, base *UserConfig, isGuiInitialized bool) (*UserConfig, error) {
	for _, configFile := range configFiles {
		path := configFile.Path
		statInfo, err := os.Stat(path)
		if err == nil {
			configFile.exists = true
			configFile.modDate = statInfo.ModTime()
		} else {
			if !os.IsNotExist(err) {
				return nil, err
			}

			switch configFile.Policy {
			case ConfigFilePolicyErrorIfMissing:
				return nil, err

			case ConfigFilePolicySkipIfMissing:
				configFile.exists = false
				configFile.ignored = false
				continue

			case ConfigFilePolicyCreateIfMissing:
				file, err := os.Create(path)
				if err != nil {
					if os.IsPermission(err) {
						// apparently when people have read-only permissions they prefer us to fail silently
						continue
					}
					return nil, err
				}
				file.Close()

				configFile.exists = true
				statInfo, err := os.Stat(configFile.Path)
				if err != nil {
					return nil, err
				}
				configFile.modDate = statInfo.ModTime()
			}
		}

		configFile.ignored = configFile.ShouldIgnore != nil && configFile.ShouldIgnore(path)
		if configFile.ignored {
			continue
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		content, err = migrateUserConfig(path, content, isGuiInitialized)
		if err != nil {
			return nil, err
		}

		existingCustomCommands := base.CustomCommands

		if err := yaml.Unmarshal(content, base); err != nil {
			return nil, fmt.Errorf("The config at `%s` couldn't be parsed, please inspect it before opening up an issue.\n%w", path, err)
		}

		base.CustomCommands = append(base.CustomCommands, existingCustomCommands...)

		if err := base.Validate(); err != nil {
			return nil, fmt.Errorf("The config at `%s` has a validation error.\n%w", path, err)
		}
	}

	return base, nil
}

type ChangesSet = orderedset.OrderedSet[string]

func NewChangesSet() *ChangesSet {
	return orderedset.New[string]()
}

// Do any backward-compatibility migrations of things that have changed in the
// config over time; examples are renaming a key to a better name, moving a key
// from one container to another, or changing the type of a key (e.g. from bool
// to an enum).
func migrateUserConfig(path string, content []byte, isGuiInitialized bool) ([]byte, error) {
	changes := NewChangesSet()

	changedContent, didChange, err := computeMigratedConfig(path, content, changes)
	if err != nil {
		return nil, err
	}

	// Nothing to do if config didn't change
	if !didChange {
		return content, nil
	}

	changesText := "The following changes were made:\n\n"
	changesText += strings.Join(lo.Map(changes.ToSliceFromOldest(), func(change string, _ int) string {
		return fmt.Sprintf("- %s\n", change)
	}), "")

	// Write config back
	if !isGuiInitialized {
		fmt.Printf("The user config file %s must be migrated. Attempting to do this automatically.\n", path)
		fmt.Println(changesText)
	}
	if err := os.WriteFile(path, changedContent, 0o644); err != nil {
		errorMsg := fmt.Sprintf("While attempting to write back migrated user config to %s, an error occurred: %s", path, err)
		if isGuiInitialized {
			errorMsg += "\n\n" + changesText
		}
		return nil, errors.New(errorMsg)
	}
	if !isGuiInitialized {
		fmt.Printf("Config file saved successfully to %s\n", path)
	}
	return changedContent, nil
}

// A pure function helper for testing purposes
func computeMigratedConfig(path string, content []byte, changes *ChangesSet) ([]byte, bool, error) {
	var err error
	var rootNode yaml.Node
	err = yaml.Unmarshal(content, &rootNode)
	if err != nil {
		return nil, false, fmt.Errorf("failed to parse YAML: %w", err)
	}
	var originalCopy yaml.Node
	err = yaml.Unmarshal(content, &originalCopy)
	if err != nil {
		return nil, false, fmt.Errorf("failed to parse YAML, but only the second time!?!? How did that happen: %w", err)
	}

	pathsToReplace := []struct {
		oldPath []string
		newName string
	}{
		{[]string{"gui", "skipUnstageLineWarning"}, "skipDiscardChangeWarning"},
		{[]string{"keybinding", "universal", "executeCustomCommand"}, "executeShellCommand"},
		{[]string{"keybinding", "universal", "cyclePagers"}, "cycleDiffRenderers"},
		{[]string{"keybinding", "universal", "cyclePagersReverse"}, "cycleDiffRenderersReverse"},
		{[]string{"gui", "windowSize"}, "screenMode"},
		{[]string{"gui", "wrapLinesInStagingView"}, "wrapLinesInDiffView"},
		{[]string{"gui", "useHunkModeInStagingView"}, "useHunkModeInDiffView"},
		{[]string{"keybinding", "files", "openMergeTool"}, "openMergeOptions"},
	}

	for _, pathToReplace := range pathsToReplace {
		err, didReplace := yaml_utils.RenameYamlKey(&rootNode, pathToReplace.oldPath, pathToReplace.newName)
		if err != nil {
			return nil, false, fmt.Errorf("Couldn't migrate config file at `%s` for key %s: %w", path, strings.Join(pathToReplace.oldPath, "."), err)
		}
		if didReplace {
			changes.Add(fmt.Sprintf("Renamed '%s' to '%s'", strings.Join(pathToReplace.oldPath, "."), pathToReplace.newName))
		}
	}

	// This creates gui.branchColorPatterns, so it must run before the move of
	// that key into gui.theme below.
	err = migrateBranchColors(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	pathsToMove := []struct {
		oldPath []string
		newPath []string
	}{
		{
			[]string{"keybinding", "worktrees", "viewWorktreeOptions"},
			[]string{"keybinding", "universal", "newWorktree"},
		},
		{
			[]string{"gui", "authorColors"},
			[]string{"gui", "theme", "authorColors"},
		},
		{
			[]string{"gui", "branchColorPatterns"},
			[]string{"gui", "theme", "branchColorPatterns"},
		},
	}

	for _, pathToMove := range pathsToMove {
		err, didMove := yaml_utils.MoveYamlKey(&rootNode, pathToMove.oldPath, pathToMove.newPath)
		if err != nil {
			return nil, false, fmt.Errorf("Couldn't migrate config file at `%s` for key %s: %w", path, strings.Join(pathToMove.oldPath, "."), err)
		}
		if didMove {
			changes.Add(fmt.Sprintf("Moved '%s' to '%s'", strings.Join(pathToMove.oldPath, "."), strings.Join(pathToMove.newPath, ".")))
		}
	}

	err = changeNullKeybindingsToDisabled(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	// This must run after changeNullKeybindingsToDisabled, so that it doesn't
	// have to deal with null keybindings
	err = migrateLegacyAltKeybindings(&rootNode, KeybindingPlatform(), changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = changeElementToSequence(&rootNode, []string{"git", "commitPrefix"}, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = changeCommitPrefixesMap(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = changeCustomCommandStreamAndOutputToOutputEnum(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migrateAllBranchesLogCmd(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	// This must run after migrateAllBranchesLogCmd, which puts git.allBranchesLogCmd
	// into git.allBranchesLogCmds
	err = migrateAllBranchesLogCmds(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migrateBranchLogCmd(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migratePaging(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migratePagersToDiffRenderers(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migrateSkipHookPrefix(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	err = migrateDefaultLogOrder(&rootNode, changes)
	if err != nil {
		return nil, false, fmt.Errorf("Couldn't migrate config file at `%s`: %w", path, err)
	}

	// Add more migrations here...

	if reflect.DeepEqual(rootNode, originalCopy) {
		return nil, false, nil
	}

	newContent, err := yaml_utils.YamlMarshal(&rootNode)
	if err != nil {
		return nil, false, fmt.Errorf("Failed to remarsal!\n %w", err)
	}
	return newContent, true, nil
}

func changeNullKeybindingsToDisabled(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.Walk(rootNode, func(node *yaml.Node, path string) {
		if strings.HasPrefix(path, "keybinding.") && node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
			node.Value = "<disabled>"
			node.Tag = "!!str"
			changes.Add(fmt.Sprintf("Changed 'null' to '<disabled>' for keybinding '%s'", path))
		}
	})
}

type legacyAltKeybinding struct {
	name       string
	defaultKey string
}

type keybindingWithLegacyAlts struct {
	name       string
	defaultKey string
	alts       []legacyAltKeybinding
}

func keybindingsWithLegacyAlts(platform string) []keybindingWithLegacyAlts {
	return []keybindingWithLegacyAlts{
		{"quit", "q", []legacyAltKeybinding{{"quit-alt1", "<ctrl+c>"}}},
		{"prevItem", "<up>", []legacyAltKeybinding{{"prevItem-alt", "k"}}},
		{"nextItem", "<down>", []legacyAltKeybinding{{"nextItem-alt", "j"}}},
		{"gotoTop", "<", []legacyAltKeybinding{{"gotoTop-alt", "<home>"}}},
		{"gotoBottom", ">", []legacyAltKeybinding{{"gotoBottom-alt", "<end>"}}},
		{"prevBlock", "<left>", []legacyAltKeybinding{{"prevBlock-alt", "h"}, {"prevBlock-alt2", "<backtab>"}}},
		{"nextBlock", "<right>", []legacyAltKeybinding{{"nextBlock-alt", "l"}, {"nextBlock-alt2", "<tab>"}}},
		{
			"confirmInEditor",
			platformKeyBinding(platform, map[string]string{"darwin": "<meta+enter>"}, "<ctrl+enter>"),
			[]legacyAltKeybinding{{"confirmInEditor-alt", "<ctrl+s>"}},
		},
		{"scrollUpMain", "<pgup>", []legacyAltKeybinding{{"scrollUpMain-alt1", "K"}, {"scrollUpMain-alt2", "<ctrl+u>"}}},
		{"scrollDownMain", "<pgdown>", []legacyAltKeybinding{{"scrollDownMain-alt1", "J"}, {"scrollDownMain-alt2", "<ctrl+d>"}}},
		{"diffingMenu", "W", []legacyAltKeybinding{{"diffingMenu-alt", "<ctrl+e>"}}},
	}
}

// Some keybindings in keybinding.universal had one or two -alt fields for
// additional keys, such as prevItem-alt for prevItem. Lazygit added the keys of
// these fields to the main keybinding, and if a file didn't set an -alt field,
// it added the field's default key. Move the keys of the -alt fields into the
// main keybinding, and remove the -alt fields.
//
// If the main keybinding is a list, it has all the keys that the user wants, so
// don't add the default keys of the -alt fields that the file doesn't set. If
// it is a single key, it may come from a version of lazygit that didn't support
// lists, so add them to keep the keys that the user had.
func migrateLegacyAltKeybindings(rootNode *yaml.Node, platform string, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"keybinding", "universal"}, func(universalNode *yaml.Node) error {
		if universalNode.Kind != yaml.MappingNode {
			return nil
		}

		for _, keybinding := range keybindingsWithLegacyAlts(platform) {
			migrateLegacyAltKeybinding(universalNode, keybinding, changes)
		}
		return nil
	})
}

func migrateLegacyAltKeybinding(universalNode *yaml.Node, keybinding keybindingWithLegacyAlts, changes *ChangesSet) {
	path := func(name string) string { return "keybinding.universal." + name }

	_, mainValueNode := yaml_utils.LookupKey(universalNode, keybinding.name)
	mainIsList := mainValueNode != nil && mainValueNode.Kind == yaml.SequenceNode
	setAlts := lo.Filter(keybinding.alts, func(alt legacyAltKeybinding, _ int) bool {
		altKeyNode, _ := yaml_utils.LookupKey(universalNode, alt.name)
		return altKeyNode != nil
	})
	if len(setAlts) == 0 && (mainValueNode == nil || mainIsList) {
		return
	}

	var keys []*yaml.Node
	// Returns false if the key is disabled or among the keys already
	addKey := func(key *yaml.Node) bool {
		if key.Value == "" || key.Value == "<disabled>" {
			return false
		}
		// Different labels can stand for the same key, e.g. <c-c> and <ctrl+c>
		isSameKey := func(other *yaml.Node) bool {
			k1, ok1 := KeyFromLabel(key.Value)
			k2, ok2 := KeyFromLabel(other.Value)
			if ok1 && ok2 {
				return k1.Equals(k2)
			}
			return key.Value == other.Value
		}
		if lo.SomeBy(keys, isSameKey) {
			return false
		}
		keys = append(keys, key)
		return true
	}

	if mainValueNode != nil {
		lo.ForEach(keyNodesOfKeybinding(mainValueNode), func(key *yaml.Node, _ int) { addKey(key) })
	} else {
		addKey(newStringNode(keybinding.defaultKey))
	}
	addedDefaultKey := false
	for _, alt := range keybinding.alts {
		_, altValueNode := yaml_utils.LookupKey(universalNode, alt.name)
		if altValueNode != nil {
			lo.ForEach(keyNodesOfKeybinding(altValueNode), func(key *yaml.Node, _ int) { addKey(key) })
			changes.Add(fmt.Sprintf("Merged '%s' into '%s'", path(alt.name), path(keybinding.name)))
		} else if !mainIsList && addKey(newStringNode(alt.defaultKey)) {
			changes.Add(fmt.Sprintf("Added '%s', the former default of '%s', to '%s'",
				alt.defaultKey, path(alt.name), path(keybinding.name)))
			addedDefaultKey = true
		}
	}
	if len(setAlts) == 0 && !addedDefaultKey {
		// The main keybinding has the former default keys of the -alt fields
		// already
		return
	}

	// If the file doesn't set the main keybinding, put it where the first -alt
	// field is
	altsToRemove := setAlts
	if mainValueNode == nil {
		var mainKeyNode *yaml.Node
		mainKeyNode, mainValueNode = yaml_utils.LookupKey(universalNode, setAlts[0].name)
		mainKeyNode.Value = keybinding.name
		altsToRemove = setAlts[1:]
	}
	setKeybindingKeys(mainValueNode, keys)

	for _, alt := range altsToRemove {
		yaml_utils.RemoveKey(universalNode, alt.name)
	}
}

// Returns the scalar nodes of the keys of a keybinding, which is either a
// single key or a list of keys
func keyNodesOfKeybinding(node *yaml.Node) []*yaml.Node {
	switch node.Kind {
	case yaml.ScalarNode:
		return []*yaml.Node{{Kind: yaml.ScalarNode, Tag: node.Tag, Style: node.Style, Value: node.Value}}
	case yaml.SequenceNode:
		return lo.Filter(node.Content, func(key *yaml.Node, _ int) bool { return key.Kind == yaml.ScalarNode })
	default:
		return nil
	}
}

// Replaces the value of a keybinding with the given keys, keeping its
// comments. A list keeps its style; a single key becomes a list in flow style
// if there is more than one key.
func setKeybindingKeys(node *yaml.Node, keys []*yaml.Node) {
	newNode := yaml.Node{
		HeadComment: node.HeadComment,
		LineComment: node.LineComment,
		FootComment: node.FootComment,
	}
	switch {
	case node.Kind == yaml.SequenceNode:
		newNode.Kind = yaml.SequenceNode
		newNode.Tag = "!!seq"
		newNode.Style = node.Style
		newNode.Content = keys
	case len(keys) == 0:
		newNode.Kind = yaml.ScalarNode
		newNode.Tag = "!!str"
		newNode.Value = "<disabled>"
	case len(keys) == 1:
		newNode.Kind = yaml.ScalarNode
		newNode.Tag = keys[0].Tag
		newNode.Style = keys[0].Style
		newNode.Value = keys[0].Value
	default:
		newNode.Kind = yaml.SequenceNode
		newNode.Tag = "!!seq"
		newNode.Style = yaml.FlowStyle
		newNode.Content = keys
	}
	*node = newNode
}

func newStringNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func changeElementToSequence(rootNode *yaml.Node, path []string, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, path, func(node *yaml.Node) error {
		if node.Kind == yaml.MappingNode {
			nodeContentCopy := node.Content
			node.Kind = yaml.SequenceNode
			node.Value = ""
			node.Tag = "!!seq"
			node.Content = []*yaml.Node{{
				Kind:    yaml.MappingNode,
				Content: nodeContentCopy,
			}}

			changes.Add(fmt.Sprintf("Changed '%s' to an array of strings", strings.Join(path, ".")))

			return nil
		}
		return nil
	})
}

func changeCommitPrefixesMap(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git", "commitPrefixes"}, func(prefixesNode *yaml.Node) error {
		if prefixesNode.Kind == yaml.MappingNode {
			for _, contentNode := range prefixesNode.Content {
				if contentNode.Kind == yaml.MappingNode {
					nodeContentCopy := contentNode.Content
					contentNode.Kind = yaml.SequenceNode
					contentNode.Value = ""
					contentNode.Tag = "!!seq"
					contentNode.Content = []*yaml.Node{{
						Kind:    yaml.MappingNode,
						Content: nodeContentCopy,
					}}
					changes.Add("Changed 'git.commitPrefixes' elements to arrays of strings")
				}
			}
		}
		return nil
	})
}

func changeCustomCommandStreamAndOutputToOutputEnum(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.Walk(rootNode, func(node *yaml.Node, path string) {
		// We are being lazy here and rely on the fact that the only mapping
		// nodes in the tree under customCommands are actual custom commands. If
		// this ever changes (e.g. because we add a struct field to
		// customCommand), then we need to change this to iterate properly.
		if strings.HasPrefix(path, "customCommands[") && node.Kind == yaml.MappingNode {
			output := ""
			if streamKey, streamValue := yaml_utils.RemoveKey(node, "subprocess"); streamKey != nil {
				if streamValue.Kind == yaml.ScalarNode && streamValue.Value == "true" {
					output = "terminal"
					changes.Add("Changed 'subprocess: true' to 'output: terminal' in custom command")
				} else {
					changes.Add("Deleted redundant 'subprocess: false' in custom command")
				}
			}
			if streamKey, streamValue := yaml_utils.RemoveKey(node, "stream"); streamKey != nil {
				if streamValue.Kind == yaml.ScalarNode && streamValue.Value == "true" && output == "" {
					output = "log"
					changes.Add("Changed 'stream: true' to 'output: log' in custom command")
				} else {
					changes.Add(fmt.Sprintf("Deleted redundant 'stream: %v' property in custom command", streamValue.Value))
				}
			}
			if streamKey, streamValue := yaml_utils.RemoveKey(node, "showOutput"); streamKey != nil {
				if streamValue.Kind == yaml.ScalarNode && streamValue.Value == "true" && output == "" {
					changes.Add("Changed 'showOutput: true' to 'output: popup' in custom command")
					output = "popup"
				} else {
					changes.Add(fmt.Sprintf("Deleted redundant 'showOutput: %v' property in custom command", streamValue.Value))
				}
			}
			if output != "" {
				outputKeyNode := &yaml.Node{
					Kind:  yaml.ScalarNode,
					Value: "output",
					Tag:   "!!str",
				}
				outputValueNode := &yaml.Node{
					Kind:  yaml.ScalarNode,
					Value: output,
					Tag:   "!!str",
				}
				node.Content = append(node.Content, outputKeyNode, outputValueNode)
			}
		}
	})
}

// This migration is special because users have already defined
// a single element at `allBranchesLogCmd` and the sequence at `allBranchesLogCmds`.
// Some users have explicitly set `allBranchesLogCmd` to be an empty string in order
// to remove it, so in that case we just delete the element, and add nothing to the list
func migrateAllBranchesLogCmd(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		cmdKeyNode, cmdValueNode := yaml_utils.LookupKey(gitNode, "allBranchesLogCmd")
		// Nothing to do if they do not have the deprecated item
		if cmdKeyNode == nil {
			return nil
		}

		cmdsKeyNode, cmdsValueNode := yaml_utils.LookupKey(gitNode, "allBranchesLogCmds")
		var change string
		if cmdsKeyNode == nil {
			// Create empty sequence node and attach it onto the root git node
			// We will later populate it with the individual allBranchesLogCmd record
			cmdsKeyNode = &yaml.Node{Kind: yaml.ScalarNode, Value: "allBranchesLogCmds"}
			cmdsValueNode = &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{}}
			gitNode.Content = append(
				gitNode.Content,
				cmdsKeyNode,
				cmdsValueNode,
			)
			change = "Created git.allBranchesLogCmds array containing value of git.allBranchesLogCmd"
		} else {
			if cmdsValueNode.Kind != yaml.SequenceNode {
				return errors.New("You should have an allBranchesLogCmds defined as a sequence!")
			}

			change = "Prepended git.allBranchesLogCmd value to git.allBranchesLogCmds array"
		}

		if cmdValueNode.Value != "" {
			// Prepending the individual element to make it show up first in the list, which was prior behavior
			cmdsValueNode.Content = utils.Prepend(cmdsValueNode.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: cmdValueNode.Value})
			changes.Add(change)
		}

		// Clear out the existing allBranchesLogCmd, now that we have migrated it into the list
		_, _ = yaml_utils.RemoveKey(gitNode, "allBranchesLogCmd")
		changes.Add("Removed obsolete git.allBranchesLogCmd")

		return nil
	})
}

// git.allBranchesLogs replaced git.allBranchesLogCmds, a list of commands. Turn
// each command into an entry with a customLogCommand, and add an entry for
// lazygit's own log after them, so that users find it. Empty and repeated
// commands were ignored, so leave them out; if no command is left, remove the
// list, so that the default applies. If the file has git.allBranchesLogs
// already, leave both alone.
func migrateAllBranchesLogCmds(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		keyNode, valueNode := yaml_utils.LookupKey(gitNode, "allBranchesLogCmds")
		if keyNode == nil || (valueNode.Kind != yaml.SequenceNode && valueNode.Tag != "!!null") {
			return nil
		}

		if newKeyNode, _ := yaml_utils.LookupKey(gitNode, "allBranchesLogs"); newKeyNode != nil {
			return nil
		}

		entries := customLogCommandEntries(valueNode.Content)
		if len(entries) == 0 {
			yaml_utils.RemoveKey(gitNode, "allBranchesLogCmds")
			changes.Add("Removed 'git.allBranchesLogCmds', which had no commands")
			return nil
		}

		keyNode.Value = "allBranchesLogs"
		valueNode.Kind = yaml.SequenceNode
		valueNode.Tag = "!!seq"
		valueNode.Style = 0
		valueNode.Content = append(entries, lazygitLogEntry())
		changes.Add("Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'")
		changes.Add("Added lazygit's own log to 'git.allBranchesLogs'")

		return nil
	})
}

// git.branchLogs replaced git.branchLogCmd, a single command. Turn it into a list
// with an entry for the command, followed by an entry for lazygit's own log, so
// that users find it. Remove an empty command, so that the default applies. If
// the file has git.branchLogs already, leave both alone.
func migrateBranchLogCmd(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		keyNode, valueNode := yaml_utils.LookupKey(gitNode, "branchLogCmd")
		if keyNode == nil || valueNode.Kind != yaml.ScalarNode {
			return nil
		}

		if newKeyNode, _ := yaml_utils.LookupKey(gitNode, "branchLogs"); newKeyNode != nil {
			return nil
		}

		// The value node becomes the list, so the entry needs a node of its own
		// for the command
		command := *valueNode
		entries := customLogCommandEntries([]*yaml.Node{&command})
		if len(entries) == 0 {
			yaml_utils.RemoveKey(gitNode, "branchLogCmd")
			changes.Add("Removed empty 'git.branchLogCmd'")
			return nil
		}

		keyNode.Value = "branchLogs"
		valueNode.Kind = yaml.SequenceNode
		valueNode.Tag = "!!seq"
		valueNode.Style = 0
		valueNode.Value = ""
		valueNode.LineComment = ""
		valueNode.Content = append(entries, lazygitLogEntry())
		changes.Add("Converted 'git.branchLogCmd' to 'git.branchLogs'")
		changes.Add("Added lazygit's own log to 'git.branchLogs'")

		return nil
	})
}

// lazygitLogEntry returns an entry of a list of logs for the log that lazygit
// draws itself: one without a customLogCommand
func lazygitLogEntry() *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
}

// customLogCommandEntries turns the nodes of commands into the entries of a list
// of logs, leaving out empty and repeated commands
func customLogCommandEntries(commandNodes []*yaml.Node) []*yaml.Node {
	var entries []*yaml.Node
	seen := set.New[string]()
	for _, commandNode := range commandNodes {
		if !hasNonNullScalarValue(commandNode) || seen.Includes(commandNode.Value) {
			continue
		}
		seen.Add(commandNode.Value)

		entries = append(entries, &yaml.Node{
			Kind: yaml.MappingNode,
			Tag:  "!!map",
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "customLogCommand"},
				commandNode,
			},
		})
	}
	return entries
}

// Migrate the single 'paging' node to an array of 'pagers'. This is not the final structure, we
// migrate it to diffRenderers from there in a separate step below.
func migratePaging(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		pagingKeyNode, pagingValueNode := yaml_utils.LookupKey(gitNode, "paging")
		if pagingKeyNode == nil || pagingValueNode.Kind != yaml.MappingNode {
			// If there's no "paging" section (or it's not an object), there's nothing to do
			return nil
		}

		pagersKeyNode, _ := yaml_utils.LookupKey(gitNode, "pagers")
		diffRenderersKeyNode, _ := yaml_utils.LookupKey(gitNode, "diffRenderers")
		if pagersKeyNode != nil || diffRenderersKeyNode != nil {
			// Conversely, if there is already a newer array config, we also have nothing to do.
			// This covers the case where the user keeps both formats for the sake of easier testing
			// of old versions.
			return nil
		}

		pagingKeyNode.Value = "pagers"
		pagingContentCopy := pagingValueNode.Content
		pagingValueNode.Kind = yaml.SequenceNode
		pagingValueNode.Tag = "!!seq"
		pagingValueNode.Style &^= yaml.FlowStyle
		pagingValueNode.Content = []*yaml.Node{{
			Kind:    yaml.MappingNode,
			Content: pagingContentCopy,
		}}

		changes.Add("Moved git.paging object to git.pagers array")

		return nil
	})
}

func migratePagersToDiffRenderers(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		pagersKeyNode, pagersValueNode := yaml_utils.LookupKey(gitNode, "pagers")
		if pagersKeyNode == nil || pagersValueNode.Kind != yaml.SequenceNode {
			// If there's no "pagers" section (or it's not a sequence), there's nothing to do
			return nil
		}

		diffRenderersKeyNode, _ := yaml_utils.LookupKey(gitNode, "diffRenderers")
		if diffRenderersKeyNode != nil {
			// Conversely, if there *is* already a "diffRenderers" array, we also have nothing to do.
			// This covers the case where the user keeps both the "pagers" and the "diffRenderers"
			// arrays for the sake of easier testing of old versions.
			return nil
		}

		pagersKeyNode.Value = "diffRenderers"
		changes.Add("Renamed git.pagers to git.diffRenderers")

		for _, diffRendererNode := range pagersValueNode.Content {
			if diffRendererNode.Kind != yaml.MappingNode {
				continue
			}

			pagerKeyNode, pagerValueNode := yaml_utils.LookupKey(diffRendererNode, "pager")
			externalDiffCommandKeyNode, externalDiffCommandValueNode := yaml_utils.LookupKey(diffRendererNode, "externalDiffCommand")
			useExternalDiffGitConfigKeyNode, useExternalDiffGitConfigValueNode := yaml_utils.LookupKey(diffRendererNode, "useExternalDiffGitConfig")

			hasPager := hasNonNullScalarValue(pagerValueNode)
			hasExternalDiffCommand := hasNonNullScalarValue(externalDiffCommandValueNode)
			useExternalDiffGitConfig := yamlBoolValue(useExternalDiffGitConfigValueNode)

			if hasPager {
				pagerKeyNode.Value = "command"
				changes.Add("Renamed 'pager' to 'command' in git pager")
			} else if hasExternalDiffCommand {
				externalDiffCommandKeyNode.Value = "command"
				yaml_utils.AddStringKey(diffRendererNode, "type", "extDiff")
				changes.Add("Changed 'externalDiffCommand' to 'command' with 'type: extDiff' in git pager")
			} else if useExternalDiffGitConfig {
				yaml_utils.RemoveKey(diffRendererNode, "useExternalDiffGitConfig")
				yaml_utils.AddStringKey(diffRendererNode, "type", "extDiff")
				changes.Add("Changed 'useExternalDiffGitConfig: true' to 'type: extDiff' in git pager")
			} else {
				yaml_utils.AddStringKey(diffRendererNode, "type", "rawGit")
				diffRendererNode.Style &^= yaml.FlowStyle
				changes.Add("Changed git pager without a command to 'type: rawGit'")
			}

			if pagerKeyNode != nil && !hasPager {
				yaml_utils.RemoveKey(diffRendererNode, "pager")
				changes.Add("Removed empty 'pager' from git pager")
			}
			if externalDiffCommandKeyNode != nil && !hasExternalDiffCommand {
				yaml_utils.RemoveKey(diffRendererNode, "externalDiffCommand")
				changes.Add("Removed empty 'externalDiffCommand' from git pager")
			}
			if useExternalDiffGitConfigKeyNode != nil && !useExternalDiffGitConfig {
				yaml_utils.RemoveKey(diffRendererNode, "useExternalDiffGitConfig")
				if useExternalDiffGitConfigValueNode.Tag == "!!null" {
					changes.Add("Removed empty 'useExternalDiffGitConfig' from git pager")
				} else {
					changes.Add("Removed 'useExternalDiffGitConfig: false' from git pager")
				}
			}
		}

		return nil
	})
}

// git.skipHookPrefixes replaced git.skipHookPrefix, a single string. Turn the
// string into a list with one entry; an empty string meant no prefix, so it
// becomes an empty list. If the file has git.skipHookPrefixes already, leave
// both alone.
func migrateSkipHookPrefix(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git"}, func(gitNode *yaml.Node) error {
		keyNode, valueNode := yaml_utils.LookupKey(gitNode, "skipHookPrefix")
		if keyNode == nil || valueNode.Kind != yaml.ScalarNode || valueNode.Tag != "!!str" {
			return nil
		}

		if newKeyNode, _ := yaml_utils.LookupKey(gitNode, "skipHookPrefixes"); newKeyNode != nil {
			return nil
		}

		keyNode.Value = "skipHookPrefixes"
		var content []*yaml.Node
		if valueNode.Value != "" {
			content = []*yaml.Node{{
				Kind:  yaml.ScalarNode,
				Tag:   "!!str",
				Style: valueNode.Style,
				Value: valueNode.Value,
			}}
		}
		valueNode.Kind = yaml.SequenceNode
		valueNode.Tag = "!!seq"
		valueNode.Style = 0
		valueNode.Value = ""
		valueNode.Content = content
		// yaml writes the line comment of a list in the wrong place, so attach
		// it to the key
		keyNode.LineComment, valueNode.LineComment = valueNode.LineComment, ""
		changes.Add("Converted 'git.skipHookPrefix' to 'git.skipHookPrefixes'")

		return nil
	})
}

// git.log.order used to accept 'default', for git's own order of the log.
// Remove it, so that the default of git.log.order applies.
func migrateDefaultLogOrder(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"git", "log"}, func(logNode *yaml.Node) error {
		_, orderNode := yaml_utils.LookupKey(logNode, "order")
		if orderNode == nil || orderNode.Value != "default" {
			return nil
		}

		yaml_utils.RemoveKey(logNode, "order")
		changes.Add("Removed obsolete 'git.log.order: default'")
		return nil
	})
}

// The deprecated gui.branchColors matched its keys against the part of a branch
// name before the first slash. Turn each key into a pattern that matches the
// same branches. If the file has a non-empty gui.branchColorPatterns,
// gui.branchColors was ignored, so remove it.
func migrateBranchColors(rootNode *yaml.Node, changes *ChangesSet) error {
	return yaml_utils.TransformNode(rootNode, []string{"gui"}, func(guiNode *yaml.Node) error {
		branchColorsKeyNode, branchColorsValueNode := yaml_utils.LookupKey(guiNode, "branchColors")
		if branchColorsKeyNode == nil || branchColorsValueNode.Kind != yaml.MappingNode {
			return nil
		}

		patternsKeyNode, patternsValueNode := yaml_utils.LookupKey(guiNode, "branchColorPatterns")
		if patternsKeyNode != nil {
			switch {
			case patternsValueNode.Kind == yaml.MappingNode && len(patternsValueNode.Content) > 0:
				yaml_utils.RemoveKey(guiNode, "branchColors")
				changes.Add("Removed 'gui.branchColors'; it had no effect because 'gui.branchColorPatterns' is set")
				return nil
			case patternsValueNode.Kind == yaml.MappingNode || patternsValueNode.Tag == "!!null":
				yaml_utils.RemoveKey(guiNode, "branchColorPatterns")
			default:
				return nil
			}
		}

		branchColorsKeyNode.Value = "branchColorPatterns"
		for i := 0; i < len(branchColorsValueNode.Content)-1; i += 2 {
			keyNode := branchColorsValueNode.Content[i]
			keyNode.Value = "^" + regexp.QuoteMeta(keyNode.Value) + "(/|$)"
			keyNode.Tag = "!!str"
		}
		changes.Add("Converted 'gui.branchColors' to 'gui.branchColorPatterns'")

		return nil
	})
}

func hasNonNullScalarValue(node *yaml.Node) bool {
	return node != nil && node.Kind == yaml.ScalarNode && node.Tag != "!!null" && node.Value != ""
}

func yamlBoolValue(node *yaml.Node) bool {
	if node == nil {
		return false
	}

	var value bool
	return node.Decode(&value) == nil && value
}

func (c *AppConfig) GetDebug() bool {
	return c.debug
}

func (c *AppConfig) GetVersion() string {
	return c.version
}

func (c *AppConfig) GetName() string {
	return c.name
}

// GetBuildSource returns the source of the build. For builds from goreleaser
// this will be binaryBuild
func (c *AppConfig) GetBuildSource() string {
	return c.buildSource
}

// GetUserConfig returns the user config
func (c *AppConfig) GetUserConfig() *UserConfig {
	return c.userConfig
}

func (c *AppConfig) GetCachedGithubPullRequests(repoPath string) ([]CachedPullRequest, error) {
	if c.githubPullRequestCache == nil {
		return nil, nil
	}
	return c.githubPullRequestCache.get(repoPath), c.githubPullRequestCache.takeLoadError()
}

func (c *AppConfig) SaveCachedGithubPullRequests(repoPath string, pullRequests []CachedPullRequest) error {
	if c.githubPullRequestCache == nil {
		return nil
	}
	return c.githubPullRequestCache.save(repoPath, pullRequests)
}

// Returns the base config files, the given user config files and the override
// config files, in the order in which they are loaded. Editor integrations
// provide the base and override config files. The base config files hold
// defaults that suit the editor, so the user's config files can override them.
// The override config files hold settings that the integration needs, so they
// override all other config files, including the repo-specific ones.
func (c *AppConfig) configFilesToLoad(userConfigFiles []*ConfigFile) []*ConfigFile {
	return slices.Concat(c.baseConfigFiles, userConfigFiles, c.overrideConfigFiles)
}

// The paths of the user's own config files. These don't include the base and
// override config files, because editor integrations generate those.
func (c *AppConfig) GetUserConfigPaths() []string {
	return lo.FilterMap(c.userConfigFiles, func(f *ConfigFile, _ int) (string, bool) {
		return f.Path, f.exists && !f.ignored
	})
}

// The paths of the config files that exist, but weren't loaded because their
// ShouldIgnore function returned true.
func (c *AppConfig) GetIgnoredUserConfigPaths() []string {
	return lo.FilterMap(c.userConfigFiles, func(f *ConfigFile, _ int) (string, bool) {
		return f.Path, f.ignored
	})
}

func (c *AppConfig) GetUserConfigDir() string {
	return c.userConfigDir
}

func (c *AppConfig) ReloadUserConfigForRepo(repoConfigFiles []*ConfigFile) error {
	configFiles := append(c.globalUserConfigFiles, repoConfigFiles...)
	userConfig, err := loadUserConfigWithDefaults(c.configFilesToLoad(configFiles), true)
	if err != nil {
		return err
	}

	c.userConfig = userConfig
	c.userConfigFiles = configFiles
	return nil
}

func (c *AppConfig) ReloadChangedUserConfigFiles() (error, bool) {
	fileHasChanged := func(f *ConfigFile) bool {
		info, err := os.Stat(f.Path)
		if err != nil && !os.IsNotExist(err) {
			// If we can't stat the file, assume it hasn't changed
			return false
		}
		exists := err == nil
		return exists != f.exists || (exists && info.ModTime() != f.modDate)
	}

	configFiles := c.configFilesToLoad(c.userConfigFiles)
	if lo.NoneBy(configFiles, fileHasChanged) {
		return nil, false
	}

	userConfig, err := loadUserConfigWithDefaults(configFiles, true)
	if err != nil {
		return err, false
	}

	c.userConfig = userConfig
	return nil, true
}

func (c *AppConfig) GetTempDir() string {
	return c.tempDir
}

// findConfigFile looks for a possibly existing config file.
// This function does NOT create any folders or files.
func findConfigFile(filename string) (exists bool, path string) {
	if envConfigDir := os.Getenv("CONFIG_DIR"); envConfigDir != "" {
		return true, filepath.Join(envConfigDir, filename)
	}

	// look for jesseduffield/lazygit/filename in XDG_CONFIG_HOME and XDG_CONFIG_DIRS
	legacyConfigPath, err := xdg.SearchConfigFile(filepath.Join("jesseduffield", "lazygit", filename))
	if err == nil {
		return true, legacyConfigPath
	}

	// look for lazygit/filename in XDG_CONFIG_HOME and XDG_CONFIG_DIRS
	configFilepath, err := xdg.SearchConfigFile(filepath.Join("lazygit", filename))
	if err == nil {
		return true, configFilepath
	}

	return false, filepath.Join(xdg.ConfigHome, "lazygit", filename)
}

var ConfigFilename = "config.yml"

// stateFilePath looks for a possibly existing state file.
// if none exist, the default path is returned and all parent directories are created.
func stateFilePath(filename string) (string, error) {
	exists, legacyStateFile := findConfigFile(filename)
	if exists {
		return legacyStateFile, nil
	}

	// looks for XDG_STATE_HOME/lazygit/filename
	return xdg.StateFile(filepath.Join("lazygit", filename))
}

// SaveGlobalUserConfig saves the settings of the UserConfig that differ from
// the default config to disk, like the config file of a user who changed these
// settings. This is only used in integration tests, so we are a bit sloppy with
// error handling.
func (c *AppConfig) SaveGlobalUserConfig() {
	if len(c.globalUserConfigFiles) != 1 {
		panic("expected exactly one global user config file")
	}

	var configNode, defaultConfigNode yaml.Node
	if err := configNode.Encode(c.userConfig); err != nil {
		log.Fatalf("error marshalling user config: %v", err)
	}
	if err := defaultConfigNode.Encode(GetDefaultConfigForPlatform(KeybindingPlatform())); err != nil {
		log.Fatalf("error marshalling default config: %v", err)
	}
	removeDefaultSettings(&configNode, &defaultConfigNode)

	yamlContent, err := yaml_utils.YamlMarshal(&configNode)
	if err != nil {
		log.Fatalf("error marshalling user config: %v", err)
	}

	err = os.WriteFile(c.globalUserConfigFiles[0].Path, yamlContent, 0o644)
	if err != nil {
		log.Fatalf("error saving user config: %v", err)
	}
}

// Removes the keys from a mapping node that have the same value in the default
// node, including those of nested mappings
func removeDefaultSettings(node *yaml.Node, defaultNode *yaml.Node) {
	content := make([]*yaml.Node, 0, len(node.Content))
	for i := 0; i < len(node.Content)-1; i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		_, defaultValue := yaml_utils.LookupKey(defaultNode, key.Value)
		if reflect.DeepEqual(value, defaultValue) {
			continue
		}
		if value.Kind == yaml.MappingNode && defaultValue != nil && defaultValue.Kind == yaml.MappingNode {
			removeDefaultSettings(value, defaultValue)
		}
		content = append(content, key, value)
	}
	node.Content = content
}

func LogPath() (string, error) {
	if os.Getenv("LAZYGIT_LOG_PATH") != "" {
		return os.Getenv("LAZYGIT_LOG_PATH"), nil
	}

	return stateFilePath("development.log")
}
