package config

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestUserConfigValidate_enums(t *testing.T) {
	type testCase struct {
		value string
		valid bool
	}

	scenarios := []struct {
		name      string
		setup     func(config *UserConfig, value string)
		testCases []testCase
	}{
		{
			name: "Gui.StatusPanelView",
			setup: func(config *UserConfig, value string) {
				config.Gui.StatusPanelView = value
			},
			testCases: []testCase{
				{value: "dashboard", valid: true},
				{value: "allBranchesLog", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Gui.Theme.DiffColors.Scheme",
			setup: func(config *UserConfig, value string) {
				config.Gui.Theme.DiffColors.Scheme = value
			},
			testCases: []testCase{
				{value: "coloredBackground", valid: true},
				{value: "coloredText", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Gui.DarkTheme.DiffColors.Scheme",
			setup: func(config *UserConfig, value string) {
				config.Gui.DarkTheme.DiffColors.Scheme = value
			},
			testCases: []testCase{
				{value: "coloredBackground", valid: true},
				{value: "coloredText", valid: true},
				{value: "", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Gui.LightTheme.DiffColors.Scheme",
			setup: func(config *UserConfig, value string) {
				config.Gui.LightTheme.DiffColors.Scheme = value
			},
			testCases: []testCase{
				{value: "coloredBackground", valid: true},
				{value: "coloredText", valid: true},
				{value: "", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Gui.ShowDivergenceFromBaseBranch",
			setup: func(config *UserConfig, value string) {
				config.Gui.ShowDivergenceFromBaseBranch = value
			},
			testCases: []testCase{
				{value: "none", valid: true},
				{value: "onlyArrow", valid: true},
				{value: "arrowAndNumber", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.AutoForwardBranches",
			setup: func(config *UserConfig, value string) {
				config.Git.AutoForwardBranches = value
			},
			testCases: []testCase{
				{value: "none", valid: true},
				{value: "onlyMainBranches", valid: true},
				{value: "allBranches", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.LocalBranchSortOrder",
			setup: func(config *UserConfig, value string) {
				config.Git.LocalBranchSortOrder = value
			},
			testCases: []testCase{
				{value: "date", valid: true},
				{value: "recency", valid: true},
				{value: "alphabetical", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.RemoteBranchSortOrder",
			setup: func(config *UserConfig, value string) {
				config.Git.RemoteBranchSortOrder = value
			},
			testCases: []testCase{
				{value: "date", valid: true},
				{value: "recency", valid: false},
				{value: "alphabetical", valid: true},
				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.Log.Order",
			setup: func(config *UserConfig, value string) {
				config.Git.Log.Order = value
			},
			testCases: []testCase{
				{value: "date-order", valid: true},
				{value: "author-date-order", valid: true},
				{value: "topo-order", valid: true},

				{value: "", valid: false},
				{value: "default", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.Log.ShowGraph",
			setup: func(config *UserConfig, value string) {
				config.Git.Log.ShowGraph = value
			},
			testCases: []testCase{
				{value: "always", valid: true},
				{value: "never", valid: true},
				{value: "when-maximised", valid: true},

				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Git.Log.WholeGraphBranches",
			setup: func(config *UserConfig, value string) {
				config.Git.Log.WholeGraphBranches = value
			},
			testCases: []testCase{
				{value: "upstream", valid: true},
				{value: "local", valid: true},
				{value: "localAndUpstreams", valid: true},
				{value: "localAndRemote", valid: true},
				{value: "all", valid: true},

				{value: "", valid: false},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Keybindings",
			setup: func(config *UserConfig, value string) {
				config.Keybinding.Universal.Quit = NewKeybinding(value)
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "<disabled>", valid: true},
				{value: "q", valid: true},
				{value: "<c-c>", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "JumpToBlock keybinding",
			setup: func(config *UserConfig, value string) {
				labels := strings.Split(value, ",")
				config.Keybinding.Universal.JumpToBlock = lo.Map(labels, func(label string, _ int) Keybinding {
					return NewKeybinding(label)
				})
			},
			testCases: []testCase{
				// The number of entries no longer has to match the number of side
				// panels, so only the validity of the individual keys matters.
				{value: "1,2,3", valid: true},
				{value: "1,2,3,4,5", valid: true},
				{value: "1,2,3,4,5,6", valid: true},
				{value: "1,2,3,4,invalid", valid: false},
			},
		},
		{
			name: "Custom command keybinding",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:     NewKeybinding(value),
						Command: "echo 'hello'",
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "<disabled>", valid: true},
				{value: "q", valid: true},
				{value: "<c-c>", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Custom command keybinding in sub menu",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:         NewKeybinding("X"),
						Description: "My Custom Commands",
						CommandMenu: []CustomCommand{
							{Key: NewKeybinding(value), Command: "echo 'hello'", Context: "global"},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "<disabled>", valid: true},
				{value: "q", valid: true},
				{value: "<c-c>", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Custom command keybinding in prompt menu",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:         NewKeybinding("X"),
						Description: "My Custom Commands",
						Prompts: []CustomCommandPrompt{
							{
								Options: []CustomCommandMenuOption{
									{Key: NewKeybinding(value)},
								},
							},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "<disabled>", valid: true},
				{value: "q", valid: true},
				{value: "<c-c>", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Custom command output",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Output: value,
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "none", valid: true},
				{value: "terminal", valid: true},
				{value: "log", valid: true},
				{value: "logWithPty", valid: true},
				{value: "popup", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Custom command context",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Context: value,
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "global", valid: true},
				{value: "commits", valid: true},
				{value: "commits, subCommits", valid: true},
				{value: "commits,subCommits", valid: true},
				{value: "invalid_value", valid: false},
				{value: "commits, invalid_value", valid: false},
				// The staging and patch-building panels are gone, so a config that
				// still names their contexts is reported rather than fatal.
				{value: "staging", valid: false},
				{value: "patchBuilding", valid: false},
			},
		},
		{
			name: "Custom command context in a sub menu",
			setup: func(config *UserConfig, value string) {
				config.CustomCommands = []CustomCommand{
					{
						Key: NewKeybinding("X"),
						CommandMenu: []CustomCommand{
							{Key: NewKeybinding("1"), Command: "echo 'hello'", Context: value},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
				{value: "commits", valid: true},
				{value: "invalid_value", valid: false},
			},
		},
		{
			name: "Custom command sub menu",
			setup: func(config *UserConfig, _ string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:         NewKeybinding("X"),
						Description: "My Custom Commands",
						CommandMenu: []CustomCommand{
							{Key: NewKeybinding("1"), Command: "echo 'hello'", Context: "global"},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: true},
			},
		},
		{
			name: "Custom command sub menu",
			setup: func(config *UserConfig, _ string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:     NewKeybinding("X"),
						Context: "global", // context is not allowed for submenus
						CommandMenu: []CustomCommand{
							{Key: NewKeybinding("1"), Command: "echo 'hello'", Context: "global"},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: false},
			},
		},
		{
			name: "Custom command sub menu",
			setup: func(config *UserConfig, _ string) {
				config.CustomCommands = []CustomCommand{
					{
						Key:         NewKeybinding("X"),
						LoadingText: "loading", // other properties are not allowed for submenus (using loadingText as an example)
						CommandMenu: []CustomCommand{
							{Key: NewKeybinding("1"), Command: "echo 'hello'", Context: "global"},
						},
					},
				}
			},
			testCases: []testCase{
				{value: "", valid: false},
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			for _, testCase := range s.testCases {
				config := GetDefaultConfig()
				s.setup(config, testCase.value)
				err := config.Validate()

				if testCase.valid {
					assert.NoError(t, err)
				} else {
					assert.Error(t, err)
				}
			}
		})
	}
}

func TestUserConfigValidate_keybindingErrorMessages(t *testing.T) {
	config := GetDefaultConfig()
	config.Keybinding.Universal.Quit = NewKeybinding("q", "invalid_key")
	assert.ErrorContains(t, config.Validate(),
		"Unrecognized key 'invalid_key' for keybinding 'Universal.Quit[1]'")

	config = GetDefaultConfig()
	config.Keybinding.Universal.JumpToBlock[1] = NewKeybinding("invalid_key")
	assert.ErrorContains(t, config.Validate(),
		"Unrecognized key 'invalid_key' for keybinding 'Universal.JumpToBlock[1][0]'")
}

func TestUserConfigValidate_spinnerFrames(t *testing.T) {
	scenarios := []struct {
		name   string
		frames []string
		valid  bool
	}{
		{name: "empty", frames: []string{}, valid: false},
		{name: "single frame", frames: []string{"|"}, valid: true},
		{name: "all same width", frames: []string{"|", "/", "-", "\\"}, valid: true},
		{name: "all same width, multi-char", frames: []string{".  ", ".. ", "..."}, valid: true},
		{name: "all same width, wide runes", frames: []string{"⠋", "⠙", "⠹"}, valid: true},
		{name: "differing widths", frames: []string{"|", "//"}, valid: false},
		{name: "first differs from rest", frames: []string{"||", "/", "-"}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Gui.Spinner.Frames = s.frames
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestUserConfigValidate_skipHookPrefixes(t *testing.T) {
	scenarios := []struct {
		name     string
		prefixes []string
		valid    bool
	}{
		{name: "no prefixes", prefixes: []string{}, valid: true},
		{name: "one prefix", prefixes: []string{"WIP"}, valid: true},
		{name: "several prefixes", prefixes: []string{"WIP", "fixup!"}, valid: true},
		{name: "empty prefix", prefixes: []string{""}, valid: false},
		{name: "empty prefix among others", prefixes: []string{"WIP", ""}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Git.SkipHookPrefixes = s.prefixes
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestUserConfigValidate_sidePanels(t *testing.T) {
	scenarios := []struct {
		name   string
		panels []SidePanel
		valid  bool
	}{
		{name: "default layout", panels: []SidePanel{{"status"}, {"files", "worktrees", "submodules"}, {"branches", "remotes", "tags"}, {"commits", "reflog"}, {"stash"}}, valid: true},
		{name: "reordered", panels: []SidePanel{{"status"}, {"files"}, {"commits"}, {"branches"}, {"stash"}}, valid: true},
		{name: "hidden stash panel", panels: []SidePanel{{"status"}, {"files"}, {"branches"}, {"commits"}}, valid: true},
		{name: "promoted tab", panels: []SidePanel{{"files", "submodules"}, {"worktrees"}, {"branches"}, {"commits"}}, valid: true},
		{name: "core panels only", panels: []SidePanel{{"files"}, {"branches"}, {"commits"}}, valid: true},
		{name: "empty", panels: []SidePanel{}, valid: false},
		{name: "empty panel", panels: []SidePanel{{"files"}, {"branches"}, {"commits"}, {}}, valid: false},
		{name: "unknown name", panels: []SidePanel{{"files"}, {"branches"}, {"commits"}, {"bogus"}}, valid: false},
		{name: "duplicate within panel", panels: []SidePanel{{"files", "files"}, {"branches"}, {"commits"}}, valid: false},
		{name: "duplicate across panels", panels: []SidePanel{{"files"}, {"branches", "files"}, {"commits"}}, valid: false},
		{name: "missing files", panels: []SidePanel{{"branches"}, {"commits"}}, valid: false},
		{name: "missing branches", panels: []SidePanel{{"files"}, {"commits"}}, valid: false},
		{name: "missing commits", panels: []SidePanel{{"files"}, {"branches"}}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Gui.SidePanels = s.panels
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestUserConfigValidate_diffRenderers(t *testing.T) {
	scenarios := []struct {
		name         string
		diffRenderer DiffRendererConfig
		valid        bool
	}{
		{name: "stdinFilter with type default", diffRenderer: DiffRendererConfig{Command: "delta"}, valid: true},
		{name: "stdinFilter with explicit type", diffRenderer: DiffRendererConfig{Type: "stdinFilter", Command: "delta"}, valid: true},
		{name: "stdinFilter with explicit type", diffRenderer: DiffRendererConfig{Type: "stdinFilter"}, valid: false},
		{name: "stdinFilter with type default without command", diffRenderer: DiffRendererConfig{}, valid: false},
		{name: "stdinFilter with args", diffRenderer: DiffRendererConfig{Type: "stdinFilter", Command: "delta", Args: []string{"-x"}}, valid: false},
		{name: "stdinFilter with a template", diffRenderer: DiffRendererConfig{Command: "delta --width={{width}}{{if gt .width 100}} --side-by-side{{end}}"}, valid: true},
		{name: "stdinFilter with an unknown template variable", diffRenderer: DiffRendererConfig{Command: "delta --width={{.widht}}"}, valid: false},
		{name: "builtin", diffRenderer: DiffRendererConfig{Type: "builtin"}, valid: true},
		{name: "builtin with command", diffRenderer: DiffRendererConfig{Type: "builtin", Command: "delta"}, valid: false},
		{name: "builtin with args", diffRenderer: DiffRendererConfig{Type: "builtin", Args: []string{"-x"}}, valid: false},
		{name: "builtin with line numbers", diffRenderer: DiffRendererConfig{Type: "builtin", LineNumbers: true}, valid: true},
		{name: "stdinFilter with line numbers", diffRenderer: DiffRendererConfig{Command: "delta", LineNumbers: true}, valid: false},
		{name: "stdinFilter with a broken template", diffRenderer: DiffRendererConfig{Command: "delta {{if .width}}"}, valid: false},
		{name: "external diff", diffRenderer: DiffRendererConfig{Type: "extDiff", Command: "difft"}, valid: true},
		{name: "external diff without command", diffRenderer: DiffRendererConfig{Type: "extDiff"}, valid: true},
		{name: "external diff with args", diffRenderer: DiffRendererConfig{Type: "extDiff", Command: "difft", Args: []string{"-x"}}, valid: false},
		{name: "external diff with a template", diffRenderer: DiffRendererConfig{Type: "extDiff", Command: "difft --context={{diffContext}}"}, valid: true},
		{name: "external diff with a variable of stdin filters", diffRenderer: DiffRendererConfig{Type: "extDiff", Command: "difft --width={{columnWidth}}"}, valid: false},
		{name: "raw git", diffRenderer: DiffRendererConfig{Type: "rawGit"}, valid: true},
		{name: "raw git with args", diffRenderer: DiffRendererConfig{Type: "rawGit", Args: []string{"-x"}}, valid: true},
		{name: "raw git with command", diffRenderer: DiffRendererConfig{Type: "rawGit", Command: "delta"}, valid: false},
		{name: "unknown type", diffRenderer: DiffRendererConfig{Type: "unknown"}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Git.DiffRenderers = []DiffRendererConfig{s.diffRenderer}
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestUserConfigValidate_allBranchesLogs(t *testing.T) {
	scenarios := []struct {
		name  string
		logs  []BranchLogConfig
		valid bool
	}{
		{name: "one log", logs: []BranchLogConfig{{CustomLogCommand: "git log --all"}}, valid: true},
		{name: "several logs", logs: []BranchLogConfig{{CustomLogCommand: "git log --all"}, {CustomLogCommand: "git log --all --oneline"}}, valid: true},
		{name: "no logs", logs: []BranchLogConfig{}, valid: false},
		{name: "log without command", logs: []BranchLogConfig{{CustomLogCommand: "git log --all"}, {}}, valid: true},
		{name: "wrapLines with command", logs: []BranchLogConfig{{CustomLogCommand: "git log --all", WrapLines: lo.ToPtr(false)}}, valid: true},
		{name: "wrapLines without command", logs: []BranchLogConfig{{WrapLines: lo.ToPtr(false)}}, valid: false},
		{name: "firstParent without command", logs: []BranchLogConfig{{FirstParent: true}}, valid: true},
		{name: "firstParent with command", logs: []BranchLogConfig{{CustomLogCommand: "git log --all", FirstParent: true}}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Git.AllBranchesLogs = s.logs
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestUserConfigValidate_branchLogs(t *testing.T) {
	scenarios := []struct {
		name  string
		logs  []BranchLogConfig
		valid bool
	}{
		{name: "one log", logs: []BranchLogConfig{{CustomLogCommand: "git log {{branchName}}"}}, valid: true},
		{name: "several logs", logs: []BranchLogConfig{{CustomLogCommand: "git log {{branchName}}"}, {CustomLogCommand: "git log --oneline {{branchName}}"}}, valid: true},
		{name: "no logs", logs: []BranchLogConfig{}, valid: false},
		{name: "log without command", logs: []BranchLogConfig{{CustomLogCommand: "git log {{branchName}}"}, {}}, valid: true},
		{name: "wrapLines with command", logs: []BranchLogConfig{{CustomLogCommand: "git log {{branchName}}", WrapLines: lo.ToPtr(false)}}, valid: true},
		{name: "wrapLines without command", logs: []BranchLogConfig{{WrapLines: lo.ToPtr(false)}}, valid: false},
		{name: "firstParent without command", logs: []BranchLogConfig{{FirstParent: true}}, valid: true},
		{name: "firstParent with command", logs: []BranchLogConfig{{CustomLogCommand: "git log {{branchName}}", FirstParent: true}}, valid: false},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			config.Git.BranchLogs = s.logs
			err := config.Validate()

			if s.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
