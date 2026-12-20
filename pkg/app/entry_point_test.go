package app

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func TestMergeBuildInfo(t *testing.T) {
	scenarios := []struct {
		name        string
		buildInfo   BuildInfo
		goBuildInfo *debug.BuildInfo
		expected    BuildInfo
	}{
		{
			name:      "version set by ldflags",
			buildInfo: BuildInfo{Version: "0.66.2", BuildSource: "binaryRelease"},
			goBuildInfo: &debug.BuildInfo{
				Main:     debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}},
			},
			expected: BuildInfo{Version: "0.66.2", BuildSource: "binaryRelease"},
		},
		{
			name:      "built from a git checkout",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.66.3-0.20261103120000-0123456789ab+dirty"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "0123456789abcdef"},
					{Key: "vcs.time", Value: "2026-11-03T12:00:00Z"},
				},
			},
			expected: BuildInfo{
				Commit:      "0123456789abcdef",
				Date:        "2026-11-03T12:00:00Z",
				Version:     "v0.66.2+01234567-dirty",
				BuildSource: "unknown",
			},
		},
		{
			name:      "built from a git checkout at a tag",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main:     debug.Module{Version: "v0.66.2"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}},
			},
			expected: BuildInfo{Commit: "0123456789abcdef", Version: "v0.66.2+01234567", BuildSource: "unknown"},
		},
		{
			name:      "built from a git checkout without module version",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main:     debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}},
			},
			expected: BuildInfo{Commit: "0123456789abcdef", Version: "01234567", BuildSource: "unknown"},
		},
		{
			name:      "built with go install",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.66.2"},
			},
			expected: BuildInfo{Version: "0.66.2", BuildSource: "goInstall"},
		},
		{
			name:      "built with go install from a branch",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.66.3-0.20261103120000-0123456789ab"},
			},
			expected: BuildInfo{Commit: "0123456789ab", Version: "v0.66.2+01234567", BuildSource: "unknown"},
		},
		{
			name:      "built with go install from a branch without tags",
			buildInfo: BuildInfo{BuildSource: "unknown"},
			goBuildInfo: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.0.0-20261103120000-0123456789ab"},
			},
			expected: BuildInfo{Commit: "0123456789ab", Version: "01234567", BuildSource: "unknown"},
		},
		{
			name:        "no build info",
			buildInfo:   BuildInfo{BuildSource: "unknown"},
			goBuildInfo: nil,
			expected:    BuildInfo{Version: "unversioned", BuildSource: "unknown"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			buildInfo := s.buildInfo
			mergeBuildInfo(&buildInfo, s.goBuildInfo)
			assert.Equal(t, s.expected, buildInfo)
		})
	}
}

func TestAppendToConfigFileList(t *testing.T) {
	scenarios := []struct {
		name        string
		envVar      string
		configFiles string
		expected    string
	}{
		{
			name:        "no env var, no files",
			envVar:      "",
			configFiles: "",
			expected:    "",
		},
		{
			name:        "no env var",
			envVar:      "",
			configFiles: "c.yml,d.yml",
			expected:    "c.yml,d.yml",
		},
		{
			name:        "no files",
			envVar:      "a.yml,b.yml",
			configFiles: "",
			expected:    "a.yml,b.yml",
		},
		{
			name:        "env var and files",
			envVar:      "a.yml,b.yml",
			configFiles: "c.yml,d.yml",
			expected:    "a.yml,b.yml,c.yml,d.yml",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("LG_TEST_CONFIG_FILE", s.envVar)
			appendToConfigFileList("LG_TEST_CONFIG_FILE", s.configFiles)
			assert.Equal(t, s.expected, os.Getenv("LG_TEST_CONFIG_FILE"))
		})
	}
}

func TestMakeConfigFilePathsAbsolute(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	absPath := filepath.Join(t.TempDir(), "c.yml")

	scenarios := []struct {
		name     string
		envVar   string
		expected string
	}{
		{
			name:     "no env var",
			envVar:   "",
			expected: "",
		},
		{
			name:     "relative and absolute paths",
			envVar:   "a.yml,../b.yml," + absPath,
			expected: filepath.Join(cwd, "a.yml") + "," + filepath.Join(filepath.Dir(cwd), "b.yml") + "," + absPath,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("LG_TEST_CONFIG_FILE", s.envVar)
			assert.NoError(t, makeConfigFilePathsAbsolute("LG_TEST_CONFIG_FILE"))
			assert.Equal(t, s.expected, os.Getenv("LG_TEST_CONFIG_FILE"))
		})
	}
}

