package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestCommitRewordCommit(t *testing.T) {
	type scenario struct {
		testName    string
		runner      *oscommands.FakeCmdObjRunner
		summary     string
		description string
	}
	scenarios := []scenario{
		{
			"Single line reword",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"commit", "--allow-empty", "--amend", "--only", "-m", "test"}, "", nil),
			"test",
			"",
		},
		{
			"Multi line reword",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"commit", "--allow-empty", "--amend", "--only", "-m", "test", "-m", "line 2\nline 3"}, "", nil),
			"test",
			"line 2\nline 3",
		},
		{
			"Empty reword",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"commit", "--allow-empty", "--amend", "--only", "-m", "", "--allow-empty-message"}, "", nil),
			"",
			"",
		},
	}
	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildCommitCommands(commonDeps{runner: s.runner})

			assert.NoError(t, instance.RewordLastCommit(s.summary, s.description).Run())
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestCommitResetToCommit(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"reset", "--hard", "78976bc"}, "", nil)

	instance := buildCommitCommands(commonDeps{runner: runner})

	assert.NoError(t, instance.ResetToCommit("78976bc", "hard", []string{}))
	runner.CheckForMissingCalls()
}

func TestCommitCommitCmdObj(t *testing.T) {
	type scenario struct {
		testName               string
		summary                string
		forceSkipHooks         bool
		description            string
		configSignoff          bool
		configSkipHookPrefixes []string
		expectedArgs           []string
	}

	scenarios := []scenario{
		{
			testName:               "Commit",
			summary:                "test",
			forceSkipHooks:         false,
			configSignoff:          false,
			configSkipHookPrefixes: []string{},
			expectedArgs:           []string{"commit", "-m", "test"},
		},
		{
			testName:               "Commit with --no-verify flag < only prefix",
			summary:                "WIP: test",
			forceSkipHooks:         false,
			configSignoff:          false,
			configSkipHookPrefixes: []string{"WIP"},
			expectedArgs:           []string{"commit", "--no-verify", "-m", "WIP: test"},
		},
		{
			testName:               "Commit with --no-verify flag < skip flag and prefix",
			summary:                "WIP: test",
			forceSkipHooks:         true,
			configSignoff:          false,
			configSkipHookPrefixes: []string{"WIP"},
			expectedArgs:           []string{"commit", "--no-verify", "-m", "WIP: test"},
		},
		{
			testName:               "Commit with --no-verify flag < skip flag no prefix",
			summary:                "test",
			forceSkipHooks:         true,
			configSignoff:          false,
			configSkipHookPrefixes: []string{"WIP"},
			expectedArgs:           []string{"commit", "--no-verify", "-m", "test"},
		},
		{
			testName:               "Commit with multiline message",
			summary:                "line1",
			forceSkipHooks:         false,
			description:            "line2",
			configSignoff:          false,
			configSkipHookPrefixes: []string{},
			expectedArgs:           []string{"commit", "-m", "line1", "-m", "line2"},
		},
		{
			testName:               "Commit with signoff",
			summary:                "test",
			forceSkipHooks:         false,
			configSignoff:          true,
			configSkipHookPrefixes: []string{},
			expectedArgs:           []string{"commit", "--signoff", "-m", "test"},
		},
		{
			testName:               "Commit with signoff and no-verify",
			summary:                "WIP: test",
			forceSkipHooks:         true,
			configSignoff:          true,
			configSkipHookPrefixes: []string{"WIP"},
			expectedArgs:           []string{"commit", "--no-verify", "--signoff", "-m", "WIP: test"},
		},
		{
			testName:             "Commit with empty message",
			summary:              "",
			forceSkipHooks:       false,
			configSignoff:        false,
			configSkipHookPrefix: "",
			expectedArgs:         []string{"commit", "-m", "", "--allow-empty-message"},
		},
		{
			testName:             "Commit with whitespace-only message",
			summary:              "  ",
			forceSkipHooks:       false,
			configSignoff:        false,
			configSkipHookPrefix: "",
			expectedArgs:         []string{"commit", "-m", "  ", "--allow-empty-message"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Git.Commit.SignOff = s.configSignoff
			userConfig.Git.SkipHookPrefixes = s.configSkipHookPrefixes

			runner := oscommands.NewFakeRunner(t).ExpectGitArgs(s.expectedArgs, "", nil)
			instance := buildCommitCommands(commonDeps{userConfig: userConfig, runner: runner})

			assert.NoError(t, instance.CommitCmdObj(s.summary, s.description, s.forceSkipHooks).Run())
			runner.CheckForMissingCalls()
		})
	}
}

