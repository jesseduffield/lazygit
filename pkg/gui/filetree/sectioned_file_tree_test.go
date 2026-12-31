package filetree

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// fileWithStatus returns a file with the given path and short status, e.g. "MM".
func fileWithStatus(path string, shortStatus string) *models.File {
	file := &models.File{Path: path}
	models.SetStatusFields(file, shortStatus)
	return file
}

func commonWithSections(sectioned bool) *common.Common {
	userConfig := config.GetDefaultConfig()
	userConfig.Gui.SeparateStagedAndUnstagedFiles = sectioned
	userConfig.Gui.ShowRootItemInFileTree = false
	return common.NewDummyCommonWithUserConfig(userConfig)
}

func sectionName(section FileTreeSection) string {
	switch section {
	case UnstagedSection:
		return "unstaged"
	case StagedSection:
		return "staged"
	case NoSection:
	}
	return "none"
}

// describeItems returns the path and section of each item of the tree, in the
// order in which they are shown.
func describeItems(tree *SectionedFileTree) []string {
	return lo.Map(tree.GetAllItems(), func(node *FileNode, _ int) string {
		return fmt.Sprintf("%s %s", sectionName(node.Section), node.GetPath())
	})
}

func TestSectionedFileTree(t *testing.T) {
	files := []*models.File{
		fileWithStatus("unstaged", " M"),
		fileWithStatus("staged", "M "),
		fileWithStatus("both", "MM"),
		fileWithStatus("untracked", "??"),
	}

	scenarios := []struct {
		name          string
		sectioned     bool
		statusFilter  FileTreeDisplayFilter
		expected      []string
		expectedStart int
	}{
		{
			name:      "without sections",
			sectioned: false,
			expected: []string{
				"none both",
				"none staged",
				"none unstaged",
				"none untracked",
			},
			expectedStart: 4,
		},
		{
			name:      "with sections",
			sectioned: true,
			expected: []string{
				"unstaged both",
				"unstaged unstaged",
				"unstaged untracked",
				"staged both",
				"staged staged",
			},
			expectedStart: 3,
		},
		{
			name:         "with sections, only staged files",
			sectioned:    true,
			statusFilter: DisplayStaged,
			expected: []string{
				"staged both",
				"staged staged",
			},
			expectedStart: 0,
		},
		{
			name:         "with sections, only unstaged files",
			sectioned:    true,
			statusFilter: DisplayUnstaged,
			expected: []string{
				"unstaged both",
				"unstaged unstaged",
				"unstaged untracked",
			},
			expectedStart: 3,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			tree := NewSectionedFileTree(func() []*models.File { return files }, commonWithSections(s.sectioned), false)
			tree.SetTree()
			tree.SetStatusFilter(s.statusFilter)

			assert.Equal(t, s.sectioned, tree.IsSectioned())
			assert.Equal(t, s.expected, describeItems(tree))
			assert.Equal(t, len(s.expected), tree.Len())
			assert.Equal(t, s.expectedStart, tree.SectionStart(StagedSection))
			for i, item := range s.expected {
				node := tree.Get(i)
				assert.Equal(t, item, fmt.Sprintf("%s %s", sectionName(node.Section), node.GetPath()))
			}
		})
	}
}

func TestSectionedFileTreeGetIndexForPath(t *testing.T) {
	files := []*models.File{
		fileWithStatus("unstaged", " M"),
		fileWithStatus("staged", "M "),
		fileWithStatus("both", "MM"),
	}
	tree := NewSectionedFileTree(func() []*models.File { return files }, commonWithSections(true), false)
	tree.SetTree()

	scenarios := []struct {
		path          string
		section       FileTreeSection
		expectedIndex int
		expectedFound bool
	}{
		{path: "both", section: UnstagedSection, expectedIndex: 0, expectedFound: true},
		{path: "unstaged", section: UnstagedSection, expectedIndex: 1, expectedFound: true},
		{path: "staged", section: UnstagedSection, expectedIndex: -1, expectedFound: false},
		{path: "both", section: StagedSection, expectedIndex: 2, expectedFound: true},
		{path: "staged", section: StagedSection, expectedIndex: 3, expectedFound: true},
		{path: "unstaged", section: StagedSection, expectedIndex: -1, expectedFound: false},
	}

	for _, s := range scenarios {
		t.Run(fmt.Sprintf("%s in %s section", s.path, sectionName(s.section)), func(t *testing.T) {
			index, found := tree.GetIndexForPath(s.path, s.section)
			assert.Equal(t, s.expectedIndex, index)
			assert.Equal(t, s.expectedFound, found)
		})
	}
}

func TestSectionedFileTreeCollapsesDirectoriesPerSection(t *testing.T) {
	files := []*models.File{
		fileWithStatus("dir/file1", "MM"),
		fileWithStatus("dir/file2", "MM"),
	}
	tree := NewSectionedFileTree(func() []*models.File { return files }, commonWithSections(true), true)
	tree.SetTree()

	tree.ToggleCollapsed("dir", StagedSection)

	assert.Equal(t, []string{
		"unstaged dir",
		"unstaged dir/file1",
		"unstaged dir/file2",
		"staged dir",
	}, describeItems(tree))
}

