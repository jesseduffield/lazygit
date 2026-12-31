package presentation

import (
	"strings"
	"sync"

	"github.com/gookit/color"
	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

const (
	EXPANDED_ARROW  = "▼"
	COLLAPSED_ARROW = "▶"
)

func RenderFileTree(
	tree *filetree.SectionedFileTree,
	submoduleConfigs []*models.SubmoduleConfig,
	showFileIcons bool,
	showNumstat bool,
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
	tr *i18n.TranslationSet,
) []string {
	sections := tree.Sections()
	lines := make([]string, 0, tree.Len())
	for i, section := range sections {
		var otherSection *filetree.FileTreeSectionInfo
		if len(sections) == 2 {
			otherSection = &sections[1-i]
		}

		// A conflicted file shows both letters of its status, so while the section
		// has one, every row gets two columns for the status, to keep the names
		// aligned.
		wideStatus := section.Section == filetree.UnstagedSection && section.Root != nil &&
			section.Root.SomeFile(func(file *models.File) bool { return file.HasMergeConflicts })

		hasChangesOnBothSides := changesOnBothSides(section, otherSection)
		lines = append(lines, renderAux(section.Root.Raw(), section.CollapsedPaths, -1, -1, func(node *filetree.Node[models.File], treeDepth int, visualDepth int, isCollapsed bool) string {
			hasUnstagedChanges, hasStagedChanges := hasChangesOnBothSides(node)
			return getFileLine(isCollapsed, hasUnstagedChanges, hasStagedChanges, section.Section, wideStatus, treeDepth, visualDepth, showNumstat, showFileIcons, submoduleConfigs, node, customIconsConfig, showRootItem, tr)
		})...)
	}
	return lines
}

// changesOnBothSides returns a function that tells whether a row of the given
// section stands for unstaged changes, staged changes, or both, which decides
// its color.
//
// Without sections, this is what the files of the row have. In a section, a row
// stands for the changes of the section's side, and also for those of the other
// side if its path has a row in the other section too, even if a filter hides
// that section. For a directory, this is the case if it contains such a file, or
// if the other section has files in it.
func changesOnBothSides(
	section filetree.FileTreeSectionInfo, otherSection *filetree.FileTreeSectionInfo,
) func(node *filetree.Node[models.File]) (bool, bool) {
	if otherSection == nil {
		return func(node *filetree.Node[models.File]) (bool, bool) {
			fileNode := filetree.NewFileNode(node)
			return fileNode.GetHasUnstagedChanges(), fileNode.GetHasStagedChanges()
		}
	}

	// Only needed for directories, and costly in a working tree with many files,
	// so it is only computed for the first one.
	otherDirPaths := sync.OnceValue(func() *set.Set[string] { return dirPathsOf(otherSection.Root) })

	return func(node *filetree.Node[models.File]) (bool, bool) {
		inOtherSection := node.SomeFile(func(file *models.File) bool {
			return filetree.FileIsInSection(file, otherSection.Section)
		}) || (!node.IsFile() && otherDirPaths().Includes(node.GetInternalPath()))
		hasUnstagedChanges := section.Section == filetree.UnstagedSection || inOtherSection
		hasStagedChanges := section.Section == filetree.StagedSection || inOtherSection
		return hasUnstagedChanges, hasStagedChanges
	}
}

// dirPathsOf returns the internal paths of all the directories that contain the
// files under the given node.
func dirPathsOf(root *filetree.FileNode) *set.Set[string] {
	paths := set.New[string]()
	if root == nil {
		return paths
	}

	for _, leaf := range root.GetLeaves() {
		path := leaf.GetInternalPath()
		for i := strings.LastIndex(path, "/"); i >= 0; i = strings.LastIndex(path, "/") {
			path = path[:i]
			if paths.Includes(path) {
				// So are all the directories above it
				break
			}
			paths.Add(path)
		}
	}
	return paths
}

func RenderCommitFileTree(
	tree *filetree.CommitFileTreeViewModel,
	patchBuilder *patch.PatchBuilder,
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
) []string {
	collapsedPaths := tree.CollapsedPaths()
	return renderAux(tree.GetRoot().Raw(), collapsedPaths, -1, -1, func(node *filetree.Node[models.CommitFile], treeDepth int, visualDepth int, isCollapsed bool) string {
		status := commitFilePatchStatus(node, tree, patchBuilder)

		return getCommitFileLine(isCollapsed, treeDepth, visualDepth, node, status, showFileIcons, customIconsConfig)
	})
}

// Returns the status of a commit file in terms of its inclusion in the custom patch
func commitFilePatchStatus(node *filetree.Node[models.CommitFile], tree *filetree.CommitFileTreeViewModel, patchBuilder *patch.PatchBuilder) patch.PatchStatus {
	// This is a little convoluted because we're dealing with either a leaf or a non-leaf.
	// But this code actually applies to both. If it's a leaf, the status will just
	// be whatever status it is, but if it's a non-leaf it will determine its status
	// based on the leaves of that subtree
	if node.EveryFile(func(file *models.CommitFile) bool {
		return patchBuilder.GetFileStatus(file.Path, tree.GetRef().RefName()) == patch.WHOLE
	}) {
		return patch.WHOLE
	} else if node.EveryFile(func(file *models.CommitFile) bool {
		return patchBuilder.GetFileStatus(file.Path, tree.GetRef().RefName()) == patch.UNSELECTED
	}) {
		return patch.UNSELECTED
	}
	return patch.PART
}

func renderAux[T any](
	node *filetree.Node[T],
	collapsedPaths *filetree.CollapsedPaths,
	// treeDepth is the depth of the node in the actual file tree. This is different to
	// visualDepth because some directory nodes are compressed e.g. 'pkg/gui/blah' takes
	// up two tree depths, but one visual depth. We need to track these separately,
	// because indentation relies on visual depth, whereas file path truncation
	// relies on tree depth.
	treeDepth int,
	visualDepth int,
	renderLine func(*filetree.Node[T], int, int, bool) string,
) []string {
	if node == nil {
		return []string{}
	}

	isRoot := treeDepth == -1
	hasChildren := len(node.Children) > 0

	// Pure file node (no children) - render and return
	if node.IsFile() && !hasChildren {
		if isRoot {
			return []string{}
		}
		return []string{renderLine(node, treeDepth, visualDepth, false)}
	}

	arr := []string{}
	if !isRoot {
		isCollapsed := collapsedPaths.IsCollapsed(node.GetInternalPath())
		arr = append(arr, renderLine(node, treeDepth, visualDepth, isCollapsed))
	}

	if collapsedPaths.IsCollapsed(node.GetInternalPath()) {
		return arr
	}

	for _, child := range node.Children {
		arr = append(arr, renderAux(child, collapsedPaths, treeDepth+1+node.CompressionLevel, visualDepth+1, renderLine)...)
	}

	return arr
}

func getFileLine(
	isCollapsed bool,
	hasUnstagedChanges bool,
	hasStagedChanges bool,
	section filetree.FileTreeSection,
	wideStatus bool,
	treeDepth int,
	visualDepth int,
	showNumstat,
	showFileIcons bool,
	submoduleConfigs []*models.SubmoduleConfig,
	node *filetree.Node[models.File],
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
	tr *i18n.TranslationSet,
) string {
	name := fileNameAtDepth(node, treeDepth, showRootItem)
	output := ""

	var nameColor style.TextStyle

	file := node.File
	hasChildren := len(node.Children) > 0

	indentation := strings.Repeat("  ", visualDepth)

	if hasStagedChanges && !hasUnstagedChanges {
		nameColor = style.FgGreen
	} else if hasStagedChanges {
		nameColor = style.FgYellow
	} else {
		nameColor = theme.DefaultTextColor
	}

	if file == nil {
		// Pure directory node
		output += indentation
		arrow := EXPANDED_ARROW
		if isCollapsed {
			arrow = COLLAPSED_ARROW
		}

		arrowStyle := nameColor

		output += arrowStyle.Sprint(arrow) + " "
	} else if hasChildren {
		// Node with both file and children (e.g., deleted symlink replaced with directory)
		// Show file status followed by expand/collapse arrow
		output += indentation + formatFileStatus(file, nameColor) + nameColor.Sprint(" ")
		arrow := EXPANDED_ARROW
		if isCollapsed {
			arrow = COLLAPSED_ARROW
		}
		output += nameColor.Sprint(arrow) + " "
	} else {
		// Pure file node
		// Sprinting the space at the end in the specific style is for the sake of
		// when a reverse style is used in the theme, which looks ugly if you just
		// use the default style
		output += indentation + formatFileStatus(file, nameColor, section, wideStatus) + nameColor.Sprint(" ")
	}

	isSubmodule := file != nil && file.IsSubmodule(submoduleConfigs)
	isLinkedWorktree := file != nil && file.IsWorktree
	isDirectory := file == nil || hasChildren || file.DirectoryKind != models.NotADirectory

	if showFileIcons {
		isRemovedSubmodule := file != nil && file.DirectoryKind == models.RemovedSubmodule
		icon := icons.IconForFile(name, isSubmodule || isRemovedSubmodule, isLinkedWorktree, isDirectory, customIconsConfig)
		paint := color.HEX(icon.Color, false)
		output += paint.Sprint(icon.Icon) + nameColor.Sprint(" ")
	}

	output += nameColor.Sprint(utils.EscapeSpecialChars(name))

	if file != nil && file.DirectoryKind == models.PlainDirectory {
		output += nameColor.Sprint("/")
	}

	if label := fileLabel(file, isSubmodule, tr); label != "" {
		output += theme.DefaultTextColor.Sprint(" (" + label + ")")
	}

	if file != nil && showNumstat {
		if lineChanges := formatLineChanges(file.LinesAdded, file.LinesDeleted); lineChanges != "" {
			output += " " + lineChanges
		}
	}

	return output
}

// fileLabel returns what to show in parentheses after the name of an entry of
// the files panel that is something other than a file or directory of this
// repo, or "" if it isn't.
func fileLabel(file *models.File, isSubmodule bool, tr *i18n.TranslationSet) string {
	switch {
	case file == nil:
		return ""
	case isSubmodule:
		return tr.SubmoduleLabel
	case file.IsWorktree:
		return tr.WorktreeLabel
	case file.DirectoryKind == models.RemovedSubmodule:
		return tr.RemovedSubmoduleLabel
	case file.DirectoryKind == models.NestedRepository:
		return tr.NestedRepositoryLabel
	default:
		return ""
	}
}

func formatFileStatus(file *models.File, restColor style.TextStyle, section filetree.FileTreeSection, wideStatus bool) string {
	// In a section, only the side of the status that the section is about is
	// shown; the other side is shown on the file's row in the other section. A
	// conflicted file is in the unstaged section only, and its two letters belong
	// together, so it shows both.
	switch section {
	case filetree.UnstagedSection:
		if file.HasMergeConflicts {
			break
		}
		padding := ""
		if wideStatus {
			padding = restColor.Sprint(" ")
		}
		return padding + theme.UnstagedChangesColor.Sprint(file.ShortStatus[1:2])
	case filetree.StagedSection:
		return style.FgGreen.Sprint(file.ShortStatus[0:1])
	case filetree.NoSection:
	}

	firstChar := file.ShortStatus[0:1]
	firstCharCl := style.FgGreen
	switch firstChar {
	case "?":
		firstCharCl = theme.UnstagedChangesColor
	case " ":
		firstCharCl = restColor
	}

	secondChar := file.ShortStatus[1:2]
	secondCharCl := theme.UnstagedChangesColor
	if secondChar == " " {
		secondCharCl = restColor
	}

	return firstCharCl.Sprint(firstChar) + secondCharCl.Sprint(secondChar)
}

func formatLineChanges(linesAdded, linesDeleted int) string {
	output := ""

	if linesAdded != 0 {
		output += style.FgGreen.Sprintf("+%d", linesAdded)
	}

	if linesDeleted != 0 {
		if output != "" {
			output += " "
		}
		output += style.FgRed.Sprintf("-%d", linesDeleted)
	}

	return output
}

func getCommitFileLine(
	isCollapsed bool,
	treeDepth int,
	visualDepth int,
	node *filetree.Node[models.CommitFile],
	status patch.PatchStatus,
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
) string {
	indentation := strings.Repeat("  ", visualDepth)
	name := commitFileNameAtDepth(node, treeDepth)
	commitFile := node.File
	output := indentation

	hasChildren := len(node.Children) > 0
	isDirectory := commitFile == nil || hasChildren

	nameColor := theme.DefaultTextColor

	switch status {
	case patch.WHOLE:
		nameColor = style.FgGreen
	case patch.PART:
		nameColor = style.FgYellow
	case patch.UNSELECTED:
		nameColor = theme.DefaultTextColor
	}

	if commitFile == nil {
		// Pure directory node
		arrow := EXPANDED_ARROW
		if isCollapsed {
			arrow = COLLAPSED_ARROW
		}

		output += nameColor.Sprint(arrow) + " "
	} else {
		// Node with file (with or without children)
		var symbol string
		symbolStyle := nameColor

		switch status {
		case patch.WHOLE:
			symbol = "●"
		case patch.PART:
			symbol = "◐"
		case patch.UNSELECTED:
			symbol = commitFile.ChangeStatus
			symbolStyle = getColorForChangeStatus(symbol)
		}

		output += symbolStyle.Sprint(symbol) + " "

		if hasChildren {
			arrow := EXPANDED_ARROW
			if isCollapsed {
				arrow = COLLAPSED_ARROW
			}
			output += nameColor.Sprint(arrow) + " "
		}
	}

	name = utils.EscapeSpecialChars(name)
	isSubmodule := false
	isLinkedWorktree := false

	if showFileIcons {
		icon := icons.IconForFile(name, isSubmodule, isLinkedWorktree, isDirectory, customIconsConfig)
		paint := color.HEX(icon.Color, false)
		output += paint.Sprint(icon.Icon) + " "
	}

	output += nameColor.Sprint(name)
	return output
}

func getColorForChangeStatus(changeStatus string) style.TextStyle {
	switch changeStatus {
	case "A":
		return style.FgGreen
	case "M", "R":
		return style.FgYellow
	case "D":
		return theme.UnstagedChangesColor
	case "C":
		return style.FgCyan
	case "T":
		return style.FgMagenta
	default:
		return theme.DefaultTextColor
	}
}

func fileNameAtDepth(node *filetree.Node[models.File], depth int, showRootItem bool) string {
	splitName := split(node.GetInternalPath())
	if depth == 0 && splitName[0] == "." {
		if len(splitName) == 1 {
			return "/"
		}
		depth = 1
	}
	name := join(splitName[depth:])

	if node.File != nil && node.File.IsRename() {
		splitPrevName := filetree.SplitFileTreePath(node.File.PreviousPath, showRootItem)

		prevName := node.File.PreviousPath
		// if the file has just been renamed inside the same directory, we can shave off
		// the prefix for the previous path too. Otherwise we'll keep it unchanged
		sameParentDir := len(splitName) == len(splitPrevName) && join(splitName[0:depth]) == join(splitPrevName[0:depth])
		if sameParentDir {
			prevName = join(splitPrevName[depth:])
		}

		return prevName + " → " + name
	}

	return name
}

func commitFileNameAtDepth(node *filetree.Node[models.CommitFile], depth int) string {
	splitName := split(node.GetInternalPath())
	showRootItem := splitName[0] == "."
	if depth == 0 && showRootItem {
		if len(splitName) == 1 {
			return "/"
		}
		depth = 1
	}
	name := join(splitName[depth:])

	if node.File != nil && node.File.IsRename() {
		splitPrevName := filetree.SplitFileTreePath(node.File.PreviousPath, showRootItem)

		prevName := node.File.PreviousPath
		// if the file has just been renamed inside the same directory, we can shave off
		// the prefix for the previous path too. Otherwise we'll keep it unchanged
		sameParentDir := len(splitName) == len(splitPrevName) && join(splitName[0:depth]) == join(splitPrevName[0:depth])
		if sameParentDir {
			prevName = join(splitPrevName[depth:])
		}

		return prevName + " → " + name
	}

	return name
}

func split(str string) []string {
	return strings.Split(str, "/")
}

func join(strs []string) string {
	return strings.Join(strs, "/")
}
