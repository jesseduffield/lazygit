package git_commands

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

var commitsOutput = strings.ReplaceAll(`+0eea75e8c631fba6b58135697835d58ba4c18dbc|1640826609|Jesse Duffield|jessedduffield@gmail.com|b21997d6b4cbdf84b149|>|HEAD -> refs/heads/better-tests|better typing for rebase mode
+b21997d6b4cbdf84b149d8e6a2c4d06a8e9ec164|1640824515|Jesse Duffield|jessedduffield@gmail.com|e94e8fc5b6fab4cb755f|>|refs/remotes/origin/better-tests|fix logging
+e94e8fc5b6fab4cb755f29f1bdb3ee5e001df35c|1640823749|Jesse Duffield|jessedduffield@gmail.com|d8084cd558925eb7c9c3|>|tag: refs/tags/123, tag: refs/tags/456|refactor
+d8084cd558925eb7c9c38afeed5725c21653ab90|1640821426|Jesse Duffield|jessedduffield@gmail.com|65f910ebd85283b5cce9|>||WIP
+65f910ebd85283b5cce9bf67d03d3f1a9ea3813a|1640821275|Jesse Duffield|jessedduffield@gmail.com|26c07b1ab33860a1a759|>||WIP
+26c07b1ab33860a1a7591a0638f9925ccf497ffa|1640750752|Jesse Duffield|jessedduffield@gmail.com|3d4470a6c072208722e5|>||WIP
+3d4470a6c072208722e5ae9a54bcb9634959a1c5|1640748818|Jesse Duffield|jessedduffield@gmail.com|053a66a7be3da43aacdc|>||WIP
+053a66a7be3da43aacdc7aa78e1fe757b82c4dd2|1640739815|Jesse Duffield|jessedduffield@gmail.com|985fe482e806b172aea4|>||refactoring the config struct`, "|", "\x00")

var singleCommitOutput = strings.ReplaceAll(`+0eea75e8c631fba6b58135697835d58ba4c18dbc|1640826609|Jesse Duffield|jessedduffield@gmail.com|b21997d6b4cbdf84b149|>|HEAD -> refs/heads/better-tests|better typing for rebase mode`, "|", "\x00")

