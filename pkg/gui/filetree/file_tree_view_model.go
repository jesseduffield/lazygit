package filetree

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type IFileTreeViewModel interface {
	IFileTree
	types.IListCursor
}

// This combines our FileTree struct with a cursor that retains information about
// which item is selected. It also contains logic for repositioning that cursor
// after the files are refreshed
type FileTreeViewModel struct {
	types.IListCursor
	*SectionedFileTree
	searchHistory *utils.HistoryBuffer[string]
}

var _ IFileTreeViewModel = &FileTreeViewModel{}

func NewFileTreeViewModel(getFiles func() []*models.File, common *common.Common, showTree bool) *FileTreeViewModel {
	fileTree := NewSectionedFileTree(getFiles, common, showTree)
	listCursor := traits.NewListCursor(fileTree.Len)
	listCursor.SetRangeBounds(fileTree.SectionBounds)
	return &FileTreeViewModel{
		SectionedFileTree: fileTree,
		IListCursor:       listCursor,
		searchHistory:     utils.NewHistoryBuffer[string](1000),
	}
}

func (self *FileTreeViewModel) GetSelected() *FileNode {
	if self.Len() == 0 {
		return nil
	}

	return self.Get(self.GetSelectedLineIdx())
}

func (self *FileTreeViewModel) GetSelectedItemId() string {
	item := self.GetSelected()
	if item == nil {
		return ""
	}

	return item.ID()
}

func (self *FileTreeViewModel) GetSelectedItems() ([]*FileNode, int, int) {
	if self.Len() == 0 {
		return nil, 0, 0
	}

	startIdx, endIdx := self.GetSelectionRange()

	nodes := []*FileNode{}
	for i := startIdx; i <= endIdx; i++ {
		nodes = append(nodes, self.Get(i))
	}

	return nodes, startIdx, endIdx
}

func (self *FileTreeViewModel) GetSelectedItemIds() ([]string, int, int) {
	selectedItems, startIdx, endIdx := self.GetSelectedItems()

	ids := lo.Map(selectedItems, func(item *FileNode, _ int) string {
		return item.ID()
	})

	return ids, startIdx, endIdx
}

func (self *FileTreeViewModel) GetSelectedFile() *models.File {
	node := self.GetSelected()
	if node == nil {
		return nil
	}

	return node.File
}

func (self *FileTreeViewModel) GetSelectedPath() string {
	node := self.GetSelected()
	if node == nil {
		return ""
	}

	return node.GetPath()
}

func (self *FileTreeViewModel) SetTree() {
	selectedNode := self.GetSelected()
	prevNodes := self.GetAllItems()
	prevSelectedLineIdx := self.GetSelectedLineIdx()

	self.SectionedFileTree.SetTree()

	if selectedNode != nil {
		// If the selected file has become the old half of a rename, e.g. because
		// its deletion was staged, make sure the rename is visible so that the
		// selection can move to it.
		for _, section := range self.Sections() {
			for _, node := range section.Root.GetLeaves() {
				if node.File.PreviousPath == selectedNode.GetPath() {
					self.ExpandToPathInSection(node.GetInternalPath(), section.Section)
				}
			}
		}

		newNodes := self.GetAllItems()
		newIdx := self.findNewSelectedIdxInSection(prevNodes, prevSelectedLineIdx, newNodes)
		if newIdx != -1 && newIdx != prevSelectedLineIdx {
			self.SetSelection(newIdx)
		}
	}

	self.ClampSelection()
}

// sameSection reports whether two nodes are in the same section of the files
// panel. A node of the single tree that the panel shows when it has no
// sections is in the same section as any node.
func sameSection(a *FileNode, b *FileNode) bool {
	return a.Section == b.Section || a.Section == NoSection || b.Section == NoSection
}

// findNewSelectedIdxInSection finds where the selection goes after a refresh.
// In sections mode, it stays in the section it was in: a file that left the
// section is followed by the next one in the section, or if there is none, by
// the one before it. Only once the section is empty does the selection follow
// the file into the other section.
func (self *FileTreeViewModel) findNewSelectedIdxInSection(prevNodes []*FileNode, prevSelectedLineIdx int, currNodes []*FileNode) int {
	if !self.IsSectioned() {
		return self.findNewSelectedIdx(prevNodes[prevSelectedLineIdx:], currNodes)
	}

	selectedNode := prevNodes[prevSelectedLineIdx]
	inSection := func(nodes []*FileNode) []*FileNode {
		return lo.Filter(nodes, func(node *FileNode, _ int) bool { return sameSection(node, selectedNode) })
	}
	candidates := inSection(prevNodes[prevSelectedLineIdx:])
	candidates = append(candidates, lo.Reverse(inSection(prevNodes[:prevSelectedLineIdx]))...)

	if idx := self.findNewSelectedIdx(candidates, maskOtherSections(currNodes, selectedNode)); idx != -1 {
		return idx
	}

	return self.findNewSelectedIdx([]*FileNode{selectedNode}, currNodes)
}

// maskOtherSections returns the nodes in the same section as the given node,
// with the nodes of other sections replaced by nil, so that indices into the
// result are still indices into the list.
func maskOtherSections(nodes []*FileNode, node *FileNode) []*FileNode {
	return lo.Map(nodes, func(n *FileNode, _ int) *FileNode {
		if sameSection(n, node) {
			return n
		}
		return nil
	})
}

