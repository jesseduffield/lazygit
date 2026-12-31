package git_commands

import (
	"testing"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestBranchGetCommitDifferences(t *testing.T) {
	type scenario struct {
		testName          string
		runner            *oscommands.FakeCmdObjRunner
		expectedPushables string
		expectedPullables string
	}

	scenarios := []scenario{
		{
			"Can't retrieve pushable count",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "@{u}..HEAD", "--count"}, "", errors.New("error")),
			"?", "?",
		},
		{
			"Can't retrieve pullable count",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "@{u}..HEAD", "--count"}, "1\n", nil).
				ExpectGitArgs([]string{"rev-list", "HEAD..@{u}", "--count"}, "", errors.New("error")),
			"?", "?",
		},
		{
			"Retrieve pullable and pushable count",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "@{u}..HEAD", "--count"}, "1\n", nil).
				ExpectGitArgs([]string{"rev-list", "HEAD..@{u}", "--count"}, "2\n", nil),
			"1", "2",
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildBranchCommands(commonDeps{runner: s.runner})
			pushables, pullables := instance.GetCommitDifferences("HEAD", "@{u}")
			assert.EqualValues(t, s.expectedPushables, pushables)
			assert.EqualValues(t, s.expectedPullables, pullables)
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestBranchNewBranch(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"checkout", "-b", "test", "refs/heads/master"}, "", nil)
	instance := buildBranchCommands(commonDeps{runner: runner})

	assert.NoError(t, instance.New("test", "refs/heads/master"))
	runner.CheckForMissingCalls()
}

func TestBranchDeleteBranch(t *testing.T) {
	type scenario struct {
		testName    string
		branchNames []string
		force       bool
		runner      *oscommands.FakeCmdObjRunner
		test        func(error)
	}

	scenarios := []scenario{
		{
			"Delete a branch",
			[]string{"test"},
			false,
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"branch", "-d", "test"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			"Delete multiple branches",
			[]string{"test1", "test2", "test3"},
			false,
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"branch", "-d", "test1", "test2", "test3"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			"Force delete a branch",
			[]string{"test"},
			true,
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"branch", "-D", "test"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			"Force delete multiple branches",
			[]string{"test1", "test2", "test3"},
			true,
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"branch", "-D", "test1", "test2", "test3"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildBranchCommands(commonDeps{runner: s.runner})

			s.test(instance.LocalDelete(s.branchNames, s.force))
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestBranchMerge(t *testing.T) {
	scenarios := []struct {
		testName   string
		userConfig *config.UserConfig
		variant    MergeVariant
		branchName string
		expected   []string
	}{
		{
			testName:   "basic",
			userConfig: &config.UserConfig{},
			variant:    MERGE_VARIANT_REGULAR,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "mybranch"},
		},
		{
			testName: "merging args",
			userConfig: &config.UserConfig{
				Git: config.GitConfig{
					Merging: config.MergingConfig{
						Args: "--merging-args", // it's up to the user what they put here
					},
				},
			},
			variant:    MERGE_VARIANT_REGULAR,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "--merging-args", "mybranch"},
		},
		{
			testName: "multiple merging args",
			userConfig: &config.UserConfig{
				Git: config.GitConfig{
					Merging: config.MergingConfig{
						Args: "--arg1 --arg2", // it's up to the user what they put here
					},
				},
			},
			variant:    MERGE_VARIANT_REGULAR,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "--arg1", "--arg2", "mybranch"},
		},
		{
			testName:   "fast-forward merge",
			userConfig: &config.UserConfig{},
			variant:    MERGE_VARIANT_FAST_FORWARD,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "--ff", "mybranch"},
		},
		{
			testName:   "non-fast-forward merge",
			userConfig: &config.UserConfig{},
			variant:    MERGE_VARIANT_NON_FAST_FORWARD,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "--no-ff", "mybranch"},
		},
		{
			testName:   "squash merge",
			userConfig: &config.UserConfig{},
			variant:    MERGE_VARIANT_SQUASH,
			branchName: "mybranch",
			expected:   []string{"merge", "--no-edit", "--squash", "--ff", "mybranch"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			runner := oscommands.NewFakeRunner(t).
				ExpectGitArgs(s.expected, "", nil)
			instance := buildBranchCommands(commonDeps{runner: runner, userConfig: s.userConfig})

			assert.NoError(t, instance.Merge(s.branchName, s.variant))
			runner.CheckForMissingCalls()
		})
	}
}