func TestLoadCommitLogFromScratch(t *testing.T) {
	type scenario struct {
		testName           string
		runner             *oscommands.FakeCmdObjRunner
		expectedCommitOpts []models.NewCommitOpts
		expectedError      error
		logOrder           string
		opts               CommitLogOptions
		mainBranches       []string
	}

	scenarios := []scenario{
		{
			testName: "should return no commits if there are none",
			logOrder: "topo-order",
			opts:     CommitLogOptions{RefName: "HEAD", RefForPushedStatus: &models.Branch{Name: "mybranch"}, IncludeRebaseCommits: false},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}"}, "", nil).
				ExpectGitArgs([]string{"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--no-show-signature", "--"}, "", nil),

			expectedCommitOpts: []models.NewCommitOpts{},
			expectedError:      nil,
		},
		{
			testName: "should use proper upstream name for branch",
			logOrder: "topo-order",
			opts:     CommitLogOptions{RefName: "refs/heads/mybranch", RefForPushedStatus: &models.Branch{Name: "mybranch"}, IncludeRebaseCommits: false},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}"}, "", nil).
				ExpectGitArgs([]string{"log", "refs/heads/mybranch", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--no-show-signature", "--"}, "", nil),

			expectedCommitOpts: []models.NewCommitOpts{},
			expectedError:      nil,
		},
		{
			testName:     "should return commits if they are present",
			logOrder:     "topo-order",
			opts:         CommitLogOptions{RefName: "HEAD", RefForPushedStatus: &models.Branch{Name: "mybranch"}, IncludeRebaseCommits: false},
			mainBranches: []string{"master", "main", "develop"},
			runner: oscommands.NewFakeRunner(t).
				// here it's seeing which commits are yet to be pushed
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}", "^refs/remotes/origin/master", "^refs/remotes/origin/main"}, "0eea75e8c631fba6b58135697835d58ba4c18dbc\n", nil).
				// here it's actually getting all the commits in a formatted form, one per line
				ExpectGitArgs([]string{"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--no-show-signature", "--"}, commitsOutput, nil).
				// here it's testing which of the configured main branches have an upstream
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "master@{u}"}, "refs/remotes/origin/master", nil).       // this one does
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "main@{u}"}, "", errors.New("error")).                   // this one doesn't, so it checks origin instead
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/remotes/origin/main"}, "", nil).                    // yep, origin/main exists
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "develop@{u}"}, "", errors.New("error")).                // this one doesn't, so it checks origin instead
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/remotes/origin/develop"}, "", errors.New("error")). // doesn't exist there, either, so it checks for a local branch
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/heads/develop"}, "", errors.New("error")).          // no local branch either
				// here it's seeing which of our commits are not on any of the main branches yet
				ExpectGitArgs([]string{"rev-list", "HEAD", "^refs/remotes/origin/master", "^refs/remotes/origin/main"},
					"0eea75e8c631fba6b58135697835d58ba4c18dbc\nb21997d6b4cbdf84b149d8e6a2c4d06a8e9ec164\ne94e8fc5b6fab4cb755f29f1bdb3ee5e001df35c\nd8084cd558925eb7c9c38afeed5725c21653ab90\n65f910ebd85283b5cce9bf67d03d3f1a9ea3813a\n", nil),

			expectedCommitOpts: []models.NewCommitOpts{
				{
					Hash:          "0eea75e8c631fba6b58135697835d58ba4c18dbc",
					Name:          "better typing for rebase mode",
					Status:        models.StatusUnpushed,
					Action:        models.ActionNone,
					Tags:          nil,
					Decorations:   []models.Decoration{{Kind: models.DecorationHead, Name: "HEAD", Branch: "better-tests"}},
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640826609,
					Parents: []string{
						"b21997d6b4cbdf84b149",
					},
				},
				{
					Hash:          "b21997d6b4cbdf84b149d8e6a2c4d06a8e9ec164",
					Name:          "fix logging",
					Status:        models.StatusPushed,
					Action:        models.ActionNone,
					Tags:          nil,
					Decorations:   []models.Decoration{{Kind: models.DecorationRemoteBranch, Name: "origin/better-tests"}},
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640824515,
					Parents: []string{
						"e94e8fc5b6fab4cb755f",
					},
				},
				{
					Hash:          "e94e8fc5b6fab4cb755f29f1bdb3ee5e001df35c",
					Name:          "refactor",
					Status:        models.StatusPushed,
					Action:        models.ActionNone,
					Tags:          []string{"123", "456"},
					Decorations:   []models.Decoration{{Kind: models.DecorationTag, Name: "123"}, {Kind: models.DecorationTag, Name: "456"}},
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640823749,
					Parents: []string{
						"d8084cd558925eb7c9c3",
					},
				},
				{
					Hash:          "d8084cd558925eb7c9c38afeed5725c21653ab90",
					Name:          "WIP",
					Status:        models.StatusPushed,
					Action:        models.ActionNone,
					Tags:          nil,
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640821426,
					Parents: []string{
						"65f910ebd85283b5cce9",
					},
				},
				{
					Hash:          "65f910ebd85283b5cce9bf67d03d3f1a9ea3813a",
					Name:          "WIP",
					Status:        models.StatusPushed,
					Action:        models.ActionNone,
					Tags:          nil,
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640821275,
					Parents: []string{
						"26c07b1ab33860a1a759",
					},
				},
				{
					Hash:          "26c07b1ab33860a1a7591a0638f9925ccf497ffa",
					Name:          "WIP",
					Status:        models.StatusMerged,
					Action:        models.ActionNone,
					Tags:          nil,
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640750752,
					Parents: []string{
						"3d4470a6c072208722e5",
					},
				},
				{
					Hash:          "3d4470a6c072208722e5ae9a54bcb9634959a1c5",
					Name:          "WIP",
					Status:        models.StatusMerged,
					Action:        models.ActionNone,
					Tags:          nil,
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640748818,
					Parents: []string{
						"053a66a7be3da43aacdc",
					},
				},
				{
					Hash:          "053a66a7be3da43aacdc7aa78e1fe757b82c4dd2",
					Name:          "refactoring the config struct",
					Status:        models.StatusMerged,
					Action:        models.ActionNone,
					Tags:          nil,
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640739815,
					Parents: []string{
						"985fe482e806b172aea4",
					},
				},
			},
			expectedError: nil,
		},
		{
			testName:     "should not call rev-list for mainBranches if none exist",
			logOrder:     "topo-order",
			opts:         CommitLogOptions{RefName: "HEAD", RefForPushedStatus: &models.Branch{Name: "mybranch"}, IncludeRebaseCommits: false},
			mainBranches: []string{"master", "main"},
			runner: oscommands.NewFakeRunner(t).
				// here it's seeing which commits are yet to be pushed
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}"}, "0eea75e8c631fba6b58135697835d58ba4c18dbc\n", nil).
				// here it's actually getting all the commits in a formatted form, one per line
				ExpectGitArgs([]string{"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--no-show-signature", "--"}, singleCommitOutput, nil).
				// here it's testing which of the configured main branches exist; neither does
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "master@{u}"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/remotes/origin/master"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/heads/master"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "main@{u}"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/remotes/origin/main"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/heads/main"}, "", errors.New("error")),

			expectedCommitOpts: []models.NewCommitOpts{
				{
					Hash:          "0eea75e8c631fba6b58135697835d58ba4c18dbc",
					Name:          "better typing for rebase mode",
					Status:        models.StatusUnpushed,
					Action:        models.ActionNone,
					Tags:          nil,
					Decorations:   []models.Decoration{{Kind: models.DecorationHead, Name: "HEAD", Branch: "better-tests"}},
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640826609,
					Parents: []string{
						"b21997d6b4cbdf84b149",
					},
				},
			},
			expectedError: nil,
		},
		{
			testName:     "should call rev-list with all main branches that exist",
			logOrder:     "topo-order",
			opts:         CommitLogOptions{RefName: "HEAD", RefForPushedStatus: &models.Branch{Name: "mybranch"}, IncludeRebaseCommits: false},
			mainBranches: []string{"master", "main", "develop", "1.0-hotfixes"},
			runner: oscommands.NewFakeRunner(t).
				// here it's seeing which commits are yet to be pushed
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}", "^refs/remotes/origin/master", "^refs/remotes/origin/develop", "^refs/remotes/origin/1.0-hotfixes"}, "0eea75e8c631fba6b58135697835d58ba4c18dbc\n", nil).
				// here it's actually getting all the commits in a formatted form, one per line
				ExpectGitArgs([]string{"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--no-show-signature", "--"}, singleCommitOutput, nil).
				// here it's testing which of the configured main branches exist
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "master@{u}"}, "refs/remotes/origin/master", nil).
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "main@{u}"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/remotes/origin/main"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--verify", "--quiet", "refs/heads/main"}, "", errors.New("error")).
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "develop@{u}"}, "refs/remotes/origin/develop", nil).
				ExpectGitArgs([]string{"rev-parse", "--symbolic-full-name", "1.0-hotfixes@{u}"}, "refs/remotes/origin/1.0-hotfixes", nil).
				// here it's seeing which of our commits are not on any of the main branches yet
				ExpectGitArgs([]string{"rev-list", "HEAD", "^refs/remotes/origin/master", "^refs/remotes/origin/develop", "^refs/remotes/origin/1.0-hotfixes"}, "0eea75e8c631fba6b58135697835d58ba4c18dbc\n", nil),

			expectedCommitOpts: []models.NewCommitOpts{
				{
					Hash:          "0eea75e8c631fba6b58135697835d58ba4c18dbc",
					Name:          "better typing for rebase mode",
					Status:        models.StatusUnpushed,
					Action:        models.ActionNone,
					Tags:          nil,
					Decorations:   []models.Decoration{{Kind: models.DecorationHead, Name: "HEAD", Branch: "better-tests"}},
					AuthorName:    "Jesse Duffield",
					AuthorEmail:   "jessedduffield@gmail.com",
					UnixTimestamp: 1640826609,
					Parents: []string{
						"b21997d6b4cbdf84b149",
					},
				},
			},
			expectedError: nil,
		},
		{
			testName: "should set filter path",
			logOrder: "topo-order",
			opts:     CommitLogOptions{RefName: "HEAD", RefForPushedStatus: &models.Branch{Name: "mybranch"}, FilterPath: "src"},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}"}, "", nil).
				ExpectGitArgs([]string{"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:+%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full", "--abbrev=40", "--follow", "--name-status", "--no-show-signature", "--", "src"}, "", nil),

			expectedCommitOpts: []models.NewCommitOpts{},
			expectedError:      nil,
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.testName, func(t *testing.T) {
			common := common.NewDummyCommon()
			common.UserConfig().Git.Log.Order = scenario.logOrder
			cmd := oscommands.NewDummyCmdObjBuilder(scenario.runner)

			builder := &CommitLoader{
				Common:              common,
				cmd:                 cmd,
				getWorkingTreeState: func() models.WorkingTreeState { return models.WorkingTreeState{} },
				dotGitDir:           ".git",
				readFile: func(filename string) ([]byte, error) {
					return []byte(""), nil
				},
				walkFiles: func(root string, fn filepath.WalkFunc) error {
					return nil
				},
			}

			hashPool := &utils.StringPool{}

			common.UserConfig().Git.MainBranches = scenario.mainBranches
			opts := scenario.opts
			opts.MainBranches = NewMainBranches(common, cmd)
			opts.HashPool = hashPool
			if opts.FilterPath == "" {
				// It asks what the refs point to before and after loading the
				// log, so that a later load can reuse its commits
				for range 2 {
					scenario.runner.
						ExpectGitArgs([]string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"},
							"0eea75e8c631fba6b58135697835d58ba4c18dbc\nrefs/heads/mybranch\n", nil).
						ExpectGitArgs([]string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)"}, "", nil)
				}
			}
			commits, _, more, err := builder.LoadCommitLog(opts, 300)
			assert.Nil(t, more, "all commits are in the first batch")

			expectedCommits := lo.Map(scenario.expectedCommitOpts,
				func(opts models.NewCommitOpts, _ int) *models.Commit { return models.NewCommit(hashPool, opts) })
			if len(expectedCommits) == 0 {
				assert.Empty(t, commits)
			} else {
				assert.Equal(t, expectedCommits, commits)
			}
			assert.Equal(t, scenario.expectedError, err)

			scenario.runner.CheckForMissingCalls()
		})
	}
}

