package filetree

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// commonWithoutSections returns a Common with the default config, except that the
// files panel doesn't have separate sections for staged and unstaged files.
func commonWithoutSections() *common.Common {
	userConfig := config.GetDefaultConfig()
	userConfig.Gui.SeparateStagedAndUnstagedFiles = false
	return common.NewDummyCommonWithUserConfig(userConfig)
}

func TestSetStatusFilterPreservingSelection(t *testing.T) {
	files := []*models.File{
		{Path: "file1"},
		{Path: "file2", HasMergeConflicts: true},
		{Path: "file3", HasMergeConflicts: true},
	}
	viewModel := NewFileTreeViewModel(
		func() []*models.File { return files },
		commonWithoutSections(),
		false,
	)
	viewModel.SetTree()
	viewModel.SetStatusFilter(DisplayConflicted)
	viewModel.SetSelection(viewModel.Len() - 2)
	viewModel.ToggleStickyRange()
	viewModel.MoveSelectedLine(1)

	viewModel.SetStatusFilterPreservingSelection(DisplayAll)

	assert.Equal(t, "file3", viewModel.GetSelectedPath())
	assert.False(t, viewModel.IsSelectingRange())
}

func TestSetTreeSelectsNewFileWhenSelectedRenameSplits(t *testing.T) {
	scenarios := []struct {
		name         string
		showRootItem bool
		expectedPath string
	}{
		{
			name:         "with root item",
			showRootItem: true,
			expectedPath: "dir/new.go",
		},
		{
			name:         "without root item",
			showRootItem: false,
			expectedPath: "dir/new.go",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Gui.ShowRootItemInFileTree = s.showRootItem
			userConfig.Gui.SeparateStagedAndUnstagedFiles = false
			cmn := common.NewDummyCommonWithUserConfig(userConfig)

			files := []*models.File{
				{Path: "dir/new.go", PreviousPath: "dir/old.go"},
				{Path: "other.go"},
			}
			viewModel := NewFileTreeViewModel(func() []*models.File { return files }, cmn, true)
			viewModel.SetTree()
			idx, found := viewModel.GetIndexForPath(InternalTreePathForFilePath("dir/new.go", s.showRootItem), NoSection)
			assert.True(t, found)
			viewModel.SetSelection(idx)

			// the rename is split into its two halves, e.g. because it was unstaged
			files = []*models.File{
				{Path: "dir/new.go"},
				{Path: "dir/old.go"},
				{Path: "other.go"},
			}
			viewModel.SetTree()

			assert.Equal(t, s.expectedPath, viewModel.GetSelectedPath())
		})
	}
}

func TestSetTreeFollowsRenameIntoCollapsedDir(t *testing.T) {
	scenarios := []struct {
		name         string
		showRootItem bool
		expectedPath string
	}{
		{
			name:         "with root item",
			showRootItem: true,
			expectedPath: "a/new.go",
		},
		{
			name:         "without root item",
			showRootItem: false,
			expectedPath: "a/new.go",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			userConfig := config.GetDefaultConfig()
			userConfig.Gui.ShowRootItemInFileTree = s.showRootItem
			userConfig.Gui.SeparateStagedAndUnstagedFiles = false
			cmn := common.NewDummyCommonWithUserConfig(userConfig)

			files := []*models.File{
				{Path: "a/b.go"},
				{Path: "a/new.go"},
				{Path: "old.go"},
			}
			viewModel := NewFileTreeViewModel(func() []*models.File { return files }, cmn, true)
			viewModel.SetTree()
			viewModel.ToggleCollapsed(InternalTreePathForFilePath("a", s.showRootItem), NoSection)
			idx, found := viewModel.GetIndexForPath(InternalTreePathForFilePath("old.go", s.showRootItem), NoSection)
			assert.True(t, found)
			viewModel.SetSelection(idx)

			// staging the deletion of old.go turns it into the old half of a rename
			files = []*models.File{
				{Path: "a/b.go"},
				{Path: "a/new.go", PreviousPath: "old.go"},
			}
			viewModel.SetTree()

			assert.Equal(t, s.expectedPath, viewModel.GetSelectedPath())
		})
	}
}