// Let's try to find our file again and move the cursor to that.
// If we can't find our file, it was probably just removed by the user. In that
// case, we go looking for where the next file has been moved to. Given that the
// user could have removed a whole directory, we continue iterating through the old
// nodes until we find one that exists in the new set of nodes, then move the cursor
// to that.
// prevNodes starts from our previously selected node because we don't need to consider anything above that
//
// A compressed directory node stands for every directory that was squished
// into it, so it matches any new node that stands for at least one of the same
// directories. When a compressed directory splits into several nodes because
// a file appeared in another of its subdirectories, the topmost of these nodes
// comes first in currNodes and takes over the selection; this keeps the cursor
// on the same line.
func (self *FileTreeViewModel) findNewSelectedIdx(prevNodes []*FileNode, currNodes []*FileNode) int {
	// Paths are compared as the user sees them, without the "./" prefix of the
	// root item, so that they line up with the names of a rename.
	getPaths := func(node *FileNode) []string {
		if node == nil {
			return nil
		}
		if node.File != nil && node.File.IsRename() {
			return node.File.Names()
		}
		return node.GetPaths()
	}

	for _, prevNode := range prevNodes {
		selectedPaths := getPaths(prevNode)

		for idx, node := range currNodes {
			if node == nil {
				continue
			}
			paths := getPaths(node)

			// If you started off with a rename selected, and now it's broken in two, we want you to jump to the new file, not the old file.
			// This is because the new should be in the same position as the rename was meaning less cursor jumping
			foundOldFileInRename := prevNode.File != nil && prevNode.File.IsRename() && node.GetPath() == prevNode.File.PreviousPath
			foundNode := utils.StringArraysOverlap(paths, selectedPaths) && !foundOldFileInRename
			if foundNode {
				return idx
			}
		}
	}

	return -1
}

func (self *FileTreeViewModel) SetStatusFilter(filter FileTreeDisplayFilter) {
	self.SectionedFileTree.SetStatusFilter(filter)
	self.IListCursor.SetSelection(0)
}

func (self *FileTreeViewModel) SetStatusFilterPreservingSelection(filter FileTreeDisplayFilter) {
	self.preserveSelection(func() {
		self.SetStatusFilter(filter)
	})
}

func (self *FileTreeViewModel) preserveSelection(f func()) {
	selectedNode := self.GetSelected()
	var selectedPath string
	section := NoSection
	if selectedNode != nil {
		selectedPath = selectedNode.GetInternalPath()
		section = selectedNode.Section
	}

	f()

	if selectedPath != "" {
		self.ExpandToPathInSection(selectedPath, section)
		if idx, found := self.indexForPath(selectedPath, section); found {
			self.SetSelection(idx)
			return
		}
	}
	self.ClampSelection()
}

// indexForPath returns the index of the item with the given path in the given
// section, or of the first item with the path if the section is NoSection.
func (self *FileTreeViewModel) indexForPath(path string, section FileTreeSection) (int, bool) {
	if section == NoSection || !self.IsSectioned() {
		return self.GetIndexForPath(path)
	}
	return self.GetIndexForPathInSection(path, section)
}

// ToggleCollapsedNode collapses or expands the given directory node in the
// section it is in.
func (self *FileTreeViewModel) ToggleCollapsedNode(node *FileNode) {
	self.ToggleCollapsedInSection(node.GetInternalPath(), node.Section)
}

// If we're going from flat to tree we want to select the same file.
// If we're going from tree to flat and we have a file selected we want to select that.
// If instead we've selected a directory we need to select the first file in that directory.
func (self *FileTreeViewModel) ToggleShowTree() {
	selectedNode := self.GetSelected()

	self.SectionedFileTree.ToggleShowTree()

	if selectedNode == nil {
		return
	}
	path := selectedNode.path

	if self.InTreeMode() {
		self.ExpandToPathInSection(path, selectedNode.Section)
	} else if len(selectedNode.Children) > 0 {
		path = selectedNode.GetLeaves()[0].path
	}

	index, found := self.indexForPath(path, selectedNode.Section)
	if found {
		self.SetSelectedLineIdx(index)
	}
}

func (self *FileTreeViewModel) CollapseAll() {
	selectedNode := self.GetSelected()

	self.SectionedFileTree.CollapseAll()
	if selectedNode == nil {
		return
	}

	topLevelPath := strings.Split(selectedNode.path, "/")[0]
	index, found := self.indexForPath(topLevelPath, selectedNode.Section)
	if found {
		self.SetSelectedLineIdx(index)
	}
}

func (self *FileTreeViewModel) ExpandAll() {
	selectedNode := self.GetSelected()

	self.SectionedFileTree.ExpandAll()

	if selectedNode == nil {
		return
	}

	index, found := self.indexForPath(selectedNode.path, selectedNode.Section)
	if found {
		self.SetSelectedLineIdx(index)
	}
}

// IFilterableContext methods

func (self *FileTreeViewModel) SetFilter(filter string, useFuzzySearch bool) {
	self.SectionedFileTree.SetTextFilter(filter, useFuzzySearch)
}

func (self *FileTreeViewModel) GetFilter() string {
	return self.SectionedFileTree.GetTextFilter()
}

func (self *FileTreeViewModel) ClearFilter() {
	self.preserveSelection(func() {
		self.SectionedFileTree.SetTextFilter("", false)
	})
}

func (self *FileTreeViewModel) ReApplyFilter(useFuzzySearch bool) {
	self.SectionedFileTree.SetTextFilter(self.SectionedFileTree.GetTextFilter(), useFuzzySearch)
}

func (self *FileTreeViewModel) IsFiltering() bool {
	return self.SectionedFileTree.GetTextFilter() != ""
}

// used for type switch
func (self *FileTreeViewModel) IsFilterableContext() {}

func (self *FileTreeViewModel) GetSearchHistory() *utils.HistoryBuffer[string] {
	return self.searchHistory
}