func TestCommitLoader_getConflictedCommitImpl(t *testing.T) {
	hashPool := &utils.StringPool{}

	scenarios := []struct {
		testName          string
		todos             []todo.Todo
		doneTodos         []todo.Todo
		amendFileExists   bool
		messageFileExists bool
		expectedResult    *models.Commit
	}{
		{
			testName:        "no done todos",
			todos:           []todo.Todo{},
			doneTodos:       []todo.Todo{},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "common case (conflict)",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "deadbeef",
				},
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists: false,
			expectedResult: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:   "fa1afe1",
				Action: todo.Pick,
				Status: models.StatusConflicted,
			}),
		},
		{
			testName: "last command was 'break'",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{Command: todo.Break},
			},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "last command was 'exec'",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{
					Command:     todo.Exec,
					ExecCommand: "make test",
				},
			},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "last command was 'reword'",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{Command: todo.Reword},
			},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "'pick' was rescheduled",
			todos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
			},
			doneTodos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "'pick' was rescheduled, buggy git version",
			todos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
			},
			doneTodos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "deadbeaf",
				},
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
				{
					Command: todo.Pick,
					Commit:  "deadbeaf",
				},
			},
			amendFileExists: false,
			expectedResult:  nil,
		},
		{
			testName: "conflicting 'pick' after 'exec'",
			todos: []todo.Todo{
				{
					Command:     todo.Exec,
					ExecCommand: "make test",
				},
			},
			doneTodos: []todo.Todo{
				{
					Command: todo.Pick,
					Commit:  "deadbeaf",
				},
				{
					Command:     todo.Exec,
					ExecCommand: "make test",
				},
				{
					Command: todo.Pick,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists: false,
			expectedResult: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:   "fa1afe1",
				Action: todo.Pick,
				Status: models.StatusConflicted,
			}),
		},
		{
			testName: "'edit' with amend file",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{
					Command: todo.Edit,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists: true,
			expectedResult:  nil,
		},
		{
			testName: "'edit' without amend file but message file",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{
					Command: todo.Edit,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists:   false,
			messageFileExists: true,
			expectedResult: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:   "fa1afe1",
				Action: todo.Edit,
				Status: models.StatusConflicted,
			}),
		},
		{
			testName: "'edit' without amend and without message file",
			todos:    []todo.Todo{},
			doneTodos: []todo.Todo{
				{
					Command: todo.Edit,
					Commit:  "fa1afe1",
				},
			},
			amendFileExists:   false,
			messageFileExists: false,
			expectedResult:    nil,
		},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.testName, func(t *testing.T) {
			common := common.NewDummyCommon()

			builder := &CommitLoader{
				Common:              common,
				cmd:                 oscommands.NewDummyCmdObjBuilder(oscommands.NewFakeRunner(t)),
				getWorkingTreeState: func() models.WorkingTreeState { return models.WorkingTreeState{Rebasing: true} },
				dotGitDir:           ".git",
				readFile: func(filename string) ([]byte, error) {
					return []byte(""), nil
				},
				walkFiles: func(root string, fn filepath.WalkFunc) error {
					return nil
				},
			}

			hash := builder.getConflictedCommitImpl(hashPool, scenario.todos, scenario.doneTodos, scenario.amendFileExists, scenario.messageFileExists)
			assert.Equal(t, scenario.expectedResult, hash)
		})
	}
}

