package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

type fakeWaitingSearchContext struct {
	types.ISearchableContext
	searchString   string
	selectedIdx    int
	selectedItemId string
}

func (self *fakeWaitingSearchContext) GetKind() types.ContextKind {
	return types.SIDE_CONTEXT
}

func (self *fakeWaitingSearchContext) GetSearchString() string {
	return self.searchString
}

func (self *fakeWaitingSearchContext) GetSelectedLineIdx() int {
	return self.selectedIdx
}

func (self *fakeWaitingSearchContext) GetSelectedItemId() string {
	return self.selectedItemId
}

type fakeContextOfKind struct {
	types.Context
	kind types.ContextKind
}

func (self *fakeContextOfKind) GetKind() types.ContextKind {
	return self.kind
}

func TestWaitingSearchUserMovedOn(t *testing.T) {
	tests := []struct {
		name          string
		selectedIdx   int
		selectedId    string
		change        func(context *fakeWaitingSearchContext)
		expectedMoved bool
	}{
		{
			name:          "nothing changed",
			selectedIdx:   3,
			selectedId:    "c",
			change:        func(context *fakeWaitingSearchContext) {},
			expectedMoved: false,
		},
		{
			name:        "the user moved the selection",
			selectedIdx: 3,
			selectedId:  "c",
			change: func(context *fakeWaitingSearchContext) {
				context.selectedIdx = 4
				context.selectedItemId = "d"
			},
			expectedMoved: true,
		},
		{
			name:        "the first items arrived in an empty list",
			selectedIdx: -1,
			selectedId:  "",
			change: func(context *fakeWaitingSearchContext) {
				context.selectedIdx = 0
				context.selectedItemId = "a"
			},
			expectedMoved: false,
		},
		{
			name:        "the user moved the selection after the first items arrived",
			selectedIdx: -1,
			selectedId:  "",
			change: func(context *fakeWaitingSearchContext) {
				context.selectedIdx = 3
				context.selectedItemId = "c"
			},
			expectedMoved: true,
		},
		{
			name:        "items arrived above the selected one",
			selectedIdx: 3,
			selectedId:  "c",
			change: func(context *fakeWaitingSearchContext) {
				context.selectedIdx = 5
			},
			expectedMoved: false,
		},
		{
			name:        "the user ended the search",
			selectedIdx: 3,
			selectedId:  "c",
			change: func(context *fakeWaitingSearchContext) {
				context.searchString = ""
			},
			expectedMoved: true,
		},
		{
			name:        "the user searched for something else",
			selectedIdx: 3,
			selectedId:  "c",
			change: func(context *fakeWaitingSearchContext) {
				context.searchString = "other"
			},
			expectedMoved: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := &fakeWaitingSearchContext{
				searchString:   "abc",
				selectedIdx:    test.selectedIdx,
				selectedItemId: test.selectedId,
			}
			waiting := newWaitingSearch(context)

			test.change(context)
			assert.Equal(t, test.expectedMoved, waiting.userMovedOn())
		})
	}
}

func TestWaitingSearchIsGivenUpWhenAnotherContextGetsTheFocus(t *testing.T) {
	list := &fakeWaitingSearchContext{searchString: "abc"}
	helper := &SearchHelper{waiting: newWaitingSearch(list)}

	helper.ContextActivated(&fakeContextOfKind{kind: types.TEMPORARY_POPUP})
	helper.ContextActivated(&fakeContextOfKind{kind: types.PERSISTENT_POPUP})
	helper.ContextActivated(list)
	assert.NotNil(t, helper.waiting, "popups and the list itself don't count")

	helper.ContextActivated(&fakeContextOfKind{kind: types.SIDE_CONTEXT})
	assert.Nil(t, helper.waiting)

	helper.waiting = newWaitingSearch(list)
	helper.ContextActivated(&fakeContextOfKind{kind: types.MAIN_CONTEXT})
	assert.Nil(t, helper.waiting)
}