func TestCommitShouldSkipHooks(t *testing.T) {
	type scenario struct {
		testName               string
		configSkipHookPrefixes []string
		summary                string
		description            string
		expected               bool
	}

	scenarios := []scenario{
		{
			testName:               "No prefix configured",
			configSkipHookPrefixes: []string{},
			summary:                "WIP: test",
			expected:               false,
		},
		{
			testName:               "Summary starts with prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "WIP: test",
			expected:               true,
		},
		{
			testName:               "Summary doesn't start with prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "test WIP",
			expected:               false,
		},
		{
			testName:               "Summary starts with second prefix",
			configSkipHookPrefixes: []string{"WIP", "fixup!"},
			summary:                "fixup! test",
			expected:               true,
		},
		{
			testName:               "fixup! commit for a commit with prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "fixup! WIP: test",
			expected:               true,
		},
		{
			testName:               "squash! commit for a commit with prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "squash! WIP: test",
			expected:               true,
		},
		{
			testName:               "Repeated fixup! prefixes",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "fixup! squash! WIP: test",
			expected:               true,
		},
		{
			testName:               "fixup! commit for a commit without prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "fixup! test",
			expected:               false,
		},
		{
			testName:               "fixup! commit when the prefix is fixup!",
			configSkipHookPrefixes: []string{"fixup!"},
			summary:                "fixup! test",
			expected:               true,
		},
		{
			testName:               "amend! commit that gives a commit the prefix",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "amend! test",
			description:            "WIP: test",
			expected:               true,
		},
		{
			testName:               "amend! commit that removes the prefix of a commit",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "amend! WIP: test",
			description:            "test\n\nWIP: more",
			expected:               false,
		},
		{
			testName:               "amend! commit description with leading blank line",
			configSkipHookPrefixes: []string{"WIP"},
			summary:                "amend! test",
			description:            "\nWIP: test",
			expected:               true,
		},
		{
			testName:               "amend! commit when the prefix is amend!",
			configSkipHookPrefixes: []string{"amend!"},
			summary:                "amend! test",
			description:            "test",
			expected:               true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Git.SkipHookPrefixes = s.configSkipHookPrefixes
			instance := buildCommitCommands(commonDeps{userConfig: userConfig})

			assert.Equal(t, s.expected, instance.ShouldSkipHooks(s.summary, s.description))
		})
	}
}

func TestCommitCommitEditorCmdObj(t *testing.T) {
	type scenario struct {
		testName      string
		configSignoff bool
		expected      []string
	}

	scenarios := []scenario{
		{
			testName:      "Commit using editor",
			configSignoff: false,
			expected:      []string{"commit"},
		},
		{
			testName:      "Commit with --signoff",
			configSignoff: true,
			expected:      []string{"commit", "--signoff"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Git.Commit.SignOff = s.configSignoff

			runner := oscommands.NewFakeRunner(t).ExpectGitArgs(s.expected, "", nil)
			instance := buildCommitCommands(commonDeps{userConfig: userConfig, runner: runner})

			assert.NoError(t, instance.CommitEditorCmdObj().Run())
			runner.CheckForMissingCalls()
		})
	}
}