func TestCommitLoaderGetHydratedTodoCommitsReusesExistingCommit(t *testing.T) {
	hashPool := &utils.StringPool{}
	runner := oscommands.NewFakeRunner(t)
	loader := &CommitLoader{
		cmd: oscommands.NewDummyCmdObjBuilder(runner),
	}
	existingCommit := models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:          "0123456789012345678901234567890123456789",
		Name:          "hydrated subject",
		AuthorName:    "Jane Doe",
		AuthorEmail:   "jane@example.com",
		UnixTimestamp: 1234,
		Parents:       []string{"1123456789012345678901234567890123456789"},
		Status:        models.StatusRebasing,
		Action:        todo.Pick,
	})
	refreshedTodo := models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:       existingCommit.Hash(),
		Name:       "subject from the todo file",
		Status:     models.StatusConflicted,
		Action:     todo.Fixup,
		ActionFlag: "-C",
	})

	commits, err := loader.getHydratedTodoCommits(
		hashPool,
		[]*models.Commit{refreshedTodo},
		[]*models.Commit{existingCommit},
		false,
	)

	assert.NoError(t, err)
	assert.Equal(t, []*models.Commit{
		models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:          existingCommit.Hash(),
			Name:          "hydrated subject",
			AuthorName:    "Jane Doe",
			AuthorEmail:   "jane@example.com",
			UnixTimestamp: 1234,
			Parents:       []string{"1123456789012345678901234567890123456789"},
			Status:        models.StatusConflicted,
			Action:        todo.Fixup,
			ActionFlag:    "-C",
		}),
	}, commits)
	assert.Equal(t, todo.Pick, existingCommit.Action)
	assert.Equal(t, models.StatusRebasing, existingCommit.Status)
	runner.CheckForMissingCalls()
}

func TestCommitLoaderGetHydratedTodoCommitsLoadsMissingCommit(t *testing.T) {
	hashPool := &utils.StringPool{}
	existingHash := "0123456789012345678901234567890123456789"
	missingHash := "2123456789012345678901234567890123456789"
	missingCommitOutput := strings.ReplaceAll(
		`+2123456789012345678901234567890123456789|1235|John Doe|john@example.com||>|tag: refs/tags/new|new subject`,
		"|",
		"\x00",
	)
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs(
		[]string{
			"-c", "log.showSignature=false", "show", "--no-patch", "--oneline", "--abbrev=20",
			prettyFormat, decorateFull, missingHash,
		},
		missingCommitOutput,
		nil,
	)
	loader := &CommitLoader{
		cmd: oscommands.NewDummyCmdObjBuilder(runner),
	}
	existingCommit := models.NewCommit(hashPool, models.NewCommitOpts{
		Hash:   existingHash,
		Name:   "existing subject",
		Status: models.StatusRebasing,
		Action: todo.Pick,
	})
	refreshedTodos := []*models.Commit{
		models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:   existingHash,
			Status: models.StatusRebasing,
			Action: todo.Pick,
		}),
		models.NewCommit(hashPool, models.NewCommitOpts{
			Hash:   missingHash,
			Status: models.StatusRebasing,
			Action: todo.Edit,
		}),
	}

	commits, err := loader.getHydratedTodoCommits(
		hashPool,
		refreshedTodos,
		[]*models.Commit{existingCommit},
		false,
	)

	assert.NoError(t, err)
	assert.Len(t, commits, 2)
	assert.Equal(t, "existing subject", commits[0].Name)
	assert.Equal(t, "new subject", commits[1].Name)
	assert.Equal(t, todo.Edit, commits[1].Action)
	runner.CheckForMissingCalls()
}

