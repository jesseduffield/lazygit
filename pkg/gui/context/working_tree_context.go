package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type WorkingTreeContext struct {
	*filetree.FileTreeViewModel
	*ListContextTrait
}

var (
	_ types.IListContext        = (*WorkingTreeContext)(nil)
	_ types.IFilterableContext  = (*WorkingTreeContext)(nil)
	_ types.DiffMainViewContext = (*WorkingTreeContext)(nil)
)

func (self *WorkingTreeContext) GetDiffMainViewType() types.DiffMainViewType {
	return types.DiffMainViewTypeStaging
}

// IndexForGotoBottom goes from the unstaged section to the beginning of the
// staged one before it goes to the bottom of the list.
func (self *WorkingTreeContext) IndexForGotoBottom() int {
	viewModel := self.FileTreeViewModel
	stagedStart := viewModel.SectionStart(filetree.StagedSection)
	if viewModel.IsSectioned() && viewModel.GetSelectedLineIdx() < stagedStart && stagedStart < viewModel.Len() {
		return stagedStart
	}
	return viewModel.Len() - 1
}

// IndexForGotoTop goes from further down in the staged section to its
// beginning before it goes to the top of the list.
func (self *WorkingTreeContext) IndexForGotoTop() int {
	viewModel := self.FileTreeViewModel
	stagedStart := viewModel.SectionStart(filetree.StagedSection)
	if viewModel.IsSectioned() && viewModel.GetSelectedLineIdx() > stagedStart {
		return stagedStart
	}
	return 0
}

func NewWorkingTreeContext(c *ContextCommon) *WorkingTreeContext {
	viewModel := filetree.NewFileTreeViewModel(
		func() []*models.File { return c.Model().Files },
		c.Common,
		c.UserConfig().Gui.ShowFileTree,
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		showFileIcons := icons.IsIconEnabled() && c.UserConfig().Gui.ShowFileIcons
		showNumstat := c.UserConfig().Gui.ShowNumstatInFilesView
		lines := presentation.RenderFileTree(viewModel.SectionedFileTree, c.Model().Submodules, showFileIcons, showNumstat, &c.UserConfig().Gui.CustomIcons, c.UserConfig().Gui.ShowRootItemInFileTree, c.Tr)
		return lo.Map(lines, func(line string, _ int) []string {
			return []string{line}
		})
	}

	getNonModelItems := func() []*NonModelItem {
		// With no files at all, which is common, the two headers would be the only
		// thing in the panel, so they are left out.
		if !viewModel.IsSectioned() || viewModel.Len() == 0 {
			return nil
		}
		return []*NonModelItem{
			{Index: 0, Content: formatListSectionHeader(c.Tr.UnstagedChanges)},
			{Index: viewModel.SectionStart(filetree.StagedSection), Content: formatListSectionHeader(c.Tr.StagedChanges)},
		}
	}

	ctx := &WorkingTreeContext{
		FileTreeViewModel: viewModel,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:       c.Views().Files,
				WindowName: "files",
				Key:        FILES_CONTEXT_KEY,
				Kind:       types.SIDE_CONTEXT,
				Focusable:  true,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
				getNonModelItems:  getNonModelItems,
			},
			c: c,
		},
	}

	return ctx
}
