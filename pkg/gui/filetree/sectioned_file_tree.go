package filetree

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// FileTreeSection says which section of the files panel a node is in.
type FileTreeSection int

const (
	// The files panel shows all files in a single tree.
	NoSection FileTreeSection = iota
	UnstagedSection
	StagedSection
)

// FileIsInSection reports whether the given file has a row in the given section.
//
// A file with merge conflicts has a row in the unstaged section only. The two
// letters of its status say what each side of the merge did to it, not what is
// staged, and there is no staged half that could be unstaged or shown as a diff.
func FileIsInSection(file *models.File, section FileTreeSection) bool {
	switch section {
	case UnstagedSection:
		return file.HasUnstagedChanges
	case StagedSection:
		return file.HasStagedChanges && !file.HasMergeConflicts
	case NoSection:
	}
	return true
}

// SectionedFileTree is the tree of the files panel. Usually it is a single tree
// of all files. With gui.showStagedFilesSeparately it is two trees shown one
// after the other: one of the files that have unstaged changes, and one of the
// files that have staged changes. A file that has both is in both trees.
//
// The two trees have their own collapsed directories and their own compression
// of single-child directories.
type SectionedFileTree struct {
	common *common.Common
	first  *FileTree
	second *FileTree

	// Whether the trees are built as two sections. It is read from the config
	// when the trees are built, so that the trees and everything that reads them
	// agree about it until the next build.
	sectioned bool
}

var _ IFileTree = &SectionedFileTree{}

func NewSectionedFileTree(getFiles func() []*models.File, common *common.Common, showTree bool) *SectionedFileTree {
	return &SectionedFileTree{
		common: common,
		first:  NewFileTree(getFiles, common, showTree),
		second: NewFileTree(getFiles, common, showTree),
	}
}

func (self *SectionedFileTree) IsSectioned() bool {
	return self.sectioned
}

func (self *SectionedFileTree) firstSection() FileTreeSection {
	if self.sectioned {
		return UnstagedSection
	}
	return NoSection
}

func (self *SectionedFileTree) treeForSection(section FileTreeSection) *FileTree {
	if section == StagedSection {
		return self.second
	}
	return self.first
}

// SectionStart returns the index of the first item of the given section, which
// is also where the section's header goes.
func (self *SectionedFileTree) SectionStart(section FileTreeSection) int {
	if section == StagedSection {
		return self.first.Len()
	}
	return 0
}

// SectionBounds returns the first and last index of the section that the item
// at the given index is in.
func (self *SectionedFileTree) SectionBounds(index int) (int, int) {
	firstLen := self.first.Len()
	if !self.sectioned || index < firstLen {
		return 0, firstLen - 1
	}
	return firstLen, firstLen + self.second.Len() - 1
}

func (self *SectionedFileTree) SectionOfIndex(index int) FileTreeSection {
	if !self.sectioned {
		return NoSection
	}
	if index < self.first.Len() {
		return UnstagedSection
	}
	return StagedSection
}

func (self *SectionedFileTree) InTreeMode() bool {
	return self.first.InTreeMode()
}

func (self *SectionedFileTree) ExpandToPath(path string) {
	self.first.ExpandToPath(path)
	self.second.ExpandToPath(path)
}

func (self *SectionedFileTree) ExpandToPathInSection(path string, section FileTreeSection) {
	self.treeForSection(section).ExpandToPath(path)
}

func (self *SectionedFileTree) ToggleShowTree() {
	self.first.ToggleShowTree()
	self.second.ToggleShowTree()
}

// GetIndexForPath returns the index of the first item with the given path. In
// sections mode, that is the one in the unstaged section if the path is in
// both.
func (self *SectionedFileTree) GetIndexForPath(path string) (int, bool) {
	if index, found := self.first.GetIndexForPath(path); found {
		return index, true
	}
	return self.GetIndexForPathInSection(path, StagedSection)
}

func (self *SectionedFileTree) GetIndexForPathInSection(path string, section FileTreeSection) (int, bool) {
	index, found := self.treeForSection(section).GetIndexForPath(path)
	if !found {
		return -1, false
	}
	return self.SectionStart(section) + index, true
}

func (self *SectionedFileTree) Len() int {
	return self.first.Len() + self.second.Len()
}

func (self *SectionedFileTree) GetItem(index int) types.HasUrn {
	return nil
}

func (self *SectionedFileTree) SetTree() {
	self.sectioned = self.common.UserConfig().Gui.ShowStagedFilesSeparately
	if self.sectioned {
		// Showing only staged or only unstaged files leaves the other section
		// empty, rather than showing the other half of the files that have both.
		self.first.sectionFilter = func(file *models.File) bool {
			return self.GetStatusFilter() != DisplayStaged && FileIsInSection(file, UnstagedSection)
		}
		self.second.sectionFilter = func(file *models.File) bool {
			return self.GetStatusFilter() != DisplayUnstaged && FileIsInSection(file, StagedSection)
		}
	} else {
		self.first.sectionFilter = nil
		self.second.sectionFilter = func(*models.File) bool { return false }
	}
	self.first.SetTree()
	self.second.SetTree()
}

