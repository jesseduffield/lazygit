package git_commands

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
)

type GitCommon struct {
	*common.Common
	version     *GitVersion
	cmd         oscommands.ICmdObjBuilder
	os          *oscommands.OSCommand
	repoPaths   *RepoPaths
	config      *ConfigCommands
	diffRendererConfigManager *config.DiffRendererConfigManager
	IsGitSvnRepo bool
	Svn         *SvnCommands
	// indexLock serializes lazygit's own short index-writing commands
	// (git add, git reset, etc.). Long-running git svn operations do not take
	// it: holding it across a network fetch would block staging on the UI
	// thread for the whole fetch. Transient index.lock contention with git svn
	// is handled by git_cmd_obj_runner's lock-error retry instead.
	indexLock sync.Mutex
	diffOptionsManager        *config.DiffOptionsManager
}

func (self *GitCommon) detectGitSvnRepo() {
	if self.Common != nil && !self.Common.UserConfig().Git.EnableGitSvnCompat {
		self.IsGitSvnRepo = false
		return
	}

	// Prefer the config: it also covers repos that were initialized with
	// `git svn init` but not fetched yet, and linked worktrees (whose git dir
	// doesn't contain the svn directory, which lives in the common dir).
	if self.cmd != nil {
		output, err := self.cmd.New(
			NewGitCmd("config").Arg("--get-regexp", `^svn-remote\..*\.url$`).ToArgv(),
		).DontLog().RunWithOutput()
		if err == nil && strings.TrimSpace(output) != "" {
			self.IsGitSvnRepo = true
			if self.Common != nil {
				self.Common.Log.Info("Detected Git-SVN repository (found svn-remote config)")
			}
			return
		}
	}

	if self.repoPaths == nil {
		self.IsGitSvnRepo = false
		return
	}

	svnDir := filepath.Join(self.repoPaths.RepoGitDirPath(), "svn")
	if info, err := os.Stat(svnDir); err == nil && info.IsDir() {
		self.IsGitSvnRepo = true
		if self.Common != nil {
			self.Common.Log.Info("Detected Git-SVN repository (found .git/svn)")
		}
	} else {
		self.IsGitSvnRepo = false
	}
}

func NewGitCommon(
	cmn *common.Common,
	version *GitVersion,
	cmd oscommands.ICmdObjBuilder,
	osCommand *oscommands.OSCommand,
	repoPaths *RepoPaths,
	config *ConfigCommands,
	diffRendererConfigManager *config.DiffRendererConfigManager,
	diffOptionsManager *config.DiffOptionsManager,
) *GitCommon {
	gitCommon := &GitCommon{
		Common:      cmn,
		version:     version,
		cmd:         cmd,
		os:          osCommand,
		repoPaths:   repoPaths,
		config:      config,
		diffRendererConfigManager: diffRendererConfigManager,
		diffOptionsManager:        diffOptionsManager,
	}
	gitCommon.detectGitSvnRepo()
	return gitCommon
}

func (self *GitCommon) IsSvnRepo() bool {
	return self.IsGitSvnRepo
}

// IndexLock returns the mutex that serializes lazygit's own short
// index-writing commands (git add/reset).
func (self *GitCommon) IndexLock() *sync.Mutex {
	return &self.indexLock
}