func TestCommitLoader_setCommitStatuses(t *testing.T) {
	type scenario struct {
		testName           string
		commitOpts         []models.NewCommitOpts
		unmergedCommits    []string
		unpushedCommits    []string
		expectedCommitOpts []models.NewCommitOpts
	}

	scenarios := []scenario{
		{
			testName: "basic",
			commitOpts: []models.NewCommitOpts{
				{Hash: "12345", Name: "1", Action: models.ActionNone},
				{Hash: "67890", Name: "2", Action: models.ActionNone},
				{Hash: "abcde", Name: "3", Action: models.ActionNone},
			},
			unmergedCommits: []string{"12345"},
			expectedCommitOpts: []models.NewCommitOpts{
				{Hash: "12345", Name: "1", Action: models.ActionNone, Status: models.StatusPushed},
				{Hash: "67890", Name: "2", Action: models.ActionNone, Status: models.StatusMerged},
				{Hash: "abcde", Name: "3", Action: models.ActionNone, Status: models.StatusMerged},
			},
		},
		{
			testName: "with update-ref",
			commitOpts: []models.NewCommitOpts{
				{Hash: "12345", Name: "1", Action: models.ActionNone},
				{Hash: "", Name: "", Action: todo.UpdateRef},
				{Hash: "abcde", Name: "3", Action: models.ActionNone},
			},
			unmergedCommits: []string{"12345", "abcde"},
			unpushedCommits: []string{"12345"},
			expectedCommitOpts: []models.NewCommitOpts{
				{Hash: "12345", Name: "1", Action: models.ActionNone, Status: models.StatusUnpushed},
				{Hash: "", Name: "", Action: todo.UpdateRef, Status: models.StatusNone},
				{Hash: "abcde", Name: "3", Action: models.ActionNone, Status: models.StatusPushed},
			},
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.testName, func(t *testing.T) {
			hashPool := &utils.StringPool{}

			commits := lo.Map(scenario.commitOpts,
				func(opts models.NewCommitOpts, _ int) *models.Commit { return models.NewCommit(hashPool, opts) })
			setCommitStatuses(set.NewFromSlice(scenario.unpushedCommits), set.NewFromSlice(scenario.unmergedCommits), commits)
			expectedCommits := lo.Map(scenario.expectedCommitOpts,
				func(opts models.NewCommitOpts, _ int) *models.Commit { return models.NewCommit(hashPool, opts) })
			assert.Equal(t, expectedCommits, commits)
		})
	}
}

