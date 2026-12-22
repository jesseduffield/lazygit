package config

import "math"

// DiffContextSizeManager holds the number of context lines that diffs are shown
// with. It starts out as git.diffContextSize and can be changed while lazygit runs.
// Changes go into the loaded user config, so they last until it is reloaded.
type DiffContextSizeManager struct {
	getUserConfig func() *UserConfig
}

func NewDiffContextSizeManager(getUserConfig func() *UserConfig) *DiffContextSizeManager {
	return &DiffContextSizeManager{getUserConfig: getUserConfig}
}

// Size returns the number of context lines to show around each change.
func (self *DiffContextSizeManager) Size() uint64 {
	return self.getUserConfig().Git.DiffContextSize
}

func (self *DiffContextSizeManager) Increase() {
	if self.getUserConfig().Git.DiffContextSize < math.MaxUint64 {
		self.getUserConfig().Git.DiffContextSize++
	}
}

func (self *DiffContextSizeManager) Decrease() {
	if self.getUserConfig().Git.DiffContextSize > 0 {
		self.getUserConfig().Git.DiffContextSize--
	}
}
