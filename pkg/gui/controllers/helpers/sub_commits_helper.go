package helpers

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type SubCommitsHelper struct {
	c *HelperCommon

	refreshHelper *RefreshHelper
}

func NewSubCommitsHelper(
	c *HelperCommon,
	refreshHelper *RefreshHelper,
) *SubCommitsHelper {
	return &SubCommitsHelper{
		c:             c,
		refreshHelper: refreshHelper,
	}
}

type ViewSubCommitsOpts struct {
	Ref                     models.Ref
	RefToShowDivergenceFrom string
	TitleRef                string
	Context                 types.Context
	ShowBranchHeads         bool
	// See SubCommitsViewModel.GetMergedHash
	MergedHash string
}

func (self *SubCommitsHelper) ViewSubCommits(opts ViewSubCommitsOpts) error {
	if err := self.refreshHelper.loadSubCommits(opts.Ref, opts.RefToShowDivergenceFrom); err != nil {
		return err
	}

	subCommitsContext := self.c.Contexts().SubCommits
	subCommitsContext.SetSelection(0)
	subCommitsContext.SetParentContext(opts.Context)
	subCommitsContext.SetWindowName(opts.Context.GetWindowName())
	subCommitsContext.SetTitleRef(utils.TruncateWithEllipsis(opts.TitleRef, 50))
	subCommitsContext.SetRef(opts.Ref)
	subCommitsContext.SetRefToShowDivergenceFrom(opts.RefToShowDivergenceFrom)
	subCommitsContext.SetShowBranchHeads(opts.ShowBranchHeads)
	subCommitsContext.SetMergedHash(opts.MergedHash)
	subCommitsContext.JumpHistory().Clear()
	subCommitsContext.ClearSearchString()
	subCommitsContext.GetView().ClearSearch()
	subCommitsContext.GetView().TitlePrefix = opts.Context.GetView().TitlePrefix

	self.c.PostRefreshUpdate(self.c.Contexts().SubCommits)

	self.c.Context().Push(self.c.Contexts().SubCommits, types.OnFocusOpts{})
	return nil
}

// showCommitsOfMergedCommit opens the sub-commits panel for the commit with
// the given hash, which a merge merges into HEAD, and returns the panel. The
// panel shows the commits of the first of refNames, the names of the refs that
// point at the commit, or of the commit itself if there are none. It is in the
// window of the branches panel, which it goes back to; that panel selects the
// branch if it is a local branch. If the panel shows the commits of the commit
// already, it leaves it as it is, with its jump history. It must be called on
// the UI thread.
func (self *SubCommitsHelper) showCommitsOfMergedCommit(hash string, refNames []string) types.Context {
	subCommits := self.c.Contexts().SubCommits
	if subCommits.GetMergedHash() == hash {
		return subCommits
	}

	ref := self.refOfCommit(hash, refNames)
	branches := self.c.Contexts().Branches
	if branch, ok := ref.(*models.Branch); ok {
		if idx := lo.IndexOf(self.c.Model().Branches, branch); idx >= 0 {
			branches.SetSelection(idx)
		}
	}
	if err := self.ViewSubCommits(ViewSubCommitsOpts{
		Ref:             ref,
		TitleRef:        ref.ShortRefName(),
		Context:         branches,
		ShowBranchHeads: branches.ShowBranchHeadsInSubCommits(),
		MergedHash:      hash,
	}); err != nil {
		self.c.ErrorToast(err.Error())
	}
	return subCommits
}

// refOfCommit returns the ref whose commits show those of the commit with the
// given hash: the first of refNames, the full names of the refs that point at
// the commit, or the commit itself if there are none. It must be called on the
// UI thread.
func (self *SubCommitsHelper) refOfCommit(hash string, refNames []string) models.Ref {
	for _, refName := range refNames {
		if name, ok := strings.CutPrefix(refName, "refs/heads/"); ok {
			if branch, found := lo.Find(self.c.Model().Branches, func(branch *models.Branch) bool {
				return branch.Name == name
			}); found {
				return branch
			}
			return &models.Branch{Name: name}
		}
		if name, ok := strings.CutPrefix(refName, "refs/remotes/"); ok {
			remoteName, branchName, _ := strings.Cut(name, "/")
			// The HEAD of a remote points at one of its branches, which is
			// in the list too
			if branchName == "HEAD" {
				continue
			}
			return &models.RemoteBranch{RemoteName: remoteName, Name: branchName}
		}
		if name, ok := strings.CutPrefix(refName, "refs/tags/"); ok {
			return &models.Tag{Name: name}
		}
	}
	return models.NewCommit(self.c.Model().HashPool, models.NewCommitOpts{Hash: hash})
}
