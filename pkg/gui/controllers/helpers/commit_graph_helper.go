package helpers

import (
	"os"
	"slices"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/constants"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Without a commit-graph, git has to go through the whole history before it
// can output the first commits of a topologically ordered log. In a large
// repository, this takes seconds, and then lazygit offers to write one. Git 2.54
// and later write one during the automatic maintenance after the next fetch or
// commit, so lazygit offers it only with older versions.
type CommitGraphHelper struct {
	c *HelperCommon
}

func NewCommitGraphHelper(c *HelperCommon) *CommitGraphHelper {
	return &CommitGraphHelper{
		c: c,
	}
}

// How long git log may take to output the first batch of commits before lazygit
// offers to write a commit-graph. Integration tests can't make git slow, so they
// set LAZYGIT_COMMIT_GRAPH_OFFER_THRESHOLD to a duration such as "0s" instead.
func commitGraphOfferThreshold() time.Duration {
	if value := os.Getenv("LAZYGIT_COMMIT_GRAPH_OFFER_THRESHOLD"); value != "" {
		if threshold, err := time.ParseDuration(value); err == nil {
			return threshold
		}
	}

	return time.Second
}

// ShouldOffer returns whether lazygit should offer to write a commit-graph,
// given that git log took logDuration to output the first batch of commits.
// Call it on a worker, because it accesses the file system.
func (self *CommitGraphHelper) ShouldOffer(git *commands.GitCommand, logDuration time.Duration) bool {
	if logDuration < commitGraphOfferThreshold() {
		return false
	}

	if git.Version.IsAtLeast(2, 54, 0) {
		return false
	}

	// If git doesn't read the commit-graph, writing one doesn't help
	if git.CommitGraph.Exists() || !git.Config.GetCoreCommitGraph() {
		return false
	}

	return !slices.Contains(self.c.ReadAppState().DontOfferCommitGraph, git.RepoPaths.RepoGitDirPath())
}

// Offer shows the menu that offers to write a commit-graph, unless it would get
// in the user's way: if another popup is open, or if the user pressed a key or
// used the mouse after the slow load started, a key that they meant for
// something else could end up in the menu. Lazygit offers it at most once per
// repository and session, so if it doesn't now, it does after the next slow
// load. Call it on the UI thread.
func (self *CommitGraphHelper) Offer(loadStart time.Time, logDuration time.Duration) {
	repoState := self.c.State().GetRepoState()
	if repoState.GetCommitGraphOffered() {
		return
	}

	kind := self.c.Context().Current().GetKind()
	if kind == types.PERSISTENT_POPUP || kind == types.TEMPORARY_POPUP {
		return
	}

	if self.c.GocuiGui().LastInputTime().After(loadStart) {
		return
	}

	repoState.SetCommitGraphOffered(true)

	gitDir := self.c.Git().RepoPaths.RepoGitDirPath()
	_ = self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.WriteCommitGraphTitle,
		Prompt: utils.ResolvePlaceholderString(
			self.c.Tr.WriteCommitGraphPrompt,
			map[string]string{
				"duration":  logDuration.Round(100 * time.Millisecond).String(),
				"learnMore": style.PrintHyperlink(self.c.Tr.LearnMore, constants.Links.Docs.CommitGraphFile),
			},
		),
		Items: []*types.MenuItem{
			{
				Label:   self.c.Tr.WriteCommitGraphNow,
				OnPress: self.write,
			},
			{
				Label: self.c.Tr.DontOfferCommitGraphAgain,
				OnPress: func() error {
					self.c.OnWorkerBackground(func(gocui.Task) error {
						self.c.UpdateAppState(func(state *config.AppState) {
							if !slices.Contains(state.DontOfferCommitGraph, gitDir) {
								state.DontOfferCommitGraph = append(state.DontOfferCommitGraph, gitDir)
							}
						})
						return nil
					})
					return nil
				},
			},
		},
	})
}

func (self *CommitGraphHelper) write() error {
	return self.c.WithWaitingStatus(self.c.Tr.WritingCommitGraphStatus, func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.Actions.WriteCommitGraph)
		if err := self.c.Git().CommitGraph.Write(); err != nil {
			return err
		}

		self.c.Toast(self.c.Tr.CommitGraphWritten)
		return nil
	})
}
