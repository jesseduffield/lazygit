package presentation

import (
	"strings"
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/xo/terminfo"
)

func toStringSlice(str string) []string {
	return strings.Split(strings.TrimSpace(str), "\n")
}

func TestRenderFileTree(t *testing.T) {
	scenarios := []struct {
		name            string
		root            *filetree.FileNode
		files           []*models.File
		collapsedPaths  []string
		showLineChanges bool
		showRootItem    bool
		expected        []string
	}{
		{
			name:     "nil node",
			files:    nil,
			expected: []string{},
		},
		{
			name: "leaf node",
			files: []*models.File{
				{Path: "test", ShortStatus: " M", HasStagedChanges: true},
			},
			showRootItem: true,
			expected:     []string{" M test"},
		},
		{
			name: "numstat",
			files: []*models.File{
				{Path: "test", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 1, LinesDeleted: 1},
				{Path: "test2", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 1},
				{Path: "test3", ShortStatus: " M", HasStagedChanges: true, LinesDeleted: 1},
				{Path: "test4", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 0, LinesDeleted: 0},
			},
			showLineChanges: true,
			showRootItem:    true,
			expected: []string{
				"▼ /",
				"   M test +1 -1",
				"   M test2 +1",
				"   M test3 -1",
				"   M test4",
			},
		},
		{
			name: "directories that git status reports as a whole",
			files: []*models.File{
				{Path: "modules/sub", ShortStatus: "??", DirectoryKind: models.RemovedSubmodule},
				{Path: "nested", ShortStatus: "??", DirectoryKind: models.NestedRepository},
				{Path: "plain", ShortStatus: "??", DirectoryKind: models.PlainDirectory},
				{Path: "worktree", ShortStatus: "??", DirectoryKind: models.NestedRepository, IsWorktree: true},
			},
			expected: toStringSlice(
				`
▼ modules
  ?? sub (removed submodule)
?? nested (nested repository)
?? plain/
?? worktree (worktree)
`,
			),
		},
		{
			name: "big example",
			files: []*models.File{
				{Path: "dir1/file2", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir1/file3", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/dir2/file3", ShortStatus: " M", HasStagedChanges: true},
				{Path: "dir2/dir2/file4", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/file5", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "file1", ShortStatus: "M ", HasUnstagedChanges: true},
			},
			showRootItem: true,
			expected: toStringSlice(
				`
▼ /
  ▶ dir1
  ▼ dir2
    ▼ dir2
       M file3
      M  file4
    M  file5
  M  file1
`,
			),
			collapsedPaths: []string{"./dir1"},
		},
		{
			name: "big example without root item",
			files: []*models.File{
				{Path: "dir1/file2", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir1/file3", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/dir2/file3", ShortStatus: " M", HasStagedChanges: true},
				{Path: "dir2/dir2/file4", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/file5", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "file1", ShortStatus: "M ", HasUnstagedChanges: true},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▶ dir1
▼ dir2
  ▼ dir2
     M file3
    M  file4
  M  file5
M  file1
`,
			),
			collapsedPaths: []string{"dir1"},
		},
		{
			name: "deleted symlink replaced with directory containing files",
			files: []*models.File{
				{Path: "dir/link", ShortStatus: "D ", HasStagedChanges: true},
				{Path: "dir/link/file1", ShortStatus: "A ", HasStagedChanges: true},
				{Path: "dir/link/file2", ShortStatus: "A ", HasStagedChanges: true},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▼ dir
  D  ▼ link
    A  file1
    A  file2
`,
			),
		},
		{
			name: "deleted symlink replaced with directory - collapsed",
			files: []*models.File{
				{Path: "dir/link", ShortStatus: "D ", HasStagedChanges: true},
				{Path: "dir/link/file1", ShortStatus: "A ", HasStagedChanges: true},
				{Path: "dir/link/file2", ShortStatus: "A ", HasStagedChanges: true},
			},
			showRootItem:   false,
			collapsedPaths: []string{"dir/link"},
			expected: toStringSlice(
				`
▼ dir
  D  ▶ link
`,
			),
		},
	}

	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			common := common.NewDummyCommon()
			common.UserConfig().Gui.ShowRootItemInFileTree = s.showRootItem
			common.UserConfig().Gui.SeparateStagedAndUnstagedFiles = false
			viewModel := filetree.NewSectionedFileTree(func() []*models.File { return s.files }, common, true)
			viewModel.SetTree()
			for _, path := range s.collapsedPaths {
				viewModel.ToggleCollapsed(path, filetree.NoSection)
			}
			result := RenderFileTree(viewModel, nil, false, s.showLineChanges, &config.CustomIconsConfig{}, s.showRootItem, common.Tr)
			assert.EqualValues(t, s.expected, result)
		})
	}
}