func TestCommitLoader_extractCommitFromLine(t *testing.T) {
	common := common.NewDummyCommon()
	hashPool := &utils.StringPool{}

	loader := &CommitLoader{
		Common: common,
	}

	scenarios := []struct {
		testName       string
		line           string
		showDivergence bool
		expectedCommit *models.Commit
	}{
		{
			testName:       "normal commit line with all fields",
			line:           "0eea75e8c631fba6b58135697835d58ba4c18dbc\x001640826609\x00Jesse Duffield\x00jessedduffield@gmail.com\x00b21997d6b4cbdf84b149\x00>\x00HEAD -> refs/heads/better-tests\x00better typing for rebase mode",
			showDivergence: false,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "0eea75e8c631fba6b58135697835d58ba4c18dbc",
				Name:          "better typing for rebase mode",
				Tags:          nil,
				Decorations:   []models.Decoration{{Kind: models.DecorationHead, Name: "HEAD", Branch: "better-tests"}},
				UnixTimestamp: 1640826609,
				AuthorName:    "Jesse Duffield",
				AuthorEmail:   "jessedduffield@gmail.com",
				Parents:       []string{"b21997d6b4cbdf84b149"},
				Divergence:    models.DivergenceNone,
			}),
		},
		{
			testName:       "normal commit line with left divergence",
			line:           "hash123\x001234567890\x00John Doe\x00john@example.com\x00parent1 parent2\x00<\x00refs/remotes/origin/main\x00commit message",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "hash123",
				Name:          "commit message",
				Tags:          nil,
				Decorations:   []models.Decoration{{Kind: models.DecorationRemoteBranch, Name: "origin/main"}},
				UnixTimestamp: 1234567890,
				AuthorName:    "John Doe",
				AuthorEmail:   "john@example.com",
				Parents:       []string{"parent1", "parent2"},
				Divergence:    models.DivergenceLeft,
			}),
		},
		{
			testName:       "commit line with tags in extraInfo",
			line:           "abc123\x001640000000\x00Jane Smith\x00jane@example.com\x00parenthash\x00>\x00tag: refs/tags/v1.0, tag: refs/tags/release\x00tagged release",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "abc123",
				Name:          "tagged release",
				Tags:          []string{"v1.0", "release"},
				Decorations:   []models.Decoration{{Kind: models.DecorationTag, Name: "v1.0"}, {Kind: models.DecorationTag, Name: "release"}},
				UnixTimestamp: 1640000000,
				AuthorName:    "Jane Smith",
				AuthorEmail:   "jane@example.com",
				Parents:       []string{"parenthash"},
				Divergence:    models.DivergenceRight,
			}),
		},
		{
			testName:       "commit line with empty extraInfo",
			line:           "def456\x001640000000\x00Bob Wilson\x00bob@example.com\x00parenthash\x00>\x00\x00simple commit",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "def456",
				Name:          "simple commit",
				Tags:          nil,
				UnixTimestamp: 1640000000,
				AuthorName:    "Bob Wilson",
				AuthorEmail:   "bob@example.com",
				Parents:       []string{"parenthash"},
				Divergence:    models.DivergenceRight,
			}),
		},
		{
			testName:       "commit line with no parents (root commit)",
			line:           "root123\x001640000000\x00Alice Cooper\x00alice@example.com\x00\x00>\x00\x00initial commit",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "root123",
				Name:          "initial commit",
				Tags:          nil,
				UnixTimestamp: 1640000000,
				AuthorName:    "Alice Cooper",
				AuthorEmail:   "alice@example.com",
				Parents:       nil,
				Divergence:    models.DivergenceRight,
			}),
		},
		{
			testName:       "malformed line with only 3 fields",
			line:           "hash\x00timestamp\x00author",
			showDivergence: false,
			expectedCommit: nil,
		},
		{
			testName:       "malformed line with only 4 fields",
			line:           "hash\x00timestamp\x00author\x00email",
			showDivergence: false,
			expectedCommit: nil,
		},
		{
			testName:       "malformed line with only 5 fields",
			line:           "hash\x00timestamp\x00author\x00email\x00parents",
			showDivergence: false,
			expectedCommit: nil,
		},
		{
			testName:       "malformed line with only 6 fields",
			line:           "hash\x00timestamp\x00author\x00email\x00parents\x00<",
			showDivergence: true,
			expectedCommit: nil,
		},
		{
			testName:       "minimal valid line with 7 fields (no message)",
			line:           "hash\x00timestamp\x00author\x00email\x00parents\x00>\x00extraInfo",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "hash",
				Name:          "",
				Tags:          nil,
				Decorations:   []models.Decoration{{Kind: models.DecorationOther, Name: "extraInfo"}},
				UnixTimestamp: 0,
				AuthorName:    "author",
				AuthorEmail:   "email",
				Parents:       []string{"parents"},
				Divergence:    models.DivergenceRight,
			}),
		},
		{
			testName:       "minimal valid line with 7 fields (empty extraInfo)",
			line:           "hash\x00timestamp\x00author\x00email\x00parents\x00>\x00",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "hash",
				Name:          "",
				Tags:          nil,
				UnixTimestamp: 0,
				AuthorName:    "author",
				AuthorEmail:   "email",
				Parents:       []string{"parents"},
				Divergence:    models.DivergenceRight,
			}),
		},
		{
			testName:       "valid line with 8 fields (complete)",
			line:           "hash\x00timestamp\x00author\x00email\x00parents\x00<\x00extraInfo\x00message",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "hash",
				Name:          "message",
				Tags:          nil,
				Decorations:   []models.Decoration{{Kind: models.DecorationOther, Name: "extraInfo"}},
				UnixTimestamp: 0,
				AuthorName:    "author",
				AuthorEmail:   "email",
				Parents:       []string{"parents"},
				Divergence:    models.DivergenceLeft,
			}),
		},
		{
			testName:       "empty line",
			line:           "",
			showDivergence: false,
			expectedCommit: nil,
		},
		{
			testName:       "line with special characters in commit message",
			line:           "special123\x001640000000\x00Dev User\x00dev@example.com\x00parenthash\x00>\x00\x00fix: handle \x00 null bytes and 'quotes'",
			showDivergence: true,
			expectedCommit: models.NewCommit(hashPool, models.NewCommitOpts{
				Hash:          "special123",
				Name:          "fix: handle \x00 null bytes and 'quotes'",
				Tags:          nil,
				UnixTimestamp: 1640000000,
				AuthorName:    "Dev User",
				AuthorEmail:   "dev@example.com",
				Parents:       []string{"parenthash"},
				Divergence:    models.DivergenceRight,
			}),
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.testName, func(t *testing.T) {
			result := loader.extractCommitFromLine(hashPool, scenario.line, scenario.showDivergence)
			if scenario.expectedCommit == nil {
				assert.Nil(t, result)
			} else {
				assert.Equal(t, scenario.expectedCommit, result)
			}
		})
	}
}