func TestSetTreeKeepsSelectionAcrossCompressionChanges(t *testing.T) {
	scenarios := []struct {
		name         string
		filesBefore  []string
		selectedPath string
		filesAfter   []string
		expectedPath string
	}{
		{
			name:         "compressed root directory splits",
			filesBefore:  []string{"pkg/gui/controllers/helpers/refresh_helper.go"},
			selectedPath: "pkg/gui/controllers/helpers",
			filesAfter: []string{
				"pkg/gui/context/base_context.go",
				"pkg/gui/controllers/helpers/refresh_helper.go",
			},
			expectedPath: "pkg/gui",
		},
		{
			name:         "compressed subdirectory splits",
			filesBefore:  []string{"a/b/c/file1", "file2"},
			selectedPath: "a/b/c",
			filesAfter:   []string{"a/b/c/file1", "a/b/d/file3", "file2"},
			expectedPath: "a/b",
		},
		{
			name:         "file inside a compressed directory that splits",
			filesBefore:  []string{"pkg/gui/controllers/helpers/refresh_helper.go"},
			selectedPath: "pkg/gui/controllers/helpers/refresh_helper.go",
			filesAfter: []string{
				"pkg/gui/context/base_context.go",
				"pkg/gui/controllers/helpers/refresh_helper.go",
			},
			expectedPath: "pkg/gui/controllers/helpers/refresh_helper.go",
		},
		{
			name: "directories merge into one compressed node",
			filesBefore: []string{
				"pkg/gui/context/base_context.go",
				"pkg/gui/controllers/helpers/refresh_helper.go",
			},
			selectedPath: "pkg/gui",
			filesAfter:   []string{"pkg/gui/controllers/helpers/refresh_helper.go"},
			expectedPath: "pkg/gui/controllers/helpers",
		},
	}

	toFiles := func(paths []string) []*models.File {
		return lo.Map(paths, func(path string, _ int) *models.File {
			return &models.File{Path: path}
		})
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			files := toFiles(s.filesBefore)
			cmn := commonWithoutSections()
			viewModel := NewFileTreeViewModel(
				func() []*models.File { return files },
				cmn,
				true,
			)
			viewModel.SetTree()
			showRootItem := cmn.UserConfig().Gui.ShowRootItemInFileTree
			idx, found := viewModel.GetIndexForPath(InternalTreePathForFilePath(s.selectedPath, showRootItem), NoSection)
			assert.True(t, found)
			viewModel.SetSelection(idx)

			files = toFiles(s.filesAfter)
			viewModel.SetTree()

			assert.Equal(t, s.expectedPath, viewModel.GetSelectedPath())
		})
	}
}