// fileWithStatus returns a file with the given path and short status, e.g. "MM".
func fileWithStatus(path string, shortStatus string) *models.File {
	file := &models.File{Path: path}
	models.SetStatusFields(file, shortStatus)
	return file
}

func newSectionedFileTree(files []*models.File, statusFilter filetree.FileTreeDisplayFilter) (*filetree.SectionedFileTree, *common.Common) {
	common := common.NewDummyCommon()
	common.UserConfig().Gui.SeparateStagedAndUnstagedFiles = true
	tree := filetree.NewSectionedFileTree(func() []*models.File { return files }, common, true)
	tree.SetTree()
	tree.SetStatusFilter(statusFilter)
	return tree, common
}

func TestRenderFileTreeInSections(t *testing.T) {
	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	tree, common := newSectionedFileTree([]*models.File{
		fileWithStatus("dir/unstaged", " M"),
		fileWithStatus("dir/both", "MM"),
		fileWithStatus("added", "A "),
		fileWithStatus("deleted", " D"),
		fileWithStatus("untracked", "??"),
	}, filetree.DisplayAll)

	result := RenderFileTree(tree, nil, false, false, &config.CustomIconsConfig{}, true, common.Tr)

	assert.EqualValues(t, toStringSlice(`
▼ /
  D deleted
  ▼ dir
    M both
    M unstaged
  ? untracked
▼ /
  A added
  ▼ dir
    M both
`), result)
}

func TestRenderFileTreeInSectionsWithConflicts(t *testing.T) {
	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	tree, common := newSectionedFileTree([]*models.File{
		fileWithStatus("conflicted", "DU"),
		fileWithStatus("unstaged", " M"),
		fileWithStatus("staged", "M "),
	}, filetree.DisplayAll)

	result := RenderFileTree(tree, nil, false, false, &config.CustomIconsConfig{}, true, common.Tr)

	// While the unstaged section has a conflicted file, its status column is two
	// wide
	assert.EqualValues(t, toStringSlice(`
▼ /
  DU conflicted
   M unstaged
M staged
`), result)
}

func TestChangesOnBothSides(t *testing.T) {
	files := []*models.File{
		fileWithStatus("unstaged", " M"),
		fileWithStatus("both", "MM"),
		fileWithStatus("mixed/unstaged", " M"),
		fileWithStatus("mixed/staged", "M "),
		fileWithStatus("staged/file", "M "),
	}

	scenarios := []struct {
		name         string
		statusFilter filetree.FileTreeDisplayFilter
		expected     []string
	}{
		{
			name:         "all files",
			statusFilter: filetree.DisplayAll,
			expected: []string{
				".: unstaged, staged",
				"both: unstaged, staged",
				"mixed: unstaged, staged",
				"mixed/unstaged: unstaged",
				"unstaged: unstaged",
				".: unstaged, staged",
				"both: unstaged, staged",
				"mixed: unstaged, staged",
				"mixed/staged: staged",
				"staged: staged",
				"staged/file: staged",
			},
		},
		{
			name:         "only staged files",
			statusFilter: filetree.DisplayStaged,
			expected: []string{
				".: unstaged, staged",
				"both: unstaged, staged",
				"mixed: staged",
				"mixed/staged: staged",
				"staged: staged",
				"staged/file: staged",
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			tree, _ := newSectionedFileTree(files, s.statusFilter)
			sections := tree.Sections()

			result := []string{}
			for i, section := range sections {
				hasChangesOnBothSides := changesOnBothSides(section, &sections[1-i])
				for _, node := range section.Root.Flatten(section.CollapsedPaths)[1:] {
					hasUnstagedChanges, hasStagedChanges := hasChangesOnBothSides(node)
					sides := []string{}
					if hasUnstagedChanges {
						sides = append(sides, "unstaged")
					}
					if hasStagedChanges {
						sides = append(sides, "staged")
					}
					result = append(result, filetree.NewFileNode(node).GetPath()+": "+strings.Join(sides, ", "))
				}
			}
			assert.Equal(t, s.expected, result)
		})
	}
}

