package config

import (
	"math"
	"sync/atomic"
)

// wholeFileContextSize is the context size that shows whole files. Unless a
// gitattributes file says otherwise, git diffs a file as text only if it is no
// larger than core.bigFileThreshold, which is 512 MiB by default. Such a file has
// at most 2^29 lines, so this size shows all of them in a single hunk.
//
// A larger size would only matter if core.bigFileThreshold was raised, and git
// before 2.50 limits it: it adds twice the context size and the inter-hunk context
// (diff.interHunkContext) in a long, which has 32 bits on Windows. If the sum
// overflowed, git split hunks in the wrong places and repeated lines between
// them. With 2^29, the sum fits for any inter-hunk context below 2^30.
const wholeFileContextSize = 1 << 29

// DiffOptionsManager holds the diff options that can be changed while lazygit runs:
// the number of context lines, the similarity threshold for detecting renames, and
// whether whitespace changes are ignored. They start out as git.diffContextSize,
// git.renameSimilarityThreshold and git.ignoreWhitespaceInDiffView. Changes go into
// the loaded user config, so they last until it is reloaded. Whether whole files
// are shown is kept here, so it lasts until lazygit quits.
type DiffOptionsManager struct {
	getUserConfig func() *UserConfig

	// Diffs are built on worker goroutines too, while this is toggled on the UI
	// thread.
	showWholeFile atomic.Bool
}

func NewDiffOptionsManager(getUserConfig func() *UserConfig) *DiffOptionsManager {
	return &DiffOptionsManager{getUserConfig: getUserConfig}
}

// ContextSize returns the number of context lines to show around each change.
func (self *DiffOptionsManager) ContextSize() uint64 {
	if self.showWholeFile.Load() {
		return wholeFileContextSize
	}
	return self.getUserConfig().Git.DiffContextSize
}

func (self *DiffOptionsManager) ShowsWholeFile() bool {
	return self.showWholeFile.Load()
}

// ToggleWholeFile switches between showing whole files and showing the size that
// IncreaseContextSize and DecreaseContextSize set.
func (self *DiffOptionsManager) ToggleWholeFile() {
	self.showWholeFile.Store(!self.showWholeFile.Load())
}

// IncreaseContextSize shows one more line of context. While whole files are shown,
// it only goes back to the size from before, so that the next call changes that
// size.
func (self *DiffOptionsManager) IncreaseContextSize() {
	if self.showWholeFile.Swap(false) {
		return
	}
	if self.getUserConfig().Git.DiffContextSize < math.MaxUint64 {
		self.getUserConfig().Git.DiffContextSize++
	}
}

// DecreaseContextSize shows one line of context less. While whole files are shown,
// it only goes back to the size from before, like IncreaseContextSize.
func (self *DiffOptionsManager) DecreaseContextSize() {
	if self.showWholeFile.Swap(false) {
		return
	}
	if self.getUserConfig().Git.DiffContextSize > 0 {
		self.getUserConfig().Git.DiffContextSize--
	}
}

// RenameSimilarityThreshold returns how similar, in percent, a deleted and an added
// file must be for git to treat them as a rename.
func (self *DiffOptionsManager) RenameSimilarityThreshold() int {
	return self.getUserConfig().Git.RenameSimilarityThreshold
}

func (self *DiffOptionsManager) IncreaseRenameSimilarityThreshold() {
	old_size := self.getUserConfig().Git.RenameSimilarityThreshold

	if old_size < 100 {
		self.getUserConfig().Git.RenameSimilarityThreshold = min(100, old_size+5)
	}
}

func (self *DiffOptionsManager) DecreaseRenameSimilarityThreshold() {
	old_size := self.getUserConfig().Git.RenameSimilarityThreshold

	if old_size > 5 {
		self.getUserConfig().Git.RenameSimilarityThreshold = max(5, old_size-5)
	}
}

// IgnoresWhitespace returns whether diffs leave out changes that only touch
// whitespace.
func (self *DiffOptionsManager) IgnoresWhitespace() bool {
	return self.getUserConfig().Git.IgnoreWhitespaceInDiffView
}

func (self *DiffOptionsManager) ToggleIgnoreWhitespace() {
	self.getUserConfig().Git.IgnoreWhitespaceInDiffView = !self.getUserConfig().Git.IgnoreWhitespaceInDiffView
}