func TestBranchCheckout(t *testing.T) {
	type scenario struct {
		testName string
		runner   *oscommands.FakeCmdObjRunner
		test     func(error)
		force    bool
		merge    bool
	}

	scenarios := []scenario{
		{
			"Checkout",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"checkout", "test"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
			false,
			false,
		},
		{
			"Checkout forced",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"checkout", "--force", "test"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
			true,
			false,
		},
		{
			"Checkout with merge",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"checkout", "--merge", "test"}, "", nil),
			func(err error) {
				assert.NoError(t, err)
			},
			false,
			true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildBranchCommands(commonDeps{runner: s.runner})
			s.test(instance.Checkout("test", CheckoutOptions{Force: s.force, Merge: s.merge}))
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestBranchGetBranchGraph(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs([]string{
		"log", "--graph", "--oneline", "test", "--",
	}, "", nil)
	instance := buildBranchCommands(commonDeps{runner: runner})
	log := config.BranchLogConfig{CustomLogCommand: "git log --graph --oneline {{branchName}} --"}
	err := instance.BranchLogCmdObj(log, "test").Run()
	assert.NoError(t, err)
}

func TestBranchGetAllBranchGraph(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs([]string{
		"log", "--graph", "--all", "--oneline",
	}, "", nil)
	instance := buildBranchCommands(commonDeps{runner: runner})
	log := config.BranchLogConfig{CustomLogCommand: "git log --graph --all --oneline"}
	err := instance.AllBranchesLogCmdObj(log).Run()
	assert.NoError(t, err)
}

func TestBranchCurrentBranchInfo(t *testing.T) {
	type scenario struct {
		testName string
		runner   *oscommands.FakeCmdObjRunner
		test     func(BranchInfo, error)
	}

	scenarios := []scenario{
		{
			"says we are on the master branch if we are",
			oscommands.NewFakeRunner(t).ExpectGitArgs([]string{"symbolic-ref", "--short", "HEAD"}, "master", nil),
			func(info BranchInfo, err error) {
				assert.NoError(t, err)
				assert.EqualValues(t, "master", info.RefName)
				assert.EqualValues(t, "master", info.DisplayName)
				assert.False(t, info.DetachedHead)
			},
		},
		{
			"falls back to git `git branch --points-at=HEAD` if symbolic-ref fails",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"symbolic-ref", "--short", "HEAD"}, "", errors.New("error")).
				ExpectGitArgs([]string{"branch", "--points-at=HEAD", "--format=%(HEAD)%00%(objectname)%00%(refname)%00%(contents:subject)"},
					"*\x006f71c57a8d4bd6c11399c3f55f42c815527a73a4\x00(HEAD detached at 6f71c57a)\x00Some subject\n", nil),
			func(info BranchInfo, err error) {
				assert.NoError(t, err)
				assert.EqualValues(t, "6f71c57a8d4bd6c11399c3f55f42c815527a73a4", info.RefName)
				assert.EqualValues(t, "(HEAD detached at 6f71c57a)", info.DisplayName)
				assert.True(t, info.DetachedHead)
				assert.EqualValues(t, "Some subject", info.Subject)
			},
		},
		{
			"handles a detached head (LANG=zh_CN.UTF-8)",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"symbolic-ref", "--short", "HEAD"}, "", errors.New("error")).
				ExpectGitArgs(
					[]string{"branch", "--points-at=HEAD", "--format=%(HEAD)%00%(objectname)%00%(refname)%00%(contents:subject)"},
					"*\x00679b0456f3db7c505b398def84e7d023e5b55a8d\x00（头指针在 679b0456 分离）\x00一些主题\n"+
						" \x00679b0456f3db7c505b398def84e7d023e5b55a8d\x00refs/heads/master\x00一些主题\n",
					nil),
			func(info BranchInfo, err error) {
				assert.NoError(t, err)
				assert.EqualValues(t, "679b0456f3db7c505b398def84e7d023e5b55a8d", info.RefName)
				assert.EqualValues(t, "（头指针在 679b0456 分离）", info.DisplayName)
				assert.True(t, info.DetachedHead)
				assert.EqualValues(t, "一些主题", info.Subject)
			},
		},
		{
			"bubbles up error if there is one",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"symbolic-ref", "--short", "HEAD"}, "", errors.New("error")).
				ExpectGitArgs([]string{"branch", "--points-at=HEAD", "--format=%(HEAD)%00%(objectname)%00%(refname)%00%(contents:subject)"}, "", errors.New("error")),
			func(info BranchInfo, err error) {
				assert.Error(t, err)
				assert.EqualValues(t, "", info.RefName)
				assert.EqualValues(t, "", info.DisplayName)
				assert.False(t, info.DetachedHead)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildBranchCommands(commonDeps{runner: s.runner})
			s.test(instance.CurrentBranchInfo())
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestBranchHasLocalOnlyCommits(t *testing.T) {
	type scenario struct {
		testName string
		runner   *oscommands.FakeCmdObjRunner
		test     func(bool, error)
	}

	branch := &models.Branch{
		Name:           "branch",
		UpstreamRemote: "origin",
		UpstreamBranch: "branch",
	}

	scenarios := []scenario{
		{
			"branch is strictly behind its upstream, and there are no reflogs",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"reflog", "show", "--format=%H", "refs/remotes/origin/branch"}, "", nil).
				ExpectGitArgs([]string{"rev-parse", "-q", "--verify", "refs/remotes/origin/branch@{0}"}, "", errors.New("error")).
				ExpectGitArgs([]string{
					"rev-list", "--max-count=1", "--ignore-missing", "refs/heads/branch",
					"^refs/remotes/origin/branch", "--",
				}, "", nil),
			func(hasLocalOnlyCommits bool, err error) {
				assert.NoError(t, err)
				assert.False(t, hasLocalOnlyCommits)
			},
		},
		{
			"the upstream branch was rewritten, so all our commits were on it before",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"reflog", "show", "--format=%H", "refs/remotes/origin/branch"},
					"1111111111111111111111111111111111111111\n2222222222222222222222222222222222222222\n", nil).
				ExpectGitArgs([]string{"rev-parse", "-q", "--verify", "refs/remotes/origin/branch@{2}"},
					"3333333333333333333333333333333333333333\n", nil).
				ExpectGitArgs([]string{
					"rev-list", "--max-count=1", "--ignore-missing", "refs/heads/branch",
					"^refs/remotes/origin/branch",
					"^1111111111111111111111111111111111111111",
					"^2222222222222222222222222222222222222222",
					"^3333333333333333333333333333333333333333",
					"--",
				}, "", nil),
			func(hasLocalOnlyCommits bool, err error) {
				assert.NoError(t, err)
				assert.False(t, hasLocalOnlyCommits)
			},
		},
		{
			"the oldest reflog entry is the one that created the ref",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"reflog", "show", "--format=%H", "refs/remotes/origin/branch"},
					"1111111111111111111111111111111111111111\n", nil).
				ExpectGitArgs([]string{"rev-parse", "-q", "--verify", "refs/remotes/origin/branch@{1}"}, "", errors.New("error")).
				ExpectGitArgs([]string{
					"rev-list", "--max-count=1", "--ignore-missing", "refs/heads/branch",
					"^refs/remotes/origin/branch",
					"^1111111111111111111111111111111111111111",
					"--",
				}, "", nil),
			func(hasLocalOnlyCommits bool, err error) {
				assert.NoError(t, err)
				assert.False(t, hasLocalOnlyCommits)
			},
		},
		{
			"the branch has a commit that was never on the upstream branch",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"reflog", "show", "--format=%H", "refs/remotes/origin/branch"},
					"1111111111111111111111111111111111111111\n", nil).
				ExpectGitArgs([]string{"rev-parse", "-q", "--verify", "refs/remotes/origin/branch@{1}"},
					"2222222222222222222222222222222222222222\n", nil).
				ExpectGitArgs([]string{
					"rev-list", "--max-count=1", "--ignore-missing", "refs/heads/branch",
					"^refs/remotes/origin/branch",
					"^1111111111111111111111111111111111111111",
					"^2222222222222222222222222222222222222222",
					"--",
				}, "4444444444444444444444444444444444444444\n", nil),
			func(hasLocalOnlyCommits bool, err error) {
				assert.NoError(t, err)
				assert.True(t, hasLocalOnlyCommits)
			},
		},
		{
			"bubbles up an error from rev-list",
			oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"reflog", "show", "--format=%H", "refs/remotes/origin/branch"}, "", nil).
				ExpectGitArgs([]string{"rev-parse", "-q", "--verify", "refs/remotes/origin/branch@{0}"}, "", errors.New("error")).
				ExpectGitArgs([]string{
					"rev-list", "--max-count=1", "--ignore-missing", "refs/heads/branch",
					"^refs/remotes/origin/branch", "--",
				}, "", errors.New("error")),
			func(hasLocalOnlyCommits bool, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildBranchCommands(commonDeps{runner: s.runner})
			s.test(instance.HasLocalOnlyCommits(branch))
			s.runner.CheckForMissingCalls()
		})
	}
}

func TestBranchRefsPointingAt(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{
			"for-each-ref", "--points-at=abc123", "--format=%(refname)", "refs/heads", "refs/remotes", "refs/tags",
		}, "refs/heads/feature\nrefs/remotes/origin/feature\nrefs/tags/v1.0\n", nil)
	instance := buildBranchCommands(commonDeps{runner: runner})

	refs, err := instance.RefsPointingAt("abc123")
	assert.NoError(t, err)
	assert.Equal(t, []string{"refs/heads/feature", "refs/remotes/origin/feature", "refs/tags/v1.0"}, refs)
	runner.CheckForMissingCalls()
}

func TestBranchMergeBases(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"merge-base", "--all", "HEAD", "abc123"}, "aaaa\nbbbb\n", nil)
	instance := buildBranchCommands(commonDeps{runner: runner})

	bases, err := instance.MergeBases("HEAD", "abc123")
	assert.NoError(t, err)
	assert.Equal(t, []string{"aaaa", "bbbb"}, bases)
	runner.CheckForMissingCalls()
}