func TestRenderCommitFileTree(t *testing.T) {
	scenarios := []struct {
		name           string
		root           *filetree.FileNode
		files          []*models.CommitFile
		collapsedPaths []string
		showRootItem   bool
		expected       []string
	}{
		{
			name:     "nil node",
			files:    nil,
			expected: []string{},
		},
		{
			name: "leaf node",
			files: []*models.CommitFile{
				{Path: "test", ChangeStatus: "A"},
			},
			showRootItem: true,
			expected:     []string{"A test"},
		},
		{
			name: "renamed file",
			files: []*models.CommitFile{
				{Path: "new.txt", PreviousPath: "old.txt", ChangeStatus: "R"},
			},
			showRootItem: false,
			expected:     []string{"R old.txt → new.txt"},
		},
		{
			name: "big example",
			files: []*models.CommitFile{
				{Path: "dir1/file2", ChangeStatus: "M"},
				{Path: "dir1/file3", ChangeStatus: "A"},
				{Path: "dir2/dir2/file3", ChangeStatus: "D"},
				{Path: "dir2/dir2/file4", ChangeStatus: "M"},
				{Path: "dir2/file5", ChangeStatus: "M"},
				{Path: "file1", ChangeStatus: "M"},
			},
			showRootItem: true,
			expected: toStringSlice(
				`
▼ /
  ▶ dir1
  ▼ dir2
    ▼ dir2
      D file3
      M file4
    M file5
  M file1
`,
			),
			collapsedPaths: []string{"./dir1"},
		},
		{
			name: "big example without root item",
			files: []*models.CommitFile{
				{Path: "dir1/file2", ChangeStatus: "M"},
				{Path: "dir1/file3", ChangeStatus: "A"},
				{Path: "dir2/dir2/file3", ChangeStatus: "D"},
				{Path: "dir2/dir2/file4", ChangeStatus: "M"},
				{Path: "dir2/file5", ChangeStatus: "M"},
				{Path: "file1", ChangeStatus: "M"},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▶ dir1
▼ dir2
  ▼ dir2
    D file3
    M file4
  M file5
M file1
`,
			),
			collapsedPaths: []string{"dir1"},
		},
		{
			name: "deleted symlink replaced with directory containing files",
			files: []*models.CommitFile{
				{Path: "dir/link", ChangeStatus: "D"},
				{Path: "dir/link/file1", ChangeStatus: "A"},
				{Path: "dir/link/file2", ChangeStatus: "A"},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▼ dir
  D ▼ link
    A file1
    A file2
`,
			),
		},
		{
			name: "deleted symlink replaced with directory - collapsed",
			files: []*models.CommitFile{
				{Path: "dir/link", ChangeStatus: "D"},
				{Path: "dir/link/file1", ChangeStatus: "A"},
				{Path: "dir/link/file2", ChangeStatus: "A"},
			},
			showRootItem:   false,
			collapsedPaths: []string{"dir/link"},
			expected: toStringSlice(
				`
▼ dir
  D ▶ link
`,
			),
		},
	}

	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			hashPool := &utils.StringPool{}

			common := common.NewDummyCommon()
			common.UserConfig().Gui.ShowRootItemInFileTree = s.showRootItem
			viewModel := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return s.files }, common, true)
			viewModel.SetRef(models.NewCommit(hashPool, models.NewCommitOpts{Hash: "1234"}))
			viewModel.SetTree()
			for _, path := range s.collapsedPaths {
				viewModel.ToggleCollapsed(path)
			}
			patchBuilder := patch.NewPatchBuilder(
				utils.NewDummyLog(),
				func(from string, to string, reverse bool, filename string, previousPath string) (string, error) {
					return "", nil
				},
				nil,
			)
			patchBuilder.Start("from", "to", false, false)
			result := RenderCommitFileTree(viewModel, patchBuilder, false, &config.CustomIconsConfig{})
			assert.EqualValues(t, s.expected, result)
		})
	}
}