func (self *SectionedFileTree) IsCollapsed(path string) bool {
	return self.first.IsCollapsed(path)
}

func (self *SectionedFileTree) ToggleCollapsed(path string) {
	self.first.ToggleCollapsed(path)
}

func (self *SectionedFileTree) ToggleCollapsedInSection(path string, section FileTreeSection) {
	self.treeForSection(section).ToggleCollapsed(path)
}

func (self *SectionedFileTree) CollapsedPaths() *CollapsedPaths {
	return self.first.CollapsedPaths()
}

func (self *SectionedFileTree) CollapseAll() {
	self.first.CollapseAll()
	self.second.CollapseAll()
}

func (self *SectionedFileTree) ExpandAll() {
	self.first.ExpandAll()
	self.second.ExpandAll()
}

func (self *SectionedFileTree) GetVisualDepth(index int) int {
	firstLen := self.first.Len()
	if index < firstLen {
		return self.first.GetVisualDepth(index)
	}
	return self.second.GetVisualDepth(index - firstLen)
}

func (self *SectionedFileTree) FilterFiles(test func(*models.File) bool) []*models.File {
	return self.first.FilterFiles(test)
}

func (self *SectionedFileTree) SetStatusFilter(filter FileTreeDisplayFilter) {
	self.first.SetStatusFilter(filter)
	self.second.SetStatusFilter(filter)
}

func (self *SectionedFileTree) RememberConflictedPaths(paths []string) {
	self.first.RememberConflictedPaths(paths)
	self.second.RememberConflictedPaths(paths)
}

func (self *SectionedFileTree) ForceShowUntracked() bool {
	return self.first.ForceShowUntracked()
}

func (self *SectionedFileTree) Get(index int) *FileNode {
	firstLen := self.first.Len()
	if index < firstLen {
		return withSection(self.first.Get(index), self.firstSection())
	}
	return withSection(self.second.Get(index-firstLen), StagedSection)
}

func withSection(node *FileNode, section FileTreeSection) *FileNode {
	if node != nil {
		node.Section = section
	}
	return node
}

func (self *SectionedFileTree) GetFile(path string) *models.File {
	return self.first.GetFile(path)
}

func (self *SectionedFileTree) GetAllItems() []*FileNode {
	firstItems := lo.Map(self.first.GetAllItems(), func(node *FileNode, _ int) *FileNode {
		return withSection(node, self.firstSection())
	})
	secondItems := lo.Map(self.second.GetAllItems(), func(node *FileNode, _ int) *FileNode {
		return withSection(node, StagedSection)
	})
	return append(firstItems, secondItems...)
}

func (self *SectionedFileTree) GetAllFiles() []*models.File {
	return self.first.GetAllFiles()
}

func (self *SectionedFileTree) GetStatusFilter() FileTreeDisplayFilter {
	return self.first.GetStatusFilter()
}

// GetRoot returns the root of the first tree: of the whole tree, or in sections
// mode of the unstaged section. Use GetSectionRoot for the root of a given
// section.
func (self *SectionedFileTree) GetRoot() *FileNode {
	return withSection(self.first.GetRoot(), self.firstSection())
}

func (self *SectionedFileTree) GetSectionRoot(section FileTreeSection) *FileNode {
	if section == StagedSection {
		return withSection(self.second.GetRoot(), StagedSection)
	}
	return self.GetRoot()
}

// Sections returns each section that is shown, with its root and collapsed
// paths, in the order in which they are shown.
func (self *SectionedFileTree) Sections() []FileTreeSectionInfo {
	sections := []FileTreeSectionInfo{
		{Section: self.firstSection(), Root: self.GetRoot(), CollapsedPaths: self.first.CollapsedPaths()},
	}
	if self.sectioned {
		sections = append(sections, FileTreeSectionInfo{
			Section: StagedSection, Root: self.GetSectionRoot(StagedSection), CollapsedPaths: self.second.CollapsedPaths(),
		})
	}
	return sections
}

type FileTreeSectionInfo struct {
	Section        FileTreeSection
	Root           *FileNode
	CollapsedPaths *CollapsedPaths
}

func (self *SectionedFileTree) SetTextFilter(filter string, useFuzzySearch bool) {
	self.first.SetTextFilter(filter, useFuzzySearch)
	self.second.SetTextFilter(filter, useFuzzySearch)
}

func (self *SectionedFileTree) GetTextFilter() string {
	return self.first.GetTextFilter()
}