func TestCommitCreateFixupCommit(t *testing.T) {
	type scenario struct {
		testName               string
		hash                   string
		subject                string
		configSkipHookPrefixes []string
		runner                 *oscommands.FakeCmdObjRunner
		test                   func(error)
	}

	scenarios := []scenario{
		{
			testName:               "valid case",
			hash:                   "12345",
			subject:                "subject",
			configSkipHookPrefixes: []string{"WIP"},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "--fixup=12345"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			testName:               "commit with skip-hook prefix",
			hash:                   "12345",
			subject:                "WIP subject",
			configSkipHookPrefixes: []string{"WIP"},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "--no-verify", "--fixup=12345"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			testName:               "skip-hook prefix fixup!",
			hash:                   "12345",
			subject:                "subject",
			configSkipHookPrefixes: []string{"fixup!"},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "--no-verify", "--fixup=12345"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Git.SkipHookPrefixes = s.configSkipHookPrefixes
			instance := buildCommitCommands(commonDeps{userConfig: userConfig, runner: s.runner})
			commit := models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: s.hash, Name: s.subject})
			s.test(instance.CreateFixupCommit(commit))
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestCommitCreateAmendCommit(t *testing.T) {
	type scenario struct {
		testName           string
		originalSubject    string
		newSubject         string
		newDescription     string
		includeFileChanges bool
		runner             *oscommands.FakeCmdObjRunner
	}

	scenarios := []scenario{
		{
			testName:           "subject only",
			originalSubject:    "original subject",
			newSubject:         "new subject",
			newDescription:     "",
			includeFileChanges: true,
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "-m", "amend! original subject", "-m", "new subject"}, "", nil),
		},
		{
			testName:           "subject and description",
			originalSubject:    "original subject",
			newSubject:         "new subject",
			newDescription:     "new description",
			includeFileChanges: true,
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "-m", "amend! original subject", "-m", "new subject\n\nnew description"}, "", nil),
		},
		{
			testName:           "new subject with skip-hook prefix",
			originalSubject:    "original subject",
			newSubject:         "WIP new subject",
			newDescription:     "",
			includeFileChanges: true,
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "--no-verify", "-m", "amend! original subject", "-m", "WIP new subject"}, "", nil),
		},
		{
			testName:           "without file changes",
			originalSubject:    "original subject",
			newSubject:         "new subject",
			newDescription:     "",
			includeFileChanges: false,
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"commit", "-m", "amend! original subject", "-m", "new subject", "--only", "--allow-empty"}, "", nil),
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildCommitCommands(commonDeps{runner: s.runner})
			err := instance.CreateAmendCommit(s.originalSubject, s.newSubject, s.newDescription, s.includeFileChanges)
			assert.NoError(t, err)
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestCommitShowCmdObj(t *testing.T) {
	type scenario struct {
		testName            string
		reverse             bool
		filterPaths         []string
		contextSize         uint64
		similarityThreshold int
		ignoreWhitespace    bool
		diffRendererConfig  *config.DiffRendererConfig
		expected            []string
	}

	scenarios := []scenario{
		{
			testName:            "Default case without filter path",
			filterPaths:         []string{},
			contextSize:         3,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=3", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
		{
			testName:            "Default case with filter path",
			filterPaths:         []string{"file.txt"},
			contextSize:         3,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=3", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--", "file.txt"},
		},
		{
			testName:            "Show diff the other way round",
			reverse:             true,
			filterPaths:         []string{},
			contextSize:         3,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=3", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "-R", "1234567890", "--"},
		},
		{
			testName:            "Show diff with custom context size",
			filterPaths:         []string{},
			contextSize:         77,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=77", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
		{
			testName:            "Show diff with custom similarity threshold",
			filterPaths:         []string{},
			contextSize:         3,
			similarityThreshold: 33,
			ignoreWhitespace:    false,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=3", "--find-renames=33%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
		{
			testName:            "Show diff, ignoring whitespace",
			filterPaths:         []string{},
			contextSize:         77,
			similarityThreshold: 50,
			ignoreWhitespace:    true,
			diffRendererConfig:  nil,
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--no-ext-diff", "--unified=77", "--ignore-all-space", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
		{
			testName:            "Show diff with external diff command",
			filterPaths:         []string{},
			contextSize:         3,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  &config.DiffRendererConfig{Type: "extDiff", Command: "difft --color=always"},
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--ext-diff", "--unified=3", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
		{
			testName:            "Show diff using git's external diff config",
			filterPaths:         []string{},
			contextSize:         3,
			similarityThreshold: 50,
			ignoreWhitespace:    false,
			diffRendererConfig:  &config.DiffRendererConfig{Type: "extDiff"},
			expected:            []string{"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false", "show", "--ext-diff", "--unified=3", "--find-renames=50%", "--submodule", "--color=always", "--stat", "--decorate", "-p", "1234567890", "--"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			if s.diffRendererConfig != nil {
				userConfig.Git.DiffRenderers = []config.DiffRendererConfig{*s.diffRendererConfig}
			}
			userConfig.Git.IgnoreWhitespaceInDiffView = s.ignoreWhitespace
			userConfig.Git.DiffContextSize = s.contextSize
			userConfig.Git.RenameSimilarityThreshold = s.similarityThreshold

			runner := oscommands.NewFakeRunner(t).ExpectGitArgs(s.expected, "", nil)
			repoPaths := RepoPaths{
				worktreePath: "/path/to/worktree",
			}
			instance := buildCommitCommands(commonDeps{userConfig: userConfig, runner: runner, repoPaths: &repoPaths})

			assert.NoError(t, instance.ShowCmdObj("1234567890", s.reverse, s.filterPaths, DiffModeRendered).Run())
			runner.CheckForMissingCalls()
		})
	}
}

func TestCommitShowLinesCmdObj(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs([]string{
		"-C", "/path/to/worktree", "-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false",
		"log", "--no-ext-diff", "--unified=3", "--find-renames=50%", "--color=always", "--decorate",
		"-L3,5:dir/file.txt", "-L10,10:dir/file.txt", "-1", "1234567890",
	}, "", nil)
	repoPaths := RepoPaths{
		worktreePath: "/path/to/worktree",
	}
	instance := buildCommitCommands(commonDeps{runner: runner, repoPaths: &repoPaths})

	ranges := []models.LineRange{{Start: 3, End: 5}, {Start: 10, End: 10}}
	assert.NoError(t, instance.ShowLinesCmdObj("1234567890", "dir/file.txt", ranges, DiffModeRendered).Run())
	runner.CheckForMissingCalls()
}

func TestGetCommitMsg(t *testing.T) {
	type scenario struct {
		testName       string
		input          string
		expectedOutput string
	}
	scenarios := []scenario{
		{
			"empty",
			``,
			``,
		},
		{
			"no line breaks (single line)",
			`use generics to DRY up context code`,
			`use generics to DRY up context code`,
		},
		{
			"with line breaks",
			`Merge pull request #1750 from mark2185/fix-issue-template

'git-rev parse' should be 'git rev-parse'`,
			`Merge pull request #1750 from mark2185/fix-issue-template

'git-rev parse' should be 'git rev-parse'`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildCommitCommands(commonDeps{
				runner: oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"-c", "log.showsignature=false", "log", "--format=%B", "--max-count=1", "deadbeef"}, s.input, nil),
			})

			output, err := instance.GetCommitMessage("deadbeef")

			assert.NoError(t, err)

			assert.Equal(t, s.expectedOutput, output)
		})
	}
}

func TestGetCommitMessageFromHistory(t *testing.T) {
	type scenario struct {
		testName string
		runner   *oscommands.FakeCmdObjRunner
		test     func(string, error)
	}
	scenarios := []scenario{
		{
			"Empty message",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"log", "-1", "--skip=2", "--pretty=%H"}, "", nil).ExpectGitArgs([]string{"-c", "log.showsignature=false", "log", "--format=%B", "--max-count=1"}, "", nil),
			func(output string, err error) {
				assert.Error(t, err)
			},
		},
		{
			"Default case to retrieve a commit in history",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"log", "-1", "--skip=2", "--pretty=%H"}, "hash3 \n", nil).ExpectGitArgs([]string{"-c", "log.showsignature=false", "log", "--format=%B", "--max-count=1", "hash3"}, `use generics to DRY up context code`, nil),
			func(output string, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "use generics to DRY up context code", output)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildCommitCommands(commonDeps{runner: s.runner})

			output, err := instance.GetCommitMessageFromHistory(2)

			s.test(output, err)
		})
	}
}

