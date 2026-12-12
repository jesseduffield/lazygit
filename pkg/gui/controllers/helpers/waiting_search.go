package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// waitingSearchContext is the context of a list that a search can wait in for
// its first match to arrive
type waitingSearchContext interface {
	types.ISearchableContext
	GetSelectedLineIdx() int
	GetSelectedItemId() string
}

// waitingSearch is a search that found no matches when the user started it,
// in a list whose items were still loading. It is to go to the first match
// that arrives, unless the user moves on before. It must only be used on the
// UI thread.
type waitingSearch struct {
	context      waitingSearchContext
	searchString string
	// The selection of the list when the search started. In an empty list, it
	// is the top item, which the first items to arrive select.
	selectedIdx    int
	selectedItemId string
}

// newWaitingSearch makes the search that goes on in context wait for its
// first match
func newWaitingSearch(context waitingSearchContext) *waitingSearch {
	return &waitingSearch{
		context:      context,
		searchString: context.GetSearchString(),
		// An empty list has no selection, which is index -1
		selectedIdx:    max(context.GetSelectedLineIdx(), 0),
		selectedItemId: context.GetSelectedItemId(),
	}
}

// userMovedOn returns whether the user did something in the list that going
// to the match would undo: ending or replacing the search, or moving the
// selection. SearchHelper.ContextActivated handles focusing another context.
func (self *waitingSearch) userMovedOn() bool {
	return self.context.GetSearchString() != self.searchString ||
		self.selectionMoved()
}

// selectionMoved returns whether the user moved the selection of the list. If
// only the selected item changed, or only its index, a refresh did it: the
// first items to arrive in an empty list select the top one, and items that
// arrive above the selected one keep it selected.
func (self *waitingSearch) selectionMoved() bool {
	return self.context.GetSelectedLineIdx() != self.selectedIdx &&
		self.context.GetSelectedItemId() != self.selectedItemId
}