func TestLoadCommitLogFilteredByLines(t *testing.T) {
	// git log -L follows the lines into the commits before the file was
	// renamed from old.txt to new.txt, and shows no changes for merges
	output := strings.ReplaceAll(`|aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|1640826609|Author|author@example.com|bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb|>||change the lines
diff --git a/new.txt b/new.txt
--- a/new.txt
+++ b/new.txt
@@ -3,3 +3,4 @@
 three
---- a/looks like a header
++++ b/looks like a header
+@@ -1 +1 @@
 five

|bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb|1640826608|Author|author@example.com|cccccccccccccccccccccccccccccccccccccccc dddddddddddddddddddddddddddddddddddddddd|>||merge
|cccccccccccccccccccccccccccccccccccccccc|1640826607|Author|author@example.com|eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee|>||rename the file
diff --git a/old.txt b/new.txt
--- a/old.txt
+++ b/new.txt
@@ -2,3 +3,3 @@
 three
-four
+4
 five

|eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee|1640826606|Author|author@example.com||>||add the file
diff --git a/old.txt b/old.txt
--- /dev/null
+++ b/old.txt
@@ -0,0 +1,2 @@
+three
+four
@@ -0,0 +5,1 @@
+five
`, "|", "\x00")

	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"rev-list", "refs/heads/mybranch", "^mybranch@{u}"}, "", nil).
		ExpectGitArgs([]string{
			"-c", "diff.dstPrefix=b/", "-c", "diff.srcPrefix=a/", "-c", "diff.noprefix=false",
			"log", "HEAD", "--topo-order", "--oneline", "--pretty=format:%x00%H%x00%at%x00%aN%x00%ae%x00%P%x00%m%x00%D%x00%s", "--decorate=full",
			"--abbrev=40", "--no-color", "-L3,6:new.txt", "--no-show-signature", "--",
		}, output, nil)
	common := common.NewDummyCommon()
	common.UserConfig().Git.Log.Order = "topo-order"
	common.UserConfig().Git.MainBranches = nil
	cmd := oscommands.NewDummyCmdObjBuilder(runner)
	loader := &CommitLoader{
		Common:              common,
		cmd:                 cmd,
		getWorkingTreeState: func() models.WorkingTreeState { return models.WorkingTreeState{} },
		dotGitDir:           ".git",
		readFile:            func(string) ([]byte, error) { return []byte(""), nil },
		walkFiles:           func(string, filepath.WalkFunc) error { return nil },
	}

	commits, _, more, err := loader.LoadCommitLog(CommitLogOptions{
		RefName:            "HEAD",
		RefForPushedStatus: &models.Branch{Name: "mybranch"},
		FilterPath:         "new.txt",
		FilterLines:        &models.LineRange{Start: 3, End: 6},
		MainBranches:       NewMainBranches(common, cmd),
		HashPool:           &utils.StringPool{},
	}, 300)
	assert.NoError(t, err)
	assert.Nil(t, more, "all commits are in the first batch")

	type commitLines struct {
		name        string
		filterPaths []string
		lineRanges  []models.LineRange
	}
	assert.Equal(t,
		[]commitLines{
			{name: "change the lines", filterPaths: []string{"new.txt"}, lineRanges: []models.LineRange{{Start: 3, End: 6}}},
			{name: "merge"},
			{name: "rename the file", filterPaths: []string{"old.txt", "new.txt"}, lineRanges: []models.LineRange{{Start: 3, End: 5}}},
			{name: "add the file", filterPaths: []string{"old.txt"}, lineRanges: []models.LineRange{{Start: 1, End: 2}, {Start: 5, End: 5}}},
		},
		lo.Map(commits, func(commit *models.Commit, _ int) commitLines {
			return commitLines{name: commit.Name, filterPaths: commit.FilterPaths(), lineRanges: commit.LineRanges()}
		}))

	runner.CheckForMissingCalls()
}

func TestGetLocalBranchesWithUpstreams(t *testing.T) {
	runner := oscommands.NewFakeRunner(t).ExpectGitArgs(
		[]string{"for-each-ref", "--format=%(refname)%00%(upstream)", "refs/heads", "refs/remotes"},
		strings.Join([]string{
			"refs/heads/pushed\x00refs/remotes/origin/pushed",
			"refs/heads/local\x00",
			"refs/heads/gone\x00refs/remotes/origin/gone",
			"refs/heads/tracking-local\x00refs/heads/local",
			"refs/remotes/origin/pushed\x00",
		}, "\n"),
		nil,
	)
	loader := newCommitLoaderForTest(runner)

	branches, upstreams := loader.getLocalBranchesWithUpstreams()
	assert.Equal(t, []string{"refs/heads/pushed", "refs/heads/tracking-local"}, branches)
	assert.Equal(t, []string{"refs/remotes/origin/pushed", "refs/heads/local"}, upstreams)
	runner.CheckForMissingCalls()
}

