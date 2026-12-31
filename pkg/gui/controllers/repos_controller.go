package controllers

import (
	"errors"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

type ReposController struct {
	baseController
	*ListControllerTrait[*models.Repo]
	c              *ControllerCommon
	listController *ListController
}

var _ types.IController = &ReposController{}

func NewReposController(c *ControllerCommon) *ReposController {
	return &ReposController{
		baseController: baseController{},
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().Repos,
			c.Contexts().Repos.GetSelected,
			c.Contexts().Repos.GetSelectedItems,
		),
		c:              c,
		listController: NewListControllerFactory(c).Create(c.Contexts().Repos),
	}
}

func (self *ReposController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Select),
			Handler:           self.withItem(self.enter),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Switch,
			Tooltip:           self.c.Tr.SwitchToRepoTooltip,
			DisplayOnScreen:   true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.GoInto),
			Handler:           self.withItem(self.enter),
			GetDisabledReason: self.require(self.singleItemSelected()),
		},
		{
			Keys:            opts.GetKeys(opts.Config.Universal.Edit),
			Handler:         (&EditConfigAction{c: self.c}).Call,
			Description:     self.c.Tr.EditConfig,
			Tooltip:         self.c.Tr.EditFileTooltip,
			DisplayOnScreen: true,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Status.CheckForUpdate),
			Handler:     self.c.Helpers().Update.CheckForUpdateInForeground,
			Description: self.c.Tr.CheckForUpdate,
		},
		{
			Keys:            opts.GetKeys(opts.Config.Repos.FetchAll),
			Handler:         self.fetchAll,
			Description:     self.c.Tr.FetchAllRepos,
			Tooltip:         self.c.Tr.FetchAllReposTooltip,
			DisplayOnScreen: true,
		},
		{
			Keys:            opts.GetKeys(opts.Config.Repos.PullAll),
			Handler:         self.pullAll,
			Description:     self.c.Tr.PullAllRepos,
			Tooltip:         self.c.Tr.PullAllReposTooltip,
			DisplayOnScreen: true,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Repos.ToggleOnlyBehind),
			Handler:     self.toggleOnlyBehind,
			Description: self.c.Tr.ToggleOnlyReposBehind,
			Tooltip:     self.c.Tr.ToggleOnlyReposBehindTooltip,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Repos.HalfPageUp),
			Handler:     self.listController.HandleHalfPageUp,
			Description: self.c.Tr.HalfPageUp,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Repos.HalfPageDown),
			Handler:     self.listController.HandleHalfPageDown,
			Description: self.c.Tr.HalfPageDown,
		},
	}
}

func (self *ReposController) fetchAll() error {
	// A repo switch replaces Git() on the UI thread
	syncCommands := self.c.Git().Sync
	return self.runInAllRepos(
		self.c.Tr.FetchingStatus,
		self.c.Tr.FetchAllReposFailed,
		[]types.RefreshableView{types.REPOS},
		func(path string) error { return syncCommands.FetchOtherRepoCmdObj(path).Run() },
	)
}

func (self *ReposController) pullAll() error {
	self.c.LogAction(self.c.Tr.PullAllRepos)
	return self.runInAllRepos(
		self.c.Tr.PullingStatus,
		self.c.Tr.PullAllReposFailed,
		// The current repo is one of those that were pulled
		helpers.DefaultScopesWithRepos(),
		self.c.Git().Sync.PullOtherRepo,
	)
}

// runInAllRepos calls run with the path of each listed repo, refreshes scope,
// and reports the repos for which run failed. It doesn't count as lazygit being
// busy, so that the user can switch repos while it works through many of them.
func (self *ReposController) runInAllRepos(
	status string, failedMessage string, scope []types.RefreshableView, run func(path string) error,
) error {
	repos := self.c.State().GetRepoList()
	return self.c.WithBackgroundWaitingStatus(status, func() error {
		failed := make([]bool, len(repos))
		var group errgroup.Group
		group.SetLimit(8)
		for i, repo := range repos {
			group.Go(utils.SafeFuncWithError(func() error {
				failed[i] = run(repo.Path) != nil
				return nil
			}))
		}
		_ = group.Wait()

		self.c.RefreshFromWorker(types.RefreshOptions{
			Scope:               scope,
			DontBlockRepoSwitch: true,
		})

		failedNames := lo.FilterMap(repos, func(repo *models.Repo, i int) (string, bool) {
			return repo.Name, failed[i]
		})
		if len(failedNames) > 0 {
			return errors.New(utils.ResolvePlaceholderString(failedMessage,
				map[string]string{"repos": strings.Join(failedNames, ", ")}))
		}
		return nil
	})
}

func (self *ReposController) toggleOnlyBehind() error {
	showOnlyBehind := !self.c.State().GetShowOnlyReposBehind()
	self.c.State().SetShowOnlyReposBehind(showOnlyBehind)
	self.context().GetView().Subtitle = lo.Ternary(showOnlyBehind, self.c.Tr.OnlyReposBehindSubtitle, "")
	self.c.Helpers().Search.ReApplyFilter(self.context())
	self.context().SetSelection(0)
	self.c.PostRefreshUpdate(self.context())
	return nil
}

func (self *ReposController) GetOnRenderToMain() func() {
	return func() {
		var task types.UpdateTask
		repo := self.context().GetSelected()
		if repo == nil {
			task = types.NewRenderStringTask(self.c.Tr.NoRepos)
		} else {
			cmdObj := self.c.OS().Cmd.New(
				git_commands.NewGitCmd("status").
					Config("color.status=always").
					Dir(repo.Path).
					ToArgv(),
			).DontLog()
			task = types.NewRunCommandTask(git_commands.ForOtherRepo(cmdObj).GetCmd())
		}

		self.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: self.c.MainViewPairs().Normal,
			Main: &types.ViewUpdateOpts{
				Title: self.c.Tr.ReposTitle,
				Task:  task,
			},
		})
	}
}

func (self *ReposController) GetOnDoubleClick() func() error {
	return self.withItemGraceful(self.enter)
}

func (self *ReposController) enter(repo *models.Repo) error {
	if presentation.IsCurrentRepo(repo, self.c.Git().RepoPaths.WorktreePath()) {
		return nil
	}

	if err := self.c.Helpers().Repos.SwitchToTopLevelRepo(repo.Path, context.REPOS_CONTEXT_KEY); err != nil {
		return err
	}

	// The switch focuses the new repo's repos context with its cursor at the
	// top, so put the cursor back on the repo the user picked.
	self.context().SelectRepo(repo.Path)
	self.c.PostRefreshUpdate(self.context())
	return nil
}

func (self *ReposController) context() *context.ReposContext {
	return self.c.Contexts().Repos
}