func TestAddCoAuthorToMessage(t *testing.T) {
	scenarios := []struct {
		name           string
		message        string
		expectedResult string
	}{
		{
			// This never happens, I think it isn't possible to create a commit
			// with an empty message. Just including it for completeness.
			name:           "Empty message",
			message:        "",
			expectedResult: "\n\nCo-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Just a subject, no body",
			message:        "Subject",
			expectedResult: "Subject\n\nCo-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Subject and body",
			message:        "Subject\n\nBody",
			expectedResult: "Subject\n\nBody\n\nCo-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Body already ending with a Co-authored-by line",
			message:        "Subject\n\nBody\n\nCo-authored-by: Jane Smith <jane@smith.com>",
			expectedResult: "Subject\n\nBody\n\nCo-authored-by: Jane Smith <jane@smith.com>\nCo-authored-by: John Doe <john@doe.com>",
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			result := AddCoAuthorToMessage(s.message, "John Doe <john@doe.com>")
			assert.Equal(t, s.expectedResult, result)
		})
	}
}

func TestAddCoAuthorToDescription(t *testing.T) {
	scenarios := []struct {
		name           string
		description    string
		expectedResult string
	}{
		{
			name:           "Empty description",
			description:    "",
			expectedResult: "Co-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Non-empty description",
			description:    "Body",
			expectedResult: "Body\n\nCo-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Description already ending with a Co-authored-by line",
			description:    "Body\n\nCo-authored-by: Jane Smith <jane@smith.com>",
			expectedResult: "Body\n\nCo-authored-by: Jane Smith <jane@smith.com>\nCo-authored-by: John Doe <john@doe.com>",
		},
		{
			name:           "Description with trailing newlines",
			description:    "Body\n\n",
			expectedResult: "Body\n\nCo-authored-by: John Doe <john@doe.com>",
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			result := AddCoAuthorToDescription(s.description, "John Doe <john@doe.com>")
			assert.Equal(t, s.expectedResult, result)
		})
	}
}

