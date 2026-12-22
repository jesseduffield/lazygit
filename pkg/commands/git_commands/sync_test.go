package git_commands

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/stretchr/testify/assert"
)

func TestSyncPush(t *testing.T) {
	type scenario struct {
		testName string
		opts     PushOpts
		test     func(*oscommands.CmdObj, error)
	}

	scenarios := []scenario{
		{
			testName: "Push with force disabled",
			opts:     PushOpts{ForceWithLease: false},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with force-with-lease enabled",
			opts:     PushOpts{ForceWithLease: true},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "--force-with-lease"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with force enabled",
			opts:     PushOpts{Force: true},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "--force"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with force disabled, refspec supplied",
			opts: PushOpts{
				ForceWithLease: false,
				Remote:         "origin",
				Refspecs:       []string{"refs/heads/master:master"},
			},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "origin", "refs/heads/master:master"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with force disabled, setting upstream",
			opts: PushOpts{
				ForceWithLease: false,
				Remote:         "origin",
				Refspecs:       []string{"refs/heads/master-local:master"},
				SetUpstream:    true,
			},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "--set-upstream", "origin", "refs/heads/master-local:master"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with force-with-lease enabled, setting upstream",
			opts: PushOpts{
				ForceWithLease: true,
				Remote:         "origin",
				Refspecs:       []string{"refs/heads/master:master"},
				SetUpstream:    true,
			},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "--force-with-lease", "--set-upstream", "origin", "refs/heads/master:master"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push several refspecs",
			opts: PushOpts{
				ForceWithLease: true,
				Remote:         "origin",
				Refspecs:       []string{"refs/heads/a:refs/heads/a", "refs/heads/b:refs/heads/b"},
			},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Equal(t, cmdObj.Args(), []string{"git", "push", "--force-with-lease", "origin", "refs/heads/a:refs/heads/a", "refs/heads/b:refs/heads/b"})
				assert.NoError(t, err)
			},
		},
		{
			testName: "Push with refspec but no remote",
			opts: PushOpts{
				ForceWithLease: true,
				Remote:         "",
				Refspecs:       []string{"refs/heads/master:master"},
				SetUpstream:    true,
			},
			test: func(cmdObj *oscommands.CmdObj, err error) {
				assert.Error(t, err)
				assert.EqualValues(t, "Must specify a remote if specifying a branch", err.Error())
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildSyncCommands(commonDeps{})
			task := gocui.NewFakeTask()
			cmdObj, err := instance.PushCmdObj(task, s.opts)
			if err == nil {
				assert.True(t, cmdObj.ShouldLog())
				assert.Equal(t, cmdObj.GetCredentialStrategy(), oscommands.PROMPT)
				assert.False(t, cmdObj.ShouldSuppressOutputUnlessError())
			}
			s.test(cmdObj, err)
		})
	}
}

func TestSyncFetch(t *testing.T) {
	type scenario struct {
		testName       string
		fetchAllConfig bool
		test           func(*oscommands.CmdObj)
	}

	scenarios := []scenario{
		{
			testName:       "Fetch in foreground (all=false)",
			fetchAllConfig: false,
			test: func(cmdObj *oscommands.CmdObj) {
				assert.True(t, cmdObj.ShouldLog())
				assert.Equal(t, cmdObj.GetCredentialStrategy(), oscommands.PROMPT)
				assert.False(t, cmdObj.ShouldSuppressOutputUnlessError())
				assert.Equal(t, cmdObj.Args(), []string{"git", "fetch", "--no-write-fetch-head"})
			},
		},
		{
			testName:       "Fetch in foreground (all=true)",
			fetchAllConfig: true,
			test: func(cmdObj *oscommands.CmdObj) {
				assert.True(t, cmdObj.ShouldLog())
				assert.Equal(t, cmdObj.GetCredentialStrategy(), oscommands.PROMPT)
				assert.False(t, cmdObj.ShouldSuppressOutputUnlessError())
				assert.Equal(t, cmdObj.Args(), []string{"git", "fetch", "--all", "--no-write-fetch-head"})
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildSyncCommands(commonDeps{})
			instance.UserConfig().Git.FetchAll = s.fetchAllConfig
			task := gocui.NewFakeTask()
			s.test(instance.FetchCmdObj(task))
		})
	}
}

func TestSyncFetchBackground(t *testing.T) {
	type scenario struct {
		testName       string
		fetchAllConfig bool
		test           func(*oscommands.CmdObj)
	}

	scenarios := []scenario{
		{
			testName:       "Fetch in background (all=false)",
			fetchAllConfig: false,
			test: func(cmdObj *oscommands.CmdObj) {
				assert.False(t, cmdObj.ShouldLog())
				assert.Equal(t, cmdObj.GetCredentialStrategy(), oscommands.FAIL)
				assert.True(t, cmdObj.ShouldSuppressOutputUnlessError())
				assert.Equal(t, cmdObj.Args(), []string{"git", "fetch", "--no-write-fetch-head"})
			},
		},
		{
			testName:       "Fetch in background (all=true)",
			fetchAllConfig: true,
			test: func(cmdObj *oscommands.CmdObj) {
				assert.False(t, cmdObj.ShouldLog())
				assert.Equal(t, cmdObj.GetCredentialStrategy(), oscommands.FAIL)
				assert.True(t, cmdObj.ShouldSuppressOutputUnlessError())
				assert.Equal(t, cmdObj.Args(), []string{"git", "fetch", "--all", "--no-write-fetch-head"})
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildSyncCommands(commonDeps{})
			instance.UserConfig().Git.FetchAll = s.fetchAllConfig
			s.test(instance.FetchBackgroundCmdObj())
		})
	}
}

func TestSyncPullOtherRepo(t *testing.T) {
	upstreamArgs := []string{
		"-C", "/other", "for-each-ref",
		"--format=%(if)%(HEAD)%(then)%(upstream)%(end)", "refs/heads",
	}
	pullArgs := []string{"-C", "/other", "pull", "--ff-only", "--no-rebase", "--no-autostash"}

	scenarios := []struct {
		testName      string
		runner        *oscommands.FakeCmdObjRunner
		expectedError string
	}{
		{
			testName: "Branch with an upstream",
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(upstreamArgs, "\nrefs/remotes/origin/master\n\n", nil).
				ExpectGitArgs(pullArgs, "", nil),
		},
		{
			testName: "Branch without an upstream, or detached HEAD",
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(upstreamArgs, "\n\n", nil),
		},
		{
			testName: "Broken repo",
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(upstreamArgs, "", errors.New("not a git repository")),
			expectedError: "not a git repository",
		},
		{
			testName: "Pull fails",
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs(upstreamArgs, "refs/remotes/origin/master\n", nil).
				ExpectGitArgs(pullArgs, "", errors.New("not possible to fast-forward")),
			expectedError: "not possible to fast-forward",
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildSyncCommands(commonDeps{runner: s.runner})
			err := instance.PullOtherRepo("/other")
			if s.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, s.expectedError)
			}
			s.runner.CheckForMissingCalls()
		})
	}
}