func TestMakeConfigDirAbsolute(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	absDir := t.TempDir()

	scenarios := []struct {
		name     string
		envVar   string
		expected string
	}{
		{
			name:     "no env var",
			envVar:   "",
			expected: "",
		},
		{
			name:     "relative path",
			envVar:   "../config",
			expected: filepath.Join(filepath.Dir(cwd), "config"),
		},
		{
			name:     "absolute path",
			envVar:   absDir,
			expected: absDir,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("CONFIG_DIR", s.envVar)
			assert.NoError(t, makeConfigDirAbsolute())
			assert.Equal(t, s.expected, os.Getenv("CONFIG_DIR"))
		})
	}
}

func TestParseBlameArg(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	assert.NoError(t, err)
	t.Chdir(dir)

	scenarios := []struct {
		name          string
		arg           string
		expectedPath  string
		expectedLine  int
		expectError   bool
		skipOnWindows bool
	}{
		{
			name:         "relative path",
			arg:          "file.txt:12",
			expectedPath: filepath.Join(dir, "file.txt"),
			expectedLine: 12,
		},
		{
			name:         "absolute path",
			arg:          filepath.Join(dir, "sub", "file.txt") + ":3",
			expectedPath: filepath.Join(dir, "sub", "file.txt"),
			expectedLine: 3,
		},
		{
			name:          "path with a colon",
			arg:           "a:b.txt:7",
			expectedPath:  filepath.Join(dir, "a:b.txt"),
			expectedLine:  7,
			skipOnWindows: true,
		},
		{name: "no line", arg: "file.txt", expectError: true},
		{name: "empty line", arg: "file.txt:", expectError: true},
		{name: "line that is no number", arg: "file.txt:abc", expectError: true},
		{name: "line zero", arg: "file.txt:0", expectError: true},
		{name: "no path", arg: ":12", expectError: true},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			if s.skipOnWindows && runtime.GOOS == "windows" {
				t.Skip("file names can't contain colons on Windows")
			}
			path, line, err := parseBlameArg(s.arg)
			if s.expectError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expectedPath, path)
			assert.Equal(t, s.expectedLine, line)
		})
	}
}

func TestParseLineRangeArg(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	assert.NoError(t, os.WriteFile(file, []byte("content\n"), 0o644))

	scenarios := []struct {
		name          string
		arg           string
		filterPath    string
		expectedLines *models.LineRange
		expectError   bool
	}{
		{name: "no range", arg: "", filterPath: file, expectedLines: nil},
		{name: "range", arg: "13,27", filterPath: file, expectedLines: &models.LineRange{Start: 13, End: 27}},
		{name: "single line", arg: "5,5", filterPath: file, expectedLines: &models.LineRange{Start: 5, End: 5}},
		{name: "file that doesn't exist", arg: "1,2", filterPath: filepath.Join(dir, "deleted.txt"), expectError: true},
		{name: "directory", arg: "1,2", filterPath: dir, expectError: true},
		{name: "no end", arg: "13", filterPath: file, expectError: true},
		{name: "empty end", arg: "13,", filterPath: file, expectError: true},
		{name: "end before start", arg: "27,13", filterPath: file, expectError: true},
		{name: "line zero", arg: "0,5", filterPath: file, expectError: true},
		{name: "not a number", arg: "a,b", filterPath: file, expectError: true},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			lines, err := parseLineRangeArg(s.arg, s.filterPath)
			if s.expectError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expectedLines, lines)
		})
	}
}

func TestTakeFocusStateFilePath(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	absPath := filepath.Join(t.TempDir(), "focus-state")

	scenarios := []struct {
		name     string
		envVar   string
		expected string
	}{
		{
			name:     "no env var",
			envVar:   "",
			expected: "",
		},
		{
			name:     "relative path",
			envVar:   "../focus-state",
			expected: filepath.Join(filepath.Dir(cwd), "focus-state"),
		},
		{
			name:     "absolute path",
			envVar:   absPath,
			expected: absPath,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv(focusStateFileEnvVar, s.envVar)
			path, err := takeFocusStateFilePath()
			assert.NoError(t, err)
			assert.Equal(t, s.expected, path)
			_, isSet := os.LookupEnv(focusStateFileEnvVar)
			assert.False(t, isSet)
		})
	}
}