func TestIsFixupCommit(t *testing.T) {
	scenarios := []struct {
		subject                string
		expectedTrimmedSubject string
		expectedIsFixup        bool
	}{
		{
			subject:                "Bla",
			expectedTrimmedSubject: "Bla",
			expectedIsFixup:        false,
		},
		{
			subject:                "fixup Bla",
			expectedTrimmedSubject: "fixup Bla",
			expectedIsFixup:        false,
		},
		{
			subject:                "fixup! Bla",
			expectedTrimmedSubject: "Bla",
			expectedIsFixup:        true,
		},
		{
			subject:                "fixup! fixup! Bla",
			expectedTrimmedSubject: "Bla",
			expectedIsFixup:        true,
		},
		{
			subject:                "amend! squash! Bla",
			expectedTrimmedSubject: "Bla",
			expectedIsFixup:        true,
		},
		{
			subject:                "fixup!",
			expectedTrimmedSubject: "fixup!",
			expectedIsFixup:        false,
		},
	}
	for _, s := range scenarios {
		t.Run(s.subject, func(t *testing.T) {
			trimmedSubject, isFixupCommit := IsFixupCommit(s.subject)
			assert.Equal(t, s.expectedTrimmedSubject, trimmedSubject)
			assert.Equal(t, s.expectedIsFixup, isFixupCommit)
		})
	}
}