func TestSetTreeKeepsSelectionInSection(t *testing.T) {
	scenarios := []struct {
		name              string
		sectionedBefore   bool
		filesBefore       []*models.File
		selectedPath      string
		selectedSection   FileTreeSection
		sectionedAfter    bool
		filesAfter        []*models.File
		expectedSelection string
	}{
		{
			name:            "the next file of the section takes the place of a file that left it",
			sectionedBefore: true,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", " M"),
				fileWithStatus("c", " M"),
				fileWithStatus("d", "M "),
			},
			selectedPath:    "b",
			selectedSection: UnstagedSection,
			sectionedAfter:  true,
			filesAfter: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "M "),
				fileWithStatus("c", " M"),
				fileWithStatus("d", "M "),
			},
			expectedSelection: "unstaged c",
		},
		{
			name:            "the file before takes the place of the last file of the section",
			sectionedBefore: true,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", " M"),
				fileWithStatus("c", " M"),
				fileWithStatus("d", "M "),
			},
			selectedPath:    "c",
			selectedSection: UnstagedSection,
			sectionedAfter:  true,
			filesAfter: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", " M"),
				fileWithStatus("c", "M "),
				fileWithStatus("d", "M "),
			},
			expectedSelection: "unstaged b",
		},
		{
			name:            "the selection follows the only file of the section into the other section",
			sectionedBefore: true,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "M "),
			},
			selectedPath:    "a",
			selectedSection: UnstagedSection,
			sectionedAfter:  true,
			filesAfter: []*models.File{
				fileWithStatus("a", "M "),
				fileWithStatus("b", "M "),
			},
			expectedSelection: "staged a",
		},
		{
			name:            "a file stays selected in its section when the other section gets it too",
			sectionedBefore: true,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "M "),
			},
			selectedPath:    "b",
			selectedSection: StagedSection,
			sectionedAfter:  true,
			filesAfter: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "MM"),
			},
			expectedSelection: "staged b",
		},
		{
			name:            "turning sections on selects the first row of the selected file",
			sectionedBefore: false,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "MM"),
			},
			selectedPath:    "b",
			selectedSection: NoSection,
			sectionedAfter:  true,
			filesAfter: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "MM"),
			},
			expectedSelection: "unstaged b",
		},
		{
			name:            "turning sections off keeps the selected file",
			sectionedBefore: true,
			filesBefore: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "MM"),
			},
			selectedPath:    "b",
			selectedSection: StagedSection,
			sectionedAfter:  false,
			filesAfter: []*models.File{
				fileWithStatus("a", " M"),
				fileWithStatus("b", "MM"),
			},
			expectedSelection: "none b",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			cmn := commonWithSections(s.sectionedBefore)
			files := s.filesBefore
			viewModel := NewFileTreeViewModel(func() []*models.File { return files }, cmn, false)
			viewModel.SetTree()
			idx, found := viewModel.GetIndexForPath(s.selectedPath, s.selectedSection)
			assert.True(t, found)
			viewModel.SetSelection(idx)

			cmn.UserConfig().Gui.SeparateStagedAndUnstagedFiles = s.sectionedAfter
			files = s.filesAfter
			viewModel.SetTree()

			selected := viewModel.GetSelected()
			assert.Equal(t, s.expectedSelection, fmt.Sprintf("%s %s", sectionName(selected.Section), selected.GetPath()))
		})
	}
}

func TestRangeSelectionStaysInSection(t *testing.T) {
	files := []*models.File{
		fileWithStatus("a", " M"),
		fileWithStatus("b", " M"),
		fileWithStatus("c", "M "),
		fileWithStatus("d", "M "),
	}
	viewModel := NewFileTreeViewModel(func() []*models.File { return files }, commonWithSections(true), false)
	viewModel.SetTree()

	selectionRange := func() []int {
		start, end := viewModel.GetSelectionRange()
		return []int{start, end}
	}

	// A sticky range from the last row of the unstaged section can't go down
	viewModel.SetSelection(1)
	viewModel.ToggleStickyRange()
	viewModel.MoveSelectedLine(1)
	assert.Equal(t, []int{1, 1}, selectionRange())
	viewModel.MoveSelectedLine(-1)
	assert.Equal(t, []int{0, 1}, selectionRange())

	// A non-sticky range from the first row of the staged section can't go up
	viewModel.SetSelection(2)
	viewModel.ExpandNonStickyRange(-1)
	assert.Equal(t, []int{2, 2}, selectionRange())
	viewModel.ExpandNonStickyRange(1)
	assert.Equal(t, []int{2, 3}, selectionRange())
}

func TestRangeSelectionShrinksWhenSectionsChange(t *testing.T) {
	files := []*models.File{
		fileWithStatus("a", " M"),
		fileWithStatus("b", " M"),
		fileWithStatus("c", "M "),
		fileWithStatus("d", "M "),
		fileWithStatus("e", "M "),
	}
	viewModel := NewFileTreeViewModel(func() []*models.File { return files }, commonWithSections(true), false)
	viewModel.SetTree()
	viewModel.SetSelection(2)
	viewModel.ToggleStickyRange()
	viewModel.MoveSelectedLine(2)

	// The unstaged section grows and the staged one shrinks, so that the start
	// of the range is in the unstaged section, while the selected index stays
	// where it is
	files = []*models.File{
		fileWithStatus("a", " M"),
		fileWithStatus("b", " M"),
		fileWithStatus("bb", " M"),
		fileWithStatus("d", "M "),
		fileWithStatus("e", "M "),
	}
	viewModel.SetTree()

	start, end := viewModel.GetSelectionRange()
	assert.True(t, viewModel.IsSelectingRange())
	assert.Equal(t, []int{3, 4}, []int{start, end})
}
