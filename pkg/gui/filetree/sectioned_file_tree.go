package filetree

import (
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// FileTreeSection says which section of the files panel a node is in.
type FileTreeSection int

const (
	// The files panel shows all files in a single tree, without sections.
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
// of all files. With gui.separateStagedAndUnstagedFiles it is two trees, shown
// one after the other: one of the files that have unstaged changes, and one of
// the files that have staged changes. A file that has both is in both trees.
//
// The two trees have their own compression of single-child directories. A
// directory that is in both trees can be collapsed in one and expanded in the
// other. As long as it is in only one of them, the trees share its state, so
// that it stays the same when the directory moves to the other tree.
//
// Since a path can be in both sections, every method that looks up a path takes
// the section to look in. NoSection stands for the first tree, which is the
// whole tree without sections.
type SectionedFileTree struct {
	common *common.Common
	// The whole tree, or the unstaged section
	first *FileTree
	// The staged section, or empty
	second *FileTree

	// Whether the trees are built as two sections. It is read from the config
	// when the trees are built, so that the trees and everything that reads them
	// agree about it until the next build.
	sectioned bool

	// The internal paths of the directories that contain files of each tree as of
	// the last call to SetTree. They include directories that the trees don't show
	// because of a filter, or because they show a flat list.
	firstDirectories  *set.Set[string]
	secondDirectories *set.Set[string]
}

func NewSectionedFileTree(getFiles func() []*models.File, common *common.Common, showTree bool) *SectionedFileTree {
	self := &SectionedFileTree{
		common:            common,
		firstDirectories:  set.New[string](),
		secondDirectories: set.New[string](),
	}
	self.first = NewFileTree(getFiles, common, showTree)
	// Without sections, the second tree is empty. Giving it no files at all,
	// rather than filtering all of them out, saves copying the list of files
	// for nothing, which matters in a working tree with many of them.
	self.second = NewFileTree(func() []*models.File {
		if !self.sectioned {
			return nil
		}
		return getFiles()
	}, common, showTree)
	// Showing only staged or only unstaged files leaves the other section
	// empty, rather than showing the other half of the files that have both.
	self.second.sectionFilter = func(file *models.File) bool {
		return self.GetStatusFilter() != DisplayUnstaged && FileIsInSection(file, StagedSection)
	}
	return self
}

func (self *SectionedFileTree) IsSectioned() bool {
	return self.sectioned
}

// SectionOfSide returns the section that shows the staged or the unstaged
// changes of files, or NoSection if the tree has no sections.
func (self *SectionedFileTree) SectionOfSide(staged bool) FileTreeSection {
	switch {
	case !self.sectioned:
		return NoSection
	case staged:
		return StagedSection
	default:
		return UnstagedSection
	}
}

func (self *SectionedFileTree) sectionOfFirstTree() FileTreeSection {
	return self.SectionOfSide(false)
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
	if index < firstLen {
		return 0, firstLen - 1
	}
	return firstLen, firstLen + self.second.Len() - 1
}

func (self *SectionedFileTree) InTreeMode() bool {
	return self.first.InTreeMode()
}

func (self *SectionedFileTree) ExpandToPath(path string, section FileTreeSection) {
	self.treeForSection(section).ExpandToPath(path)
}

func (self *SectionedFileTree) ToggleShowTree() {
	self.first.ToggleShowTree()
	self.second.ToggleShowTree()
}

func (self *SectionedFileTree) GetIndexForPath(path string, section FileTreeSection) (int, bool) {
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
	// Unimplemented because we don't yet need to show inline statuses in the files view
	return nil
}

func (self *SectionedFileTree) SetTree() {
	// This must come first, because it needs to know which directories were in
	// each tree while the user collapsed and expanded them.
	self.shareCollapsedStates()

	self.sectioned = self.common.UserConfig().Gui.SeparateStagedAndUnstagedFiles
	self.first.sectionFilter = nil
	if self.sectioned {
		self.first.sectionFilter = func(file *models.File) bool {
			return self.GetStatusFilter() != DisplayStaged && FileIsInSection(file, UnstagedSection)
		}
	}
	self.first.SetTree()
	self.second.SetTree()

	self.firstDirectories = self.directoriesInSection(self.sectionOfFirstTree())
	self.secondDirectories = self.directoriesInSection(StagedSection)
}

// shareCollapsedStates copies the state of every directory that is in only one
// of the trees to the other tree.
func (self *SectionedFileTree) shareCollapsedStates() {
	first := self.first.CollapsedPaths()
	second := self.second.CollapsedPaths()
	for _, path := range lo.Union(first.ToSlice(), second.ToSlice()) {
		inFirst := self.firstDirectories.Includes(path)
		inSecond := self.secondDirectories.Includes(path)
		if inFirst && !inSecond {
			second.CopyStateFrom(first, path)
		} else if inSecond && !inFirst {
			first.CopyStateFrom(second, path)
		}
	}
}

// directoriesInSection returns the internal paths of all directories that
// contain files of the given section, regardless of any filters.
func (self *SectionedFileTree) directoriesInSection(section FileTreeSection) *set.Set[string] {
	directories := set.New[string]()
	showRootItem := self.common.UserConfig().Gui.ShowRootItemInFileTree
	for _, file := range self.treeForSection(section).GetAllFiles() {
		if !FileIsInSection(file, section) {
			continue
		}

		path := InternalTreePathForFilePath(file.Path, showRootItem)
		for i := strings.LastIndexByte(path, '/'); i != -1; i = strings.LastIndexByte(path, '/') {
			path = path[:i]
			if directories.Includes(path) {
				// The directories above it have been added along with it.
				break
			}
			directories.Add(path)
		}
	}
	return directories
}

func (self *SectionedFileTree) ToggleCollapsed(path string, section FileTreeSection) {
	self.treeForSection(section).ToggleCollapsed(path)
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
		return withSection(self.first.Get(index), self.sectionOfFirstTree())
	}
	return withSection(self.second.Get(index-firstLen), StagedSection)
}

func withSection(node *FileNode, section FileTreeSection) *FileNode {
	if node != nil {
		node.Section = section
	}
	return node
}

// GetFile returns the file with the given path, whether or not the tree shows
// it.
func (self *SectionedFileTree) GetFile(path string) *models.File {
	return self.first.GetFile(path)
}

func (self *SectionedFileTree) GetAllItems() []*FileNode {
	firstItems := lo.Map(self.first.GetAllItems(), func(node *FileNode, _ int) *FileNode {
		return withSection(node, self.sectionOfFirstTree())
	})
	secondItems := lo.Map(self.second.GetAllItems(), func(node *FileNode, _ int) *FileNode {
		return withSection(node, StagedSection)
	})
	return append(firstItems, secondItems...)
}

func (self *SectionedFileTree) GetStatusFilter() FileTreeDisplayFilter {
	return self.first.GetStatusFilter()
}

func (self *SectionedFileTree) GetRoot(section FileTreeSection) *FileNode {
	if section == StagedSection {
		return withSection(self.second.GetRoot(), StagedSection)
	}
	return withSection(self.first.GetRoot(), self.sectionOfFirstTree())
}

// FileTreeSectionInfo is what it takes to render a section of the files panel.
type FileTreeSectionInfo struct {
	Section        FileTreeSection
	Root           *FileNode
	CollapsedPaths *CollapsedPaths
}

// Sections returns each section that is shown, in the order in which they are
// shown. Without sections, this is a single NoSection with the whole tree.
func (self *SectionedFileTree) Sections() []FileTreeSectionInfo {
	sections := []FileTreeSectionInfo{
		{Section: self.sectionOfFirstTree(), Root: self.GetRoot(self.sectionOfFirstTree()), CollapsedPaths: self.first.CollapsedPaths()},
	}
	if self.sectioned {
		sections = append(sections, FileTreeSectionInfo{
			Section: StagedSection, Root: self.GetRoot(StagedSection), CollapsedPaths: self.second.CollapsedPaths(),
		})
	}
	return sections
}

func (self *SectionedFileTree) SetTextFilter(filter string, useFuzzySearch bool) {
	self.first.SetTextFilter(filter, useFuzzySearch)
	self.second.SetTextFilter(filter, useFuzzySearch)
}

func (self *SectionedFileTree) GetTextFilter() string {
	return self.first.GetTextFilter()
}