// TestLoadCommitLogOfUpstreams runs git in a real repository, and checks that a
// log shows the commits of the upstreams that its OtherRefs ask for
func TestLoadCommitLogOfUpstreams(t *testing.T) {
	// base - m1 (main) - u1 (origin/main, the upstream of main)
	//    \
	//     f1 (feature, checked out) - u2 (origin/feature, the upstream of feature)
	//    \
	//     o1 (origin/other)
	// The upstream of gone, origin/gone, doesn't exist.
	setup := func(repo gitRepo) {
		repo.git("init", "--quiet", "--initial-branch=main")
		repo.git("remote", "add", "origin", "https://example.com/repo.git")
		repo.commitAt("base", 1)
		repo.commitAt("m1", 2)
		repo.commitAt("u1", 3)
		repo.git("update-ref", "refs/remotes/origin/main", "HEAD")
		repo.git("reset", "--quiet", "--hard", "HEAD~")
		repo.git("branch", "--quiet", "--set-upstream-to=origin/main")
		repo.git("checkout", "--quiet", "--detach", "main~")
		repo.commitAt("o1", 4)
		repo.git("update-ref", "refs/remotes/origin/other", "HEAD")
		repo.git("checkout", "--quiet", "-b", "feature", "main~")
		repo.commitAt("f1", 5)
		repo.commitAt("u2", 6)
		repo.git("update-ref", "refs/remotes/origin/feature", "HEAD")
		repo.git("reset", "--quiet", "--hard", "HEAD~")
		repo.git("branch", "--quiet", "--set-upstream-to=origin/feature")
		repo.git("branch", "--quiet", "gone", "main")
		repo.git("config", "branch.gone.remote", "origin")
		repo.git("config", "branch.gone.merge", "refs/heads/gone")
	}

	scenarios := []struct {
		name      string
		otherRefs OtherRefs
		expected  []string
	}{
		{
			name:      "upstream of the checked-out branch",
			otherRefs: OtherRefs{UpstreamOf: "refs/heads/feature"},
			expected:  []string{"u2", "f1", "base"},
		},
		{
			name:      "upstream that doesn't exist",
			otherRefs: OtherRefs{UpstreamOf: "refs/heads/gone"},
			expected:  []string{"f1", "base"},
		},
		{
			name:      "upstreams of local branches",
			otherRefs: OtherRefs{UpstreamsOfLocalBranches: true},
			expected:  []string{"u2", "f1", "u1", "m1", "base"},
		},
		{
			name:      "local branches and their upstreams",
			otherRefs: OtherRefs{LocalBranches: true, UpstreamsOfLocalBranches: true},
			expected:  []string{"u2", "f1", "u1", "m1", "base"},
		},
		{
			name:      "local and remote branches",
			otherRefs: OtherRefs{LocalBranches: true, RemoteBranches: true, UpstreamOf: "refs/heads/feature"},
			expected:  []string{"u2", "f1", "o1", "u1", "m1", "base"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			loader, repo := newCommitLoaderForGitRepoTest(t)
			loader.UserConfig().Git.Log.Order = "topo-order"
			setup(repo)
			opts := CommitLogOptions{
				RefName:      "HEAD",
				OtherRefs:    s.otherRefs,
				MainBranches: NewMainBranches(loader.Common, loader.cmd),
				HashPool:     &utils.StringPool{},
			}
			names := func(commits []*models.Commit) []string {
				return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Name })
			}

			commits, _, more, err := loader.LoadCommitLog(opts, 300, nil)
			assert.NoError(t, err)
			assert.Nil(t, more)
			assert.Equal(t, s.expected, names(commits))

			var streamed []*models.Commit
			err = loader.StreamCommits(opts, nil, func(commit *models.Commit) bool {
				streamed = append(streamed, commit)
				return false
			})
			assert.NoError(t, err)
			assert.Equal(t, s.expected, names(streamed))
		})
	}
}

// TestLoadCommitLogOfGivenRefs runs git in a real repository, and checks that a
// log shows the commits of the refs that its OtherRefs name, and leaves out
// those that don't exist
func TestLoadCommitLogOfGivenRefs(t *testing.T) {
	loader, repo := newCommitLoaderForGitRepoTest(t)
	loader.UserConfig().Git.Log.Order = "topo-order"
	// base - m1 (main, checked out)
	//    \
	//     o1 (origin/other) - t1 (tag v1)
	repo.git("init", "--quiet", "--initial-branch=main")
	repo.commitAt("base", 1)
	repo.git("checkout", "--quiet", "--detach")
	repo.commitAt("o1", 2)
	repo.git("update-ref", "refs/remotes/origin/other", "HEAD")
	repo.commitAt("t1", 3)
	repo.git("tag", "--annotate", "--message", "v1", "v1")
	repo.git("checkout", "--quiet", "main")
	repo.commitAt("m1", 4)

	opts := CommitLogOptions{
		RefName: "HEAD",
		OtherRefs: OtherRefs{
			Refs: []string{"refs/remotes/origin/other", "refs/heads/missing", "refs/tags/v1"},
		},
		MainBranches: NewMainBranches(loader.Common, loader.cmd),
		HashPool:     &utils.StringPool{},
	}
	names := func(commits []*models.Commit) []string {
		return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Name })
	}
	expected := []string{"m1", "t1", "o1", "base"}

	commits, log, more, err := loader.LoadCommitLog(opts, 300, nil)
	assert.NoError(t, err)
	assert.Nil(t, more)
	assert.Equal(t, expected, names(commits))
	assert.Equal(t, []string{"refs/heads/missing"}, log.MissingRefs())

	var streamed []*models.Commit
	err = loader.StreamCommits(opts, nil, func(commit *models.Commit) bool {
		streamed = append(streamed, commit)
		return false
	})
	assert.NoError(t, err)
	assert.Equal(t, expected, names(streamed))
}
