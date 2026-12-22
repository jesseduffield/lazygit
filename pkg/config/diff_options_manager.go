package config

import (
	"math"

	"github.com/sasha-s/go-deadlock"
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
// git.renameSimilarityThreshold and git.ignoreWhitespaceInDiffView, and go back to
// those values whenever the user config is loaded again (see ResetToConfig).
// Whether whole files are shown isn't part of the user config, so it lasts until
// lazygit quits.
type DiffOptionsManager struct {
	// Keys change the options on the UI thread, while the git commands that read
	// them also run on worker goroutines.
	mutex deadlock.Mutex

	contextSize               uint64
	showWholeFile             bool
	renameSimilarityThreshold int
	ignoreWhitespace          bool
}

func NewDiffOptionsManager(userConfig *UserConfig) *DiffOptionsManager {
	self := &DiffOptionsManager{}
	self.ResetToConfig(userConfig)
	return self
}

// ResetToConfig sets the options to the values that userConfig gives them. Call it
// whenever the user config is loaded, so that the changes made while lazygit runs
// last until then.
func (self *DiffOptionsManager) ResetToConfig(userConfig *UserConfig) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.contextSize = userConfig.Git.DiffContextSize
	self.renameSimilarityThreshold = userConfig.Git.RenameSimilarityThreshold
	self.ignoreWhitespace = userConfig.Git.IgnoreWhitespaceInDiffView
}

// ContextSize returns the number of context lines to show around each change.
func (self *DiffOptionsManager) ContextSize() uint64 {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.showWholeFile {
		return wholeFileContextSize
	}
	return self.contextSize
}

func (self *DiffOptionsManager) ShowsWholeFile() bool {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	return self.showWholeFile
}

// ToggleWholeFile switches between showing whole files and showing the size that
// IncreaseContextSize and DecreaseContextSize set.
func (self *DiffOptionsManager) ToggleWholeFile() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.showWholeFile = !self.showWholeFile
}

// IncreaseContextSize shows one more line of context. While whole files are shown,
// it only goes back to the size from before, so that the next call changes that
// size.
func (self *DiffOptionsManager) IncreaseContextSize() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.showWholeFile {
		self.showWholeFile = false
		return
	}
	if self.contextSize < math.MaxUint64 {
		self.contextSize++
	}
}

// DecreaseContextSize shows one line of context less. While whole files are shown,
// it only goes back to the size from before, like IncreaseContextSize.
func (self *DiffOptionsManager) DecreaseContextSize() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.showWholeFile {
		self.showWholeFile = false
		return
	}
	if self.contextSize > 0 {
		self.contextSize--
	}
}

// RenameSimilarityThreshold returns how similar, in percent, a deleted and an added
// file must be for git to treat them as a rename.
func (self *DiffOptionsManager) RenameSimilarityThreshold() int {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	return self.renameSimilarityThreshold
}

func (self *DiffOptionsManager) IncreaseRenameSimilarityThreshold() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.renameSimilarityThreshold < 100 {
		self.renameSimilarityThreshold = min(100, self.renameSimilarityThreshold+5)
	}
}

func (self *DiffOptionsManager) DecreaseRenameSimilarityThreshold() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if self.renameSimilarityThreshold > 5 {
		self.renameSimilarityThreshold = max(5, self.renameSimilarityThreshold-5)
	}
}

// IgnoresWhitespace returns whether diffs leave out changes that only touch
// whitespace.
func (self *DiffOptionsManager) IgnoresWhitespace() bool {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	return self.ignoreWhitespace
}

func (self *DiffOptionsManager) ToggleIgnoreWhitespace() {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.ignoreWhitespace = !self.ignoreWhitespace
}
