package helpers

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// HandPickedRefsHelper manages the refs whose commits the user picked for the
// commits panel to show, in addition to those of the checked-out branch, and
// whether or not the whole git graph is shown. They are kept in state.yml for
// each repository, and shared by its worktrees.
type HandPickedRefsHelper struct {
	c *HelperCommon
}

func NewHandPickedRefsHelper(c *HelperCommon) *HandPickedRefsHelper {
	return &HandPickedRefsHelper{
		c: c,
	}
}

// LoadHandPickedRefs returns the hand-picked refs of the repository whose git
// directory is gitDir, as appState has them
func LoadHandPickedRefs(appState *config.AppState, gitDir string) types.HandPickedRefs {
	return withRefsChanged(appState.HandPickedRefs[gitDir], nil, nil)
}

// Toggle picks refs for the commits panel, or, if all of them are picked
// already, stops showing them there
func (self *HandPickedRefsHelper) Toggle(refs []models.Ref) {
	names := lo.Map(refs, func(ref models.Ref, _ int) string { return ref.FullRefName() })
	if lo.EveryBy(refs, self.c.Model().HandPickedRefs.Includes) {
		self.update(nil, names)
	} else {
		self.update(names, nil)
	}
}

// Remove stops showing the refs named names in the commits panel
func (self *HandPickedRefsHelper) Remove(names []string) {
	self.update(nil, names)
}

// RenameBranch keeps a hand-picked branch hand-picked after lazygit renamed it
// from oldName to newName
func (self *HandPickedRefsHelper) RenameBranch(oldName string, newName string) {
	oldBranch := &models.Branch{Name: oldName}
	if self.c.Model().HandPickedRefs.Includes(oldBranch) {
		self.change([]string{(&models.Branch{Name: newName}).FullRefName()}, []string{oldBranch.FullRefName()})
	}
}

// Forget removes the refs named names, which don't exist anymore, from the
// hand-picked refs. The commits panel didn't show their commits anyway.
func (self *HandPickedRefsHelper) Forget(names []string) {
	self.change(nil, names)
}

// Reload reads the hand-picked refs from state.yml again, and shows them if
// they changed. Another lazygit instance may have changed them, for example one
// in another worktree of the repository.
func (self *HandPickedRefsHelper) Reload() {
	refs := LoadHandPickedRefs(self.c.ReadAppState(), self.c.Git().RepoPaths.RepoGitDirPath())
	if slices.Equal(refs, self.c.Model().HandPickedRefs) {
		return
	}
	self.c.Model().HandPickedRefs = refs
	self.showChange()
}

// update adds the refs named add to the hand-picked refs, removes those named
// remove, and shows the change
func (self *HandPickedRefsHelper) update(add []string, remove []string) {
	self.change(add, remove)
	self.showChange()
}

// showChange shows a change of the hand-picked refs in the commits panel and in
// the panels of the refs
func (self *HandPickedRefsHelper) showChange() {
	self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMITS}})
	self.c.PostRefreshUpdate(self.c.Contexts().Branches)
	self.c.PostRefreshUpdate(self.c.Contexts().RemoteBranches)
	self.c.PostRefreshUpdate(self.c.Contexts().Tags)
}

// change adds the refs named add to the hand-picked refs in the model, and
// removes those named remove. It saves the change in state.yml right away, so
// that a later read of the file has it, for example when the user switches to
// another worktree of the repository.
func (self *HandPickedRefsHelper) change(add []string, remove []string) {
	self.c.Model().HandPickedRefs = withRefsChanged(self.c.Model().HandPickedRefs, add, remove)

	gitDir := self.c.Git().RepoPaths.RepoGitDirPath()
	self.c.UpdateAppState(func(state *config.AppState) {
		refs := withRefsChanged(state.HandPickedRefs[gitDir], add, remove)
		if len(refs) == 0 {
			delete(state.HandPickedRefs, gitDir)
			return
		}
		if state.HandPickedRefs == nil {
			state.HandPickedRefs = map[string][]string{}
		}
		state.HandPickedRefs[gitDir] = refs
	})
}

// withRefsChanged returns the sorted names of refs, without those of remove,
// and with those of add. It doesn't modify refs; others may still use it.
func withRefsChanged(refs []string, add []string, remove []string) []string {
	result := lo.Uniq(slices.Concat(lo.Without(refs, remove...), add))
	slices.Sort(result)
	return result
}
