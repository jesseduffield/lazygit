package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestKeybindingPlatform(t *testing.T) {
	scenarios := []struct {
		name     string
		envValue string
		expected string
	}{
		{
			name:     "Not set falls back to the host OS",
			envValue: "",
			expected: runtime.GOOS,
		},
		{
			name:     "darwin is honored",
			envValue: "darwin",
			expected: "darwin",
		},
		{
			name:     "linux is honored",
			envValue: "linux",
			expected: "linux",
		},
		{
			name:     "windows is honored",
			envValue: "windows",
			expected: "windows",
		},
		{
			name:     "An unrecognized value falls back to the host OS",
			envValue: "mac",
			expected: runtime.GOOS,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("LAZYGIT_KEYBINDING_PLATFORM", s.envValue)
			assert.Equal(t, s.expected, KeybindingPlatform())
		})
	}
}

func TestMigrationOfRenamedKeys(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty String",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No rename needed",
			input: `foo:
  bar: 5
`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Rename one",
			input: `gui:
  skipUnstageLineWarning: true
`,
			expected: `gui:
  skipDiscardChangeWarning: true
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Renamed 'gui.skipUnstageLineWarning' to 'skipDiscardChangeWarning'"},
		},
		{
			name: "Rename several",
			input: "gui:\n" +
				"  windowSize: half\n" +
				"  skipUnstageLineWarning: true\n" +
				"keybinding:\n" +
				"  universal:\n" +
				"    executeCustomCommand: a\n" +
				"    cyclePagers: b\n" +
				"    cyclePagersReverse: c\n",
			expected: "gui:\n" +
				"  screenMode: half\n" +
				"  skipDiscardChangeWarning: true\n" +
				"keybinding:\n" +
				"  universal:\n" +
				"    executeShellCommand: a\n" +
				"    cycleDiffRenderers: b\n" +
				"    cycleDiffRenderersReverse: c\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Renamed 'gui.skipUnstageLineWarning' to 'skipDiscardChangeWarning'",
				"Renamed 'keybinding.universal.executeCustomCommand' to 'executeShellCommand'",
				"Renamed 'keybinding.universal.cyclePagers' to 'cycleDiffRenderers'",
				"Renamed 'keybinding.universal.cyclePagersReverse' to 'cycleDiffRenderersReverse'",
				"Renamed 'gui.windowSize' to 'screenMode'",
			},
		},
		{
			name: "Rename staging view options",
			input: `gui:
  wrapLinesInStagingView: false
  useHunkModeInStagingView: true
`,
			expected: `gui:
  wrapLinesInDiffView: false
  useHunkModeInDiffView: true
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Renamed 'gui.wrapLinesInStagingView' to 'wrapLinesInDiffView'",
				"Renamed 'gui.useHunkModeInStagingView' to 'useHunkModeInDiffView'",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestMigrationOfMovedKeys(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty String",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No move needed",
			input: `foo:
  bar: 5
`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Move worktree keybinding into the universal section",
			input: `keybinding:
  universal:
    edit: e
  worktrees:
    viewWorktreeOptions: w
`,
			expected: `keybinding:
  universal:
    edit: e
    newWorktree: w
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Moved 'keybinding.worktrees.viewWorktreeOptions' to 'keybinding.universal.newWorktree'"},
		},
		{
			name: "Create the universal section if it doesn't exist",
			input: `keybinding:
  worktrees:
    viewWorktreeOptions: w
`,
			expected: `keybinding:
  universal:
    newWorktree: w
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Moved 'keybinding.worktrees.viewWorktreeOptions' to 'keybinding.universal.newWorktree'"},
		},
		{
			name: "Move author and branch colors into the theme",
			input: `gui:
  authorColors:
    John Smith: red
  theme:
    activeBorderColor:
      - green
  branchColorPatterns:
    ^docs/: blue
`,
			expected: `gui:
  theme:
    activeBorderColor:
      - green
    authorColors:
      John Smith: red
    branchColorPatterns:
      ^docs/: blue
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Moved 'gui.authorColors' to 'gui.theme.authorColors'",
				"Moved 'gui.branchColorPatterns' to 'gui.theme.branchColorPatterns'",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestMigrateNullKeybindingsToDisabled(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty String",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No change needed",
			input: `keybinding:
  universal:
    edit: e
`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Change one",
			input: `keybinding:
  universal:
    edit: null
`,
			expected: `keybinding:
  universal:
    edit: <disabled>
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'null' to '<disabled>' for keybinding 'keybinding.universal.edit'"},
		},
		{
			name: "Change several",
			input: `keybinding:
  universal:
    edit: null
    return: <esc>
    new: null
`,
			expected: `keybinding:
  universal:
    edit: <disabled>
    return: <esc>
    new: <disabled>
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Changed 'null' to '<disabled>' for keybinding 'keybinding.universal.edit'",
				"Changed 'null' to '<disabled>' for keybinding 'keybinding.universal.new'",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestCommitPrefixMigrations(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty String",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Single CommitPrefix Rename",
			input: `git:
  commitPrefix:
     pattern: "^\\w+-\\w+.*"
     replace: '[JIRA $0] '
`,
			expected: `git:
  commitPrefix:
    - pattern: "^\\w+-\\w+.*"
      replace: '[JIRA $0] '
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'git.commitPrefix' to an array of strings"},
		},
		{
			name: "Complicated CommitPrefixes Rename",
			input: `git:
  commitPrefixes:
    foo:
      pattern: "^\\w+-\\w+.*"
      replace: '[OTHER $0] '
    CrazyName!@#$^*&)_-)[[}{f{[]:
      pattern: "^foo.bar*"
      replace: '[FUN $0] '
`,
			expected: `git:
  commitPrefixes:
    foo:
      - pattern: "^\\w+-\\w+.*"
        replace: '[OTHER $0] '
    CrazyName!@#$^*&)_-)[[}{f{[]:
      - pattern: "^foo.bar*"
        replace: '[FUN $0] '
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'git.commitPrefixes' elements to arrays of strings"},
		},
		{
			name:              "Incomplete Configuration",
			input:             "git:",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No changes made when already migrated",
			input: `
git:
   commitPrefix:
    - pattern: "Hello World"
      replace: "Goodbye"
   commitPrefixes:
    foo:
      - pattern: "^\\w+-\\w+.*"
        replace: '[JIRA $0] '`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestCustomCommandsOutputMigration(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty String",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Convert subprocess to output=terminal",
			input: `customCommands:
  - command: echo 'hello'
    subprocess: true
  `,
			expected: `customCommands:
  - command: echo 'hello'
    output: terminal
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'subprocess: true' to 'output: terminal' in custom command"},
		},
		{
			name: "Convert stream to output=log",
			input: `customCommands:
  - command: echo 'hello'
    stream: true
  `,
			expected: `customCommands:
  - command: echo 'hello'
    output: log
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'stream: true' to 'output: log' in custom command"},
		},
		{
			name: "Convert showOutput to output=popup",
			input: `customCommands:
  - command: echo 'hello'
    showOutput: true
  `,
			expected: `customCommands:
  - command: echo 'hello'
    output: popup
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Changed 'showOutput: true' to 'output: popup' in custom command"},
		},
		{
			name: "Subprocess wins over the other two",
			input: `customCommands:
  - command: echo 'hello'
    subprocess: true
    stream: true
    showOutput: true
  `,
			expected: `customCommands:
  - command: echo 'hello'
    output: terminal
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Changed 'subprocess: true' to 'output: terminal' in custom command",
				"Deleted redundant 'stream: true' property in custom command",
				"Deleted redundant 'showOutput: true' property in custom command",
			},
		},
		{
			name: "Stream wins over showOutput",
			input: `customCommands:
  - command: echo 'hello'
    stream: true
    showOutput: true
  `,
			expected: `customCommands:
  - command: echo 'hello'
    output: log
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Changed 'stream: true' to 'output: log' in custom command",
				"Deleted redundant 'showOutput: true' property in custom command",
			},
		},
		{
			name: "Explicitly setting to false doesn't create an output=none key",
			input: `customCommands:
  - command: echo 'hello'
    subprocess: false
    stream: false
    showOutput: false
  `,
			expected: `customCommands:
  - command: echo 'hello'
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Deleted redundant 'subprocess: false' in custom command",
				"Deleted redundant 'stream: false' property in custom command",
				"Deleted redundant 'showOutput: false' property in custom command",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestAllBranchesLogCmdMigrations(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Incomplete Configuration Passes uneventfully",
			input:             "git:",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Single Cmd with no Cmds",
			input: `git:
  allBranchesLogCmd: git log --graph --oneline
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --oneline
    - {}
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Created git.allBranchesLogCmds array containing value of git.allBranchesLogCmd",
				"Removed obsolete git.allBranchesLogCmd",
				"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'",
				"Added lazygit's own log to 'git.allBranchesLogs'",
			},
		},
		{
			name: "Cmd with one existing Cmds",
			input: `git:
  allBranchesLogCmd: git log --graph --oneline
  allBranchesLogCmds:
    - git log --graph --oneline --pretty
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --oneline
    - customLogCommand: git log --graph --oneline --pretty
    - {}
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Prepended git.allBranchesLogCmd value to git.allBranchesLogCmds array",
				"Removed obsolete git.allBranchesLogCmd",
				"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'",
				"Added lazygit's own log to 'git.allBranchesLogs'",
			},
		},
		{
			name: "Only Cmds set",
			input: `git:
  allBranchesLogCmds:
    - git log
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log
    - {}
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'", "Added lazygit's own log to 'git.allBranchesLogs'"},
		},
		{
			name: "Removes Empty Cmd When at end of yaml",
			input: `git:
  allBranchesLogCmds:
    - git log --graph --oneline
  allBranchesLogCmd:
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --oneline
    - {}
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Removed obsolete git.allBranchesLogCmd",
				"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'",
				"Added lazygit's own log to 'git.allBranchesLogs'",
			},
		},
		{
			name: "Migrates when sequence defined inline",
			input: `git:
  allBranchesLogCmds: [foo, bar]
  allBranchesLogCmd: baz
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: baz
    - customLogCommand: foo
    - customLogCommand: bar
    - {}
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Prepended git.allBranchesLogCmd value to git.allBranchesLogCmds array",
				"Removed obsolete git.allBranchesLogCmd",
				"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'",
				"Added lazygit's own log to 'git.allBranchesLogs'",
			},
		},
		{
			name: "Removes Empty Cmd With Keys Afterwards",
			input: `git:
  allBranchesLogCmds:
    - git log --graph --oneline
  allBranchesLogCmd:
  foo: bar
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --oneline
    - {}
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges: []string{
				"Removed obsolete git.allBranchesLogCmd",
				"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'",
				"Added lazygit's own log to 'git.allBranchesLogs'",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestAllBranchesLogCmdsMigration(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "No git section",
			input:             "gui:\n  showIcons: true\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Commands",
			input: `git:
  allBranchesLogCmds:
    - git log --graph --all # mine
    - git log --graph --all --oneline
  foo: bar
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --all # mine
    - customLogCommand: git log --graph --all --oneline
    - {}
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'", "Added lazygit's own log to 'git.allBranchesLogs'"},
		},
		{
			name: "Empty and repeated commands",
			input: `git:
  allBranchesLogCmds:
    - git log --graph --all
    - ""
    - git log --graph --all
    - git log --all
`,
			expected: `git:
  allBranchesLogs:
    - customLogCommand: git log --graph --all
    - customLogCommand: git log --all
    - {}
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'git.allBranchesLogCmds' to 'git.allBranchesLogs'", "Added lazygit's own log to 'git.allBranchesLogs'"},
		},
		{
			name: "No commands",
			input: `git:
  allBranchesLogCmds: []
  foo: bar
`,
			expected: `git:
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Removed 'git.allBranchesLogCmds', which had no commands"},
		},
		{
			name: "Null",
			input: `git:
  allBranchesLogCmds:
  foo: bar
`,
			expected: `git:
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Removed 'git.allBranchesLogCmds', which had no commands"},
		},
		{
			name: "Both keys",
			input: `git:
  allBranchesLogCmds:
    - git log --graph --all
  allBranchesLogs:
    - customLogCommand: git log --all
`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestBranchLogCmdMigration(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "No git section",
			input:             "gui:\n  showIcons: true\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Command",
			input: `git:
  branchLogCmd: git log --graph --oneline {{branchName}} -- # mine
  foo: bar
`,
			expected: `git:
  branchLogs:
    - customLogCommand: git log --graph --oneline {{branchName}} -- # mine
    - {}
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'git.branchLogCmd' to 'git.branchLogs'", "Added lazygit's own log to 'git.branchLogs'"},
		},
		{
			name: "Quoted command",
			input: `git:
  branchLogCmd: "git log --graph --oneline {{branchName}} --"
`,
			expected: `git:
  branchLogs:
    - customLogCommand: "git log --graph --oneline {{branchName}} --"
    - {}
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'git.branchLogCmd' to 'git.branchLogs'", "Added lazygit's own log to 'git.branchLogs'"},
		},
		{
			name: "Empty command",
			input: `git:
  branchLogCmd: ""
  foo: bar
`,
			expected: `git:
  foo: bar
`,
			expectedDidChange: true,
			expectedChanges:   []string{"Removed empty 'git.branchLogCmd'"},
		},
		{
			name: "Both keys",
			input: `git:
  branchLogCmd: git log --graph {{branchName}} --
  branchLogs:
    - customLogCommand: git log {{branchName}} --
`,
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestPagerMigration(t *testing.T) {
	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		// Migrate 'paging' to 'pagers' array
		{
			name:              "Incomplete Configuration Passes uneventfully",
			input:             "git:",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No paging section",
			input: "git:\n" +
				"  autoFetch: true\n",
			expected: "git:\n" +
				"  autoFetch: true\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "paging is not an object",
			input: "git:\n" +
				"  paging: 5\n",
			expected: "git:\n" +
				"  paging: 5\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "pagers is not an array",
			input: "git:\n" +
				"  pagers: 5\n",
			expected: "git:\n" +
				"  pagers: 5\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "paging and pagers coexist",
			input: "git:\n" +
				"  paging:\n" +
				"    pager: delta --dark --paging=never\n" +
				"  pagers:\n" +
				"    - pager: diff-so-fancy\n",
			expected: "git:\n" +
				"  paging:\n" +
				"    pager: delta --dark --paging=never\n" +
				"  diffRenderers:\n" +
				"    - command: diff-so-fancy\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Renamed git.pagers to git.diffRenderers",
				"Renamed 'pager' to 'command' in git pager",
			},
		},
		{
			name: "paging and diffRenderers coexist",
			input: "git:\n" +
				"  paging:\n" +
				"    pager: delta --dark --paging=never\n" +
				"  diffRenderers:\n" +
				"    - command: diff-so-fancy\n",
			expected: "git:\n" +
				"  paging:\n" +
				"    pager: delta --dark --paging=never\n" +
				"  diffRenderers:\n" +
				"    - command: diff-so-fancy\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "pagers and diffRenderers coexist",
			input: "git:\n" +
				"  pagers:\n" +
				"    - pager: delta --dark --paging=never\n" +
				"  diffRenderers:\n" +
				"    - command: diff-so-fancy\n",
			expected: "git:\n" +
				"  pagers:\n" +
				"    - pager: delta --dark --paging=never\n" +
				"  diffRenderers:\n" +
				"    - command: diff-so-fancy\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "paging is moved to diffRenderers array preserving fields and order",
			input: "git:\n" +
				"  paging:\n" +
				"    name: delta\n" +
				"    colorArg: never\n" +
				"    pager: delta --dark --paging=never\n" +
				"  autoFetch: true\n",
			expected: "git:\n" +
				"  diffRenderers:\n" +
				"    - name: delta\n" +
				"      colorArg: never\n" +
				"      command: delta --dark --paging=never\n" +
				"  autoFetch: true\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Moved git.paging object to git.pagers array",
				"Renamed git.pagers to git.diffRenderers",
				"Renamed 'pager' to 'command' in git pager",
			},
		},
		{
			name: "paging is moved to diffRenderers array even if empty",
			input: "git:\n" +
				"  paging: {}\n",
			expected: "git:\n" +
				"  diffRenderers:\n" +
				"    - type: rawGit\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Moved git.paging object to git.pagers array",
				"Renamed git.pagers to git.diffRenderers",
				"Changed git pager without a command to 'type: rawGit'",
			},
		},

		// Migrate 'pagers' array to 'diffRenderers' array
		{
			name: "empty pagers array is renamed",
			input: "git:\n" +
				"  pagers: []\n",
			expected: "git:\n" +
				"  diffRenderers: []\n",
			expectedDidChange: true,
			expectedChanges:   []string{"Renamed git.pagers to git.diffRenderers"},
		},
		{
			name: "pagers array entries are adapted",
			input: "git:\n" +
				"  pagers:\n" +
				"    - name: delta\n" +
				"      colorArg: never\n" +
				"      pager: delta --dark --paging=never\n" +
				"    - name: difft\n" +
				"      colorArg: never\n" +
				"      externalDiffCommand: difft --color=always\n" +
				"    - name: git-config\n" +
				"      colorArg: never\n" +
				"      useExternalDiffGitConfig: TRUE\n" +
				"    - name: git\n" +
				"      colorArg: never\n" +
				"  autoFetch: true\n",
			expected: "git:\n" +
				"  diffRenderers:\n" +
				"    - name: delta\n" +
				"      colorArg: never\n" +
				"      command: delta --dark --paging=never\n" +
				"    - name: difft\n" +
				"      colorArg: never\n" +
				"      command: difft --color=always\n" +
				"      type: extDiff\n" +
				"    - name: git-config\n" +
				"      colorArg: never\n" +
				"      type: extDiff\n" +
				"    - name: git\n" +
				"      colorArg: never\n" +
				"      type: rawGit\n" +
				"  autoFetch: true\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Renamed git.pagers to git.diffRenderers",
				"Renamed 'pager' to 'command' in git pager",
				"Changed 'externalDiffCommand' to 'command' with 'type: extDiff' in git pager",
				"Changed 'useExternalDiffGitConfig: true' to 'type: extDiff' in git pager",
				"Changed git pager without a command to 'type: rawGit'",
			},
		},
		{
			name: "zero-valued mechanism fields do not take precedence and are removed",
			input: "git:\n" +
				"  pagers:\n" +
				"    - pager: delta --dark --paging=never\n" +
				"      externalDiffCommand: null\n" +
				"      useExternalDiffGitConfig: false\n" +
				"    - pager: \"\"\n" +
				"      externalDiffCommand: difft --color=always\n" +
				"      useExternalDiffGitConfig: false\n" +
				"    - pager: null\n" +
				"      externalDiffCommand: \"\"\n" +
				"      useExternalDiffGitConfig: YES\n" +
				"    - pager: \"\"\n" +
				"      externalDiffCommand:\n" +
				"      useExternalDiffGitConfig: false\n" +
				"    - useExternalDiffGitConfig: null\n",
			expected: "git:\n" +
				"  diffRenderers:\n" +
				"    - command: delta --dark --paging=never\n" +
				"    - command: difft --color=always\n" +
				"      type: extDiff\n" +
				"    - type: extDiff\n" +
				"    - type: rawGit\n" +
				"    - type: rawGit\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Renamed git.pagers to git.diffRenderers",
				"Renamed 'pager' to 'command' in git pager",
				"Removed empty 'externalDiffCommand' from git pager",
				"Removed 'useExternalDiffGitConfig: false' from git pager",
				"Changed 'externalDiffCommand' to 'command' with 'type: extDiff' in git pager",
				"Removed empty 'pager' from git pager",
				"Changed 'useExternalDiffGitConfig: true' to 'type: extDiff' in git pager",
				"Changed git pager without a command to 'type: rawGit'",
				"Removed empty 'useExternalDiffGitConfig' from git pager",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestBranchColorsMigration(t *testing.T) {
	moved := "Moved 'gui.branchColorPatterns' to 'gui.theme.branchColorPatterns'"

	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name: "No branchColors",
			input: "gui:\n" +
				"  theme:\n" +
				"    branchColorPatterns:\n" +
				"      '^docs/': blue\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "branchColors is not an object",
			input: "gui:\n" +
				"  branchColors: 5\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "branchColors is converted to patterns",
			input: "gui:\n" +
				"  scrollHeight: 2\n" +
				"  branchColors:\n" +
				"    feature: green\n" +
				"    v1.x: '#ff0000'\n" +
				"    123: red\n" +
				"  mouseEvents: false\n",
			expected: "gui:\n" +
				"  scrollHeight: 2\n" +
				"  mouseEvents: false\n" +
				"  theme:\n" +
				"    branchColorPatterns:\n" +
				"      ^feature(/|$): green\n" +
				"      ^v1\\.x(/|$): '#ff0000'\n" +
				"      ^123(/|$): red\n",
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'gui.branchColors' to 'gui.branchColorPatterns'", moved},
		},
		{
			name: "branchColors is removed if branchColorPatterns is set",
			input: "gui:\n" +
				"  branchColors:\n" +
				"    feature: green\n" +
				"  branchColorPatterns:\n" +
				"    '^docs/': blue\n",
			expected: "gui:\n" +
				"  theme:\n" +
				"    branchColorPatterns:\n" +
				"      '^docs/': blue\n",
			expectedDidChange: true,
			expectedChanges:   []string{"Removed 'gui.branchColors'; it had no effect because 'gui.branchColorPatterns' is set", moved},
		},
		{
			name: "branchColors replaces an empty branchColorPatterns",
			input: "gui:\n" +
				"  branchColorPatterns: {}\n" +
				"  branchColors:\n" +
				"    feature: green\n",
			expected: "gui:\n" +
				"  theme:\n" +
				"    branchColorPatterns:\n" +
				"      ^feature(/|$): green\n",
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'gui.branchColors' to 'gui.branchColorPatterns'", moved},
		},
		{
			name: "branchColors replaces a null branchColorPatterns",
			input: "gui:\n" +
				"  branchColorPatterns:\n" +
				"  branchColors:\n" +
				"    feature: green\n",
			expected: "gui:\n" +
				"  theme:\n" +
				"    branchColorPatterns:\n" +
				"      ^feature(/|$): green\n",
			expectedDidChange: true,
			expectedChanges:   []string{"Converted 'gui.branchColors' to 'gui.branchColorPatterns'", moved},
		},
		{
			name: "branchColors is kept if branchColorPatterns is not an object",
			input: "gui:\n" +
				"  branchColorPatterns: 5\n" +
				"  branchColors:\n" +
				"    feature: green\n",
			expected: "gui:\n" +
				"  branchColors:\n" +
				"    feature: green\n" +
				"  theme:\n" +
				"    branchColorPatterns: 5\n",
			expectedDidChange: true,
			expectedChanges:   []string{moved},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestIgnoredConfigFiles(t *testing.T) {
	dir := t.TempDir()
	loadedPath := filepath.Join(dir, "loaded.yml")
	ignoredPath := filepath.Join(dir, "ignored.yml")
	assert.NoError(t, os.WriteFile(loadedPath, []byte("os:\n  edit: loaded-editor\n"), 0o644))
	assert.NoError(t, os.WriteFile(ignoredPath, []byte("os:\n  edit: ignored-editor\n"), 0o644))

	shouldIgnore := func(path string) bool { return path == ignoredPath }
	appConfig := NewDummyAppConfig()
	err := appConfig.ReloadUserConfigForRepo([]*ConfigFile{
		{Path: loadedPath, Policy: ConfigFilePolicySkipIfMissing, ShouldIgnore: shouldIgnore},
		{Path: ignoredPath, Policy: ConfigFilePolicySkipIfMissing, ShouldIgnore: shouldIgnore},
	})
	assert.NoError(t, err)

	assert.Equal(t, "loaded-editor", appConfig.GetUserConfig().OS.Edit)
	assert.Equal(t, []string{loadedPath}, appConfig.GetUserConfigPaths())
	assert.Equal(t, []string{ignoredPath}, appConfig.GetIgnoredUserConfigPaths())
}

func TestIgnoredConfigFileOnReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	appConfig := NewDummyAppConfig()
	err := appConfig.ReloadUserConfigForRepo([]*ConfigFile{
		{Path: path, Policy: ConfigFilePolicySkipIfMissing, ShouldIgnore: func(string) bool { return true }},
	})
	assert.NoError(t, err)
	assert.Empty(t, appConfig.GetIgnoredUserConfigPaths())

	// A file that appears later is checked too
	assert.NoError(t, os.WriteFile(path, []byte("os:\n  edit: my-editor\n"), 0o644))
	err, didChange := appConfig.ReloadChangedUserConfigFiles()
	assert.NoError(t, err)
	assert.True(t, didChange)
	assert.NotEqual(t, "my-editor", appConfig.GetUserConfig().OS.Edit)
	assert.Equal(t, []string{path}, appConfig.GetIgnoredUserConfigPaths())

	// An ignored file that doesn't change doesn't cause a reload
	err, didChange = appConfig.ReloadChangedUserConfigFiles()
	assert.NoError(t, err)
	assert.False(t, didChange)

	// A deleted file is no longer reported as ignored
	assert.NoError(t, os.Remove(path))
	err, didChange = appConfig.ReloadChangedUserConfigFiles()
	assert.NoError(t, err)
	assert.True(t, didChange)
	assert.Empty(t, appConfig.GetIgnoredUserConfigPaths())
}

func TestBaseAndOverrideConfigFiles(t *testing.T) {
	configDir := useTempConfigDir(t)
	dir := t.TempDir()
	userPath := filepath.Join(configDir, ConfigFilename)
	basePath := filepath.Join(dir, "base.yml")
	repoPath := filepath.Join(dir, "repo.yml")
	overridePath := filepath.Join(dir, "override.yml")

	// Each file sets one setting less than the one before, so the value of each
	// setting shows which file wins.
	writeFile := func(path string, content string) {
		t.Helper()
		assert.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
	writeFile(basePath, "os:\n  edit: base\n  editAtLine: base\n  open: base\n  openLink: base\n")
	writeFile(userPath, "os:\n  editAtLine: user\n  open: user\n  openLink: user\n")
	writeFile(repoPath, "os:\n  open: repo\n  openLink: repo\n")
	writeFile(overridePath, "os:\n  openLink: override\n")

	t.Setenv("LG_BASE_CONFIG_FILE", basePath)
	t.Setenv("LG_OVERRIDE_CONFIG_FILE", overridePath)
	appConfig, err := newAppConfig(t)
	assert.NoError(t, err)

	osSettings := func() []string {
		osConfig := appConfig.GetUserConfig().OS
		return []string{osConfig.Edit, osConfig.EditAtLine, osConfig.Open, osConfig.OpenLink}
	}
	assert.Equal(t, []string{"base", "user", "user", "override"}, osSettings())

	err = appConfig.ReloadUserConfigForRepo([]*ConfigFile{
		{Path: repoPath, Policy: ConfigFilePolicySkipIfMissing},
	})
	assert.NoError(t, err)
	assert.Equal(t, []string{"base", "user", "repo", "override"}, osSettings())

	// Only the user's own config files are offered for editing
	assert.Equal(t, []string{userPath, repoPath}, appConfig.GetUserConfigPaths())

	// Editor integrations may rewrite their files while lazygit is running
	writeFile(overridePath, "os:\n  openLink: changed\n")
	future := time.Now().Add(time.Hour)
	assert.NoError(t, os.Chtimes(overridePath, future, future))
	err, didChange := appConfig.ReloadChangedUserConfigFiles()
	assert.NoError(t, err)
	assert.True(t, didChange)
	assert.Equal(t, []string{"base", "user", "repo", "changed"}, osSettings())
}

func TestSaveGlobalUserConfig(t *testing.T) {
	configDir := useTempConfigDir(t)
	appConfig, err := newAppConfig(t)
	assert.NoError(t, err)

	savedConfig := func() string {
		t.Helper()
		appConfig.SaveGlobalUserConfig()
		content, err := os.ReadFile(filepath.Join(configDir, ConfigFilename))
		assert.NoError(t, err)
		return string(content)
	}

	assert.Equal(t, "{}\n", savedConfig())

	userConfig := appConfig.GetUserConfig()
	userConfig.Gui.Theme.ActiveBorderColor = []string{"red", "bold", "underline"}
	userConfig.Gui.Theme.AuthorColors = map[string]string{"John Smith": "blue"}
	userConfig.Git.AutoFetch = false
	userConfig.Keybinding.Universal.Quit = NewKeybinding("x", "z")
	assert.Equal(t, "gui:\n"+
		"  theme:\n"+
		"    activeBorderColor:\n"+
		"      - red\n"+
		"      - bold\n"+
		"      - underline\n"+
		"    authorColors:\n"+
		"      John Smith: blue\n"+
		"git:\n"+
		"  autoFetch: false\n"+
		"keybinding:\n"+
		"  universal:\n"+
		"    quit: [x, z]\n", savedConfig())
}

func TestSkipHookPrefixMigration(t *testing.T) {
	converted := "Converted 'git.skipHookPrefix' to 'git.skipHookPrefixes'"

	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty input",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "No skipHookPrefix",
			input: "git:\n" +
				"  skipHookPrefixes:\n" +
				"    - WIP\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "skipHookPrefix is converted to a list",
			input: "git:\n" +
				"  autoFetch: false\n" +
				"  skipHookPrefix: WIP # comment\n" +
				"  autoRefresh: false\n",
			expected: "git:\n" +
				"  autoFetch: false\n" +
				"  skipHookPrefixes: # comment\n" +
				"    - WIP\n" +
				"  autoRefresh: false\n",
			expectedDidChange: true,
			expectedChanges:   []string{converted},
		},
		{
			name: "Quoting is kept",
			input: "git:\n" +
				"  skipHookPrefix: \"[WIP]\"\n",
			expected: "git:\n" +
				"  skipHookPrefixes:\n" +
				"    - \"[WIP]\"\n",
			expectedDidChange: true,
			expectedChanges:   []string{converted},
		},
		{
			name: "Empty skipHookPrefix becomes an empty list",
			input: "git:\n" +
				"  skipHookPrefix: \"\"\n",
			expected: "git:\n" +
				"  skipHookPrefixes: []\n",
			expectedDidChange: true,
			expectedChanges:   []string{converted},
		},
		{
			name: "skipHookPrefix is not a string",
			input: "git:\n" +
				"  skipHookPrefix: 5\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "skipHookPrefixes exists already",
			input: "git:\n" +
				"  skipHookPrefix: WIP\n" +
				"  skipHookPrefixes:\n" +
				"    - fixup!\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestDefaultLogOrderMigration(t *testing.T) {
	removed := "Removed obsolete 'git.log.order: default'"

	scenarios := []struct {
		name              string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty input",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Another order is kept",
			input: "git:\n" +
				"  log:\n" +
				"    order: date-order\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "The default order is removed",
			input: "git:\n" +
				"  log:\n" +
				"    order: default\n" +
				"    showGraph: always\n",
			expected: "git:\n" +
				"  log:\n" +
				"    showGraph: always\n",
			expectedDidChange: true,
			expectedChanges:   []string{removed},
		},
		{
			name: "The default order is removed if it is the only key",
			input: "git:\n" +
				"  log:\n" +
				"    order: default\n",
			expected: "git:\n" +
				"  log: {}\n",
			expectedDidChange: true,
			expectedChanges:   []string{removed},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestLegacyAltKeybindingsMigration(t *testing.T) {
	merged := func(alt string, main string) string {
		return "Merged 'keybinding.universal." + alt + "' into 'keybinding.universal." + main + "'"
	}
	added := func(key string, alt string, main string) string {
		return "Added '" + key + "', the former default of 'keybinding.universal." + alt +
			"', to 'keybinding.universal." + main + "'"
	}

	scenarios := []struct {
		name              string
		platform          string
		input             string
		expected          string
		expectedDidChange bool
		expectedChanges   []string
	}{
		{
			name:              "Empty input",
			input:             "",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "A list is kept",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    prevItem: [i, <up>]\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "A single key gets the former default of the -alt field",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    quit: x # comment\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [x, <ctrl+c>] # comment\n",
			expectedDidChange: true,
			expectedChanges:   []string{added("<ctrl+c>", "quit-alt1", "quit")},
		},
		{
			name: "A single key gets the former defaults of two -alt fields",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    scrollDownMain: '<c-f>'\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    scrollDownMain: ['<c-f>', J, <ctrl+d>]\n",
			expectedDidChange: true,
			expectedChanges: []string{
				added("J", "scrollDownMain-alt1", "scrollDownMain"),
				added("<ctrl+d>", "scrollDownMain-alt2", "scrollDownMain"),
			},
		},
		{
			name: "A disabled keybinding keeps the former default of the -alt field",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    prevItem: <disabled>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    prevItem: k\n",
			expectedDidChange: true,
			expectedChanges:   []string{added("k", "prevItem-alt", "prevItem")},
		},
		{
			name: "An -alt field is merged into a single key",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    prevItem: i\n" +
				"    nextItem: [k, <down>]\n" +
				"    prevItem-alt: u\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    prevItem: [i, u]\n" +
				"    nextItem: [k, <down>]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("prevItem-alt", "prevItem")},
		},
		{
			name: "An -alt field is merged into a list, which keeps its style",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem:\n" +
				"      - e\n" +
				"      - <down>\n" +
				"    nextItem-alt: n\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem:\n" +
				"      - e\n" +
				"      - <down>\n" +
				"      - n\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("nextItem-alt", "nextItem")},
		},
		{
			name: "An -alt field that is a list is merged",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    quit-alt1: [<ctrl+c>, x]\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [q, <ctrl+c>, x]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("quit-alt1", "quit")},
		},
		{
			name: "Keys are not repeated",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [q, <ctrl+c>]\n" +
				"    quit-alt1: <ctrl+c>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [q, <ctrl+c>]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("quit-alt1", "quit")},
		},
		{
			name: "Keys are not repeated if they have different labels",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [q, <c-c>]\n" +
				"    quit-alt1: <ctrl+c>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    quit: [q, <c-c>]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("quit-alt1", "quit")},
		},
		{
			name: "A single key that is the former default of the -alt field is kept",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    quit: <c-c>\n",
			expectedDidChange: false,
			expectedChanges:   []string{},
		},
		{
			name: "Without the main keybinding, its default key is used, and it takes the place of the -alt field",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    nextMatch: '='\n" +
				"    prevItem-alt: 'u' # comment\n" +
				"    prevMatch: '-'\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    nextMatch: '='\n" +
				"    prevItem: [<up>, 'u'] # comment\n" +
				"    prevMatch: '-'\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("prevItem-alt", "prevItem")},
		},
		{
			name: "A disabled -alt field leaves the default key of the main keybinding",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem-alt: <disabled>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem: <down>\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("nextItem-alt", "nextItem")},
		},
		{
			name: "A null -alt field is disabled",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem-alt: null\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    nextItem: <down>\n",
			expectedDidChange: true,
			expectedChanges: []string{
				"Changed 'null' to '<disabled>' for keybinding 'keybinding.universal.nextItem-alt'",
				merged("nextItem-alt", "nextItem"),
			},
		},
		{
			name: "One of two -alt fields",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    prevBlock-alt: n\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    prevBlock: [<left>, n, <backtab>]\n",
			expectedDidChange: true,
			expectedChanges: []string{
				merged("prevBlock-alt", "prevBlock"),
				added("<backtab>", "prevBlock-alt2", "prevBlock"),
			},
		},
		{
			name: "Two -alt fields",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    scrollUpMain-alt1: U\n" +
				"    undo: l\n" +
				"    scrollUpMain-alt2: <c-u>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    scrollUpMain: [<pgup>, U, <c-u>]\n" +
				"    undo: l\n",
			expectedDidChange: true,
			expectedChanges: []string{
				merged("scrollUpMain-alt1", "scrollUpMain"),
				merged("scrollUpMain-alt2", "scrollUpMain"),
			},
		},
		{
			name: "Keys are quoted if needed",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    gotoBottom-alt: G\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    gotoBottom: ['>', G]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("gotoBottom-alt", "gotoBottom")},
		},
		{
			name:     "The default key of the main keybinding depends on the platform",
			platform: "darwin",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    confirmInEditor-alt: <c-y>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    confirmInEditor: [<meta+enter>, <c-y>]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("confirmInEditor-alt", "confirmInEditor")},
		},
		{
			name:     "The default key of the main keybinding on other platforms",
			platform: "linux",
			input: "keybinding:\n" +
				"  universal:\n" +
				"    confirmInEditor-alt: <c-y>\n",
			expected: "keybinding:\n" +
				"  universal:\n" +
				"    confirmInEditor: [<ctrl+enter>, <c-y>]\n",
			expectedDidChange: true,
			expectedChanges:   []string{merged("confirmInEditor-alt", "confirmInEditor")},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("LAZYGIT_KEYBINDING_PLATFORM", s.platform)
			changes := NewChangesSet()
			actual, didChange, err := computeMigratedConfig("path doesn't matter", []byte(s.input), changes)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedDidChange, didChange)
			if didChange {
				assert.Equal(t, s.expected, string(actual))
			}
			assert.Equal(t, s.expectedChanges, changes.ToSliceFromOldest())
		})
	}
}

func TestKeybindingListReplacesDefaultKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	assert.NoError(t, os.WriteFile(path, []byte("keybinding:\n"+
		"  universal:\n"+
		"    prevItem: [i, <up>]\n"+
		"    nextItem: [k, <down>]\n"), 0o644))

	userConfig, err := loadUserConfigWithDefaults([]*ConfigFile{
		{Path: path, Policy: ConfigFilePolicyErrorIfMissing},
	}, true)
	assert.NoError(t, err)

	universal := userConfig.Keybinding.Universal
	assert.Equal(t,
		[][]string{{"i", "<up>"}, {"k", "<down>"}},
		[][]string{universal.PrevItem.Keys, universal.NextItem.Keys})
}
