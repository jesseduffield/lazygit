package gui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

const HORIZONTAL_SCROLL_FACTOR = 3

func (gui *Gui) scrollUpView(view *gocui.View) {
	view.ScrollUp(gui.c.UserConfig().Gui.ScrollHeight)
}

func (gui *Gui) scrollDownView(view *gocui.View) {
	view.ScrollDown(gui.c.UserConfig().Gui.ScrollHeight)
	gui.readLinesToFillView(view)
}

func (gui *Gui) scrollUpMain() error {
	view := gui.mainSectionView()

	if view.Name() == "mergeConflicts" {
		// although we have this same logic in the controller, this method can be invoked
		// via the global scroll up/down keybindings, as opposed to just the mouse wheel keybinding.
		// It would be nice to have a concept of a global keybinding that runs on the top context in a
		// window but that might be overkill for this one use case.
		gui.State.Contexts.MergeConflicts.SetUserScrolling(true)
	}

	gui.scrollUpView(view)

	return nil
}

func (gui *Gui) scrollDownMain() error {
	view := gui.mainSectionView()

	if view.Name() == "mergeConflicts" {
		gui.State.Contexts.MergeConflicts.SetUserScrolling(true)
	}

	gui.scrollDownView(view)

	return nil
}

// mainSectionView returns the view that the keys for scrolling the main section act
// on: the pane the focus is in when it is in one of them, and otherwise the pane the
// section is showing — which is the lower one whenever it has the section to itself.
func (gui *Gui) mainSectionView() *gocui.View {
	if gui.c.Context().Current().GetWindowName() == "secondary" ||
		gui.State.MainPanes == types.SecondaryPaneOnly {
		return gui.secondaryView()
	}
	return gui.mainView()
}

func (gui *Gui) mainView() *gocui.View {
	viewName := gui.helpers.Window.GetViewNameForWindow("main")
	view, _ := gui.g.View(viewName)
	return view
}

func (gui *Gui) secondaryView() *gocui.View {
	viewName := gui.helpers.Window.GetViewNameForWindow("secondary")
	view, _ := gui.g.View(viewName)
	return view
}

func (gui *Gui) scrollUpSecondary() error {
	gui.scrollUpView(gui.secondaryView())

	return nil
}

func (gui *Gui) scrollDownSecondary() error {
	secondaryView := gui.secondaryView()

	gui.scrollDownView(secondaryView)

	return nil
}

func (gui *Gui) scrollUpConfirmationPanel() error {
	gui.scrollUpView(gui.Views.Confirmation)

	return nil
}

func (gui *Gui) scrollDownConfirmationPanel() error {
	gui.scrollDownView(gui.Views.Confirmation)

	return nil
}

func (gui *Gui) pageUpConfirmationPanel() error {
	gui.Views.Confirmation.ScrollUp(gui.Contexts().Confirmation.GetViewTrait().PageDelta())

	return nil
}

func (gui *Gui) pageDownConfirmationPanel() error {
	gui.Views.Confirmation.ScrollDown(gui.Contexts().Confirmation.GetViewTrait().PageDelta())

	return nil
}

func (gui *Gui) goToConfirmationPanelTop() error {
	gui.Views.Confirmation.ScrollUp(gui.Views.Confirmation.ViewLinesHeight())

	return nil
}

func (gui *Gui) goToConfirmationPanelBottom() error {
	gui.Views.Confirmation.ScrollDown(gui.Views.Confirmation.ViewLinesHeight())

	return nil
}

func (gui *Gui) handleCopySelectedSideContextItemToClipboard() error {
	return gui.handleCopySelectedSideContextItemToClipboardWithTruncation(-1)
}

func (gui *Gui) handleCopySelectedSideContextItemCommitHashToClipboard() error {
	return gui.handleCopySelectedSideContextItemToClipboardWithTruncation(
		gui.UserConfig().Git.TruncateCopiedCommitHashesTo)
}

func (gui *Gui) handleCopySelectedSideContextItemToClipboardWithTruncation(maxWidth int) error {
	// important to note that this assumes we've selected an item in a side context
	currentSideContext := gui.c.Context().CurrentSide()
	if currentSideContext == nil {
		return nil
	}

	listContext, ok := currentSideContext.(types.IListContext)
	if !ok {
		return nil
	}

	itemIds, _, _ := listContext.GetSelectedItemIds()

	// Some items have no ID, e.g. update-ref todos in the commits panel
	itemIds = lo.Compact(itemIds)

	if maxWidth > 0 {
		itemIds = lo.Map(itemIds, func(itemId string, _ int) string {
			return itemId[:min(len(itemId), maxWidth)]
		})
	}

	return gui.copyItemsToClipboard(itemIds)
}

func (gui *Gui) handleCopySelectedWorktreeNameToClipboard() error {
	worktrees, _, _ := gui.State.Contexts.Worktrees.GetSelectedItems()

	return gui.copyItemsToClipboard(lo.Map(worktrees, func(worktree *models.Worktree, _ int) string {
		return worktree.Name
	}))
}

func (gui *Gui) copyItemsToClipboard(items []string) error {
	if len(items) == 0 {
		return nil
	}

	var text, toast string
	if len(items) == 1 {
		text = items[0]
		truncatedText := utils.TruncateWithEllipsis(strings.ReplaceAll(text, "\n", " "), 50)
		toast = fmt.Sprintf("'%s' %s", truncatedText, gui.c.Tr.CopiedToClipboard)
	} else {
		text = strings.Join(items, "\n") + "\n"
		toast = utils.ResolvePlaceholderString(gui.c.Tr.ItemsCopiedToClipboard,
			map[string]string{"count": strconv.Itoa(len(items))})
	}

	gui.c.LogAction(gui.c.Tr.Actions.CopyToClipboard)
	if err := gui.os.CopyToClipboard(text); err != nil {
		return err
	}

	gui.c.Toast(toast)

	return nil
}

func (gui *Gui) setCaption(caption string) {
	gui.Views.Options.FgColor = gocui.ColorWhite
	gui.Views.Options.FgColor |= gocui.AttrBold
	gui.Views.Options.SetContent(captionPrefix + " " + style.FgCyan.SetBold().Sprint(caption))
	gui.c.Render()
}

var captionPrefix = ""

func (gui *Gui) setCaptionPrefix(prefix string) {
	gui.Views.Options.FgColor = gocui.ColorWhite
	gui.Views.Options.FgColor |= gocui.AttrBold

	captionPrefix = prefix

	gui.Views.Options.SetContent(prefix)
	gui.c.Render()
}