func TestSectionedFileTreeSharesCollapsedStateOfDirectoriesInOneSection(t *testing.T) {
	// The returned function rebuilds the tree with two files in "dir" that both
	// have the given status, or with no files if the status is empty.
	newTree := func(common *common.Common) (*SectionedFileTree, func(shortStatus string)) {
		var files []*models.File
		tree := NewSectionedFileTree(func() []*models.File { return files }, common, true)
		return tree, func(shortStatus string) {
			files = nil
			if shortStatus != "" {
				files = []*models.File{
					fileWithStatus("dir/file1", shortStatus),
					fileWithStatus("dir/file2", shortStatus),
				}
			}
			tree.SetTree()
		}
	}

	unstagedCollapsed := []string{"unstaged dir"}
	unstagedExpanded := []string{"unstaged dir", "unstaged dir/file1", "unstaged dir/file2"}
	stagedCollapsed := []string{"staged dir"}
	stagedExpanded := []string{"staged dir", "staged dir/file1", "staged dir/file2"}

	t.Run("directory moves to the other section and back", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus(" M")
		tree.ToggleCollapsed("dir", UnstagedSection)

		setStatus("M ")
		assert.Equal(t, stagedCollapsed, describeItems(tree))

		tree.ToggleCollapsed("dir", StagedSection)
		setStatus(" M")
		assert.Equal(t, unstagedExpanded, describeItems(tree))
	})

	t.Run("directory appears in the other section too", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus(" M")
		tree.ToggleCollapsed("dir", UnstagedSection)

		setStatus("MM")
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedCollapsed), describeItems(tree))

		// From here on, the states are independent
		tree.ToggleCollapsed("dir", StagedSection)
		setStatus("MM")
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedExpanded), describeItems(tree))
	})

	t.Run("directory with different states leaves one of the sections", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus("MM")
		tree.ToggleCollapsed("dir", UnstagedSection)

		setStatus(" M")
		setStatus("MM")
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedCollapsed), describeItems(tree))
	})

	t.Run("directory with different states leaves both sections at once", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus("MM")
		tree.ToggleCollapsed("dir", UnstagedSection)

		setStatus("")
		setStatus("MM")
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedExpanded), describeItems(tree))
	})

	t.Run("directory is changed again after a commit", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus("M ")
		tree.ToggleCollapsed("dir", StagedSection)

		setStatus("")
		setStatus(" M")
		assert.Equal(t, unstagedCollapsed, describeItems(tree))

		tree.ToggleCollapsed("dir", UnstagedSection)
		setStatus("M ")
		assert.Equal(t, stagedExpanded, describeItems(tree))
	})

	t.Run("filter hides one of the sections", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus("MM")
		tree.ToggleCollapsed("dir", UnstagedSection)

		tree.SetStatusFilter(DisplayStaged)
		// Refresh twice, because the first refresh still uses the directories
		// that were found before the filter was set
		setStatus("MM")
		setStatus("MM")
		tree.SetStatusFilter(DisplayAll)
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedExpanded), describeItems(tree))
	})

	t.Run("files are staged in the flat list", func(t *testing.T) {
		tree, setStatus := newTree(commonWithSections(true))
		setStatus(" M")
		tree.ToggleCollapsed("dir", UnstagedSection)

		tree.ToggleShowTree()
		setStatus("M ")
		tree.ToggleShowTree()
		assert.Equal(t, stagedCollapsed, describeItems(tree))
	})

	t.Run("sections are turned on", func(t *testing.T) {
		common := commonWithSections(false)
		tree, setStatus := newTree(common)
		setStatus("MM")
		tree.ToggleCollapsed("dir", NoSection)

		common.UserConfig().Gui.SeparateStagedAndUnstagedFiles = true
		setStatus("MM")
		assert.Equal(t, slices.Concat(unstagedCollapsed, stagedCollapsed), describeItems(tree))
	})
}

func TestSectionedFileTreeShowsConflictedFilesInUnstagedSectionOnly(t *testing.T) {
	files := []*models.File{
		fileWithStatus("both-added", "AA"),
		fileWithStatus("both-deleted", "DD"),
		fileWithStatus("both-modified", "UU"),
		fileWithStatus("deleted-by-us", "DU"),
		fileWithStatus("staged", "M "),
	}
	tree := NewSectionedFileTree(func() []*models.File { return files }, commonWithSections(true), false)
	tree.SetTree()

	assert.Equal(t, []string{
		"unstaged both-added",
		"unstaged both-deleted",
		"unstaged both-modified",
		"unstaged deleted-by-us",
		"staged staged",
	}, describeItems(tree))
}
