package updates

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestCheckForUpdate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.67.0"}`))
	}))
	defer server.Close()

	scenarios := []struct {
		currentVersion string
		expected       *types.VersionNumber
	}{
		{currentVersion: "0.66.2", expected: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}},
		{currentVersion: "0.67.0", expected: nil},
		{currentVersion: "0.67.1", expected: nil},
	}

	for _, s := range scenarios {
		t.Run(s.currentVersion, func(t *testing.T) {
			updater := newTestUpdater(t, server, s.currentVersion, Installation{Kind: InstallKindRelease})
			newVersion, err := updater.CheckForUpdate()
			assert.NoError(t, err)
			assert.Equal(t, s.expected, newVersion)
			assert.Equal(t, s.expected, updater.Status().AvailableVersion)

			state := updater.readAppState()
			assert.Equal(t, "v0.67.0", state.Updates.LatestVersion)
			assert.WithinDuration(t, time.Now(), time.Unix(state.Updates.LastCheck, 0), time.Minute)
		})
	}
}

func TestCheckForUpdateWithChecksTurnedOff(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.67.0"}`))
	}))
	defer server.Close()
	v0670 := &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}

	updater := newTestUpdater(t, server, "0.66.2", Installation{Kind: InstallKindRelease})
	updater.UserConfig().Update.Days = 0

	// The user checks with `u`, and the note shows the result
	newVersion, err := updater.CheckForUpdate()
	assert.NoError(t, err)
	assert.Equal(t, v0670, newVersion)
	assert.Equal(t, v0670, updater.Status().AvailableVersion)

	// The hourly test whether a check is due keeps the status
	assert.NoError(t, updater.CheckForUpdateIfDue())
	assert.Equal(t, v0670, updater.Status().AvailableVersion)
}

func TestComparableVersion(t *testing.T) {
	scenarios := []struct {
		buildSource string
		version     string
		expected    *types.VersionNumber
	}{
		{buildSource: "binaryRelease", version: "0.66.2", expected: &types.VersionNumber{Major: 0, Minor: 66, Patch: 2}},
		{buildSource: "unknown", version: "v0.66.2+0123abcd", expected: &types.VersionNumber{Major: 0, Minor: 66, Patch: 2}},
		{buildSource: "unknown", version: "v0.66.2+0123abcd-dirty", expected: &types.VersionNumber{Major: 0, Minor: 66, Patch: 2}},
		{buildSource: "unknown", version: "0123abcd", expected: nil},
		{buildSource: "unknown", version: "unversioned", expected: nil},
		{buildSource: "Homebrew", version: "HEAD-0123abc", expected: nil},
		{buildSource: "integration test", version: "v0.66.2+0123abcd", expected: nil},
	}

	for _, s := range scenarios {
		t.Run(s.buildSource+" "+s.version, func(t *testing.T) {
			assert.Equal(t, s.expected, comparableVersion(s.buildSource, s.version))
		})
	}
}

func TestCheckForUpdateIfDue(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"tag_name":"v0.67.0"}`))
	}))
	defer server.Close()

	now := time.Date(2026, 11, 3, 9, 0, 0, 0, time.Local)
	scenarios := []struct {
		name          string
		version       string
		method        string
		days          int64
		lastCheck     time.Time
		latestVersion string
		expectCheck   bool
		expectStatus  *types.VersionNumber
	}{
		{
			name:         "never checked",
			version:      "0.66.2",
			method:       "prompt",
			days:         1,
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:          "checked earlier today",
			version:       "0.66.2",
			method:        "prompt",
			days:          1,
			lastCheck:     time.Date(2026, 11, 3, 0, 1, 0, 0, time.Local),
			latestVersion: "v0.66.3",
			expectCheck:   false,
			expectStatus:  &types.VersionNumber{Major: 0, Minor: 66, Patch: 3},
		},
		{
			name:         "checked yesterday, less than 24 hours ago",
			version:      "0.66.2",
			method:       "prompt",
			days:         1,
			lastCheck:    time.Date(2026, 11, 2, 10, 0, 0, 0, time.Local),
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:          "checked six days ago, checking once a week",
			version:       "0.66.2",
			method:        "prompt",
			days:          7,
			lastCheck:     time.Date(2026, 10, 28, 9, 0, 0, 0, time.Local),
			latestVersion: "v0.66.2",
			expectCheck:   false,
			expectStatus:  nil,
		},
		{
			name:         "checked seven days ago, checking once a week",
			version:      "0.66.2",
			method:       "prompt",
			days:         7,
			lastCheck:    time.Date(2026, 10, 27, 23, 0, 0, 0, time.Local),
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:          "update.days 0",
			version:       "0.66.2",
			method:        "prompt",
			days:          0,
			lastCheck:     time.Date(2026, 10, 1, 9, 0, 0, 0, time.Local),
			latestVersion: "v0.66.3",
			expectCheck:   false,
			expectStatus:  nil,
		},
		{
			name:          "update.days negative",
			version:       "0.66.2",
			method:        "prompt",
			days:          -1,
			lastCheck:     time.Date(2026, 10, 1, 9, 0, 0, 0, time.Local),
			latestVersion: "v0.66.3",
			expectCheck:   false,
			expectStatus:  nil,
		},
		{
			name:         "checked in the future, when the clock was wrong",
			version:      "0.66.2",
			method:       "prompt",
			days:         1,
			lastCheck:    time.Date(2027, 5, 1, 9, 0, 0, 0, time.Local),
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:         "update.method never",
			version:      "0.66.2",
			method:       "never",
			days:         1,
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:         "dev build based on a release",
			version:      "v0.66.2+0123abcd",
			method:       "prompt",
			days:         1,
			expectCheck:  true,
			expectStatus: &types.VersionNumber{Major: 0, Minor: 67, Patch: 0},
		},
		{
			name:        "dev build that isn't based on a release",
			version:     "0123abcd",
			method:      "prompt",
			days:        1,
			expectCheck: false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			requests = 0
			updater := newTestUpdater(t, server, "0.66.2", Installation{Kind: InstallKindRelease})
			updater.installation = DetectInstallation(BuildSourceRelease, s.version, "/home/user/.local/bin/lazygit")
			updater.currentVersion = comparableVersion(BuildSourceRelease, s.version)
			updater.UserConfig().Update.Method = s.method
			updater.UserConfig().Update.Days = s.days
			updater.now = func() time.Time { return now }
			if !s.lastCheck.IsZero() {
				updater.appState.(*fakeAppStateStore).state.Updates.LastCheck = s.lastCheck.Unix()
			}
			updater.appState.(*fakeAppStateStore).state.Updates.LatestVersion = s.latestVersion

			assert.NoError(t, updater.CheckForUpdateIfDue())
			assert.Equal(t, s.expectCheck, requests == 1)
			assert.Equal(t, s.expectStatus, updater.Status().AvailableVersion)
		})
	}
}

func TestStartOfDayAfter(t *testing.T) {
	scenarios := []struct {
		time     time.Time
		days     int
		expected time.Time
	}{
		{time.Date(2026, 11, 3, 9, 5, 0, 0, time.UTC), 0, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 11, 3, 9, 5, 0, 0, time.UTC), 1, time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), 1, time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 11, 3, 23, 59, 0, 0, time.UTC), 7, time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 11, 30, 23, 59, 0, 0, time.UTC), 1, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), 1, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
	}

	for _, s := range scenarios {
		assert.Equal(t, s.expected, startOfDayAfter(s.time, s.days))
	}
}

func TestRefreshStatus(t *testing.T) {
	executablePath := filepath.Join(t.TempDir(), "lazygit")
	writeOldExecutable(t, executablePath)
	v0670 := &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}

	updater := newTestUpdater(t, nil, "0.66.2", Installation{Kind: InstallKindRelease, ExecutablePath: executablePath})
	state := updater.appState.(*fakeAppStateStore).state

	assert.Equal(t, Status{}, updater.RefreshStatus())

	state.Updates.LatestVersion = "v0.66.2"
	assert.Equal(t, Status{}, updater.RefreshStatus())

	state.Updates.LatestVersion = "v0.67.0"
	assert.Equal(t, Status{AvailableVersion: v0670}, updater.RefreshStatus())

	// Another lazygit running from the same executable installs the update
	assert.NoError(t, os.WriteFile(executablePath, []byte("new"), 0o755))
	assert.Equal(t, Status{AvailableVersion: v0670, UpdateInstalled: true}, updater.RefreshStatus())
}

func TestDueReminder(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.Local)
	v0670 := &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}

	scenarios := []struct {
		name            string
		kind            InstallKind
		method          string
		days            *int64
		state           config.UpdatesState
		updateInstalled bool
		expected        *types.VersionNumber
	}{
		{
			name:     "no update",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.66.2"},
			expected: nil,
		},
		{
			name:     "update available",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
		{
			name:     "postponed until tomorrow",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0", RemindAfter: time.Date(2026, 11, 4, 0, 0, 0, 0, time.Local).Unix()},
			expected: nil,
		},
		{
			name:     "postponed until today",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0", RemindAfter: time.Date(2026, 11, 3, 0, 0, 0, 0, time.Local).Unix()},
			expected: v0670,
		},
		{
			name:     "postponed further than tomorrow, when the clock was wrong",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0", RemindAfter: time.Date(2027, 5, 1, 0, 0, 0, 0, time.Local).Unix()},
			expected: v0670,
		},
		{
			name:     "version skipped",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0", SkippedVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "older version skipped",
			kind:     InstallKindRelease,
			state:    config.UpdatesState{LatestVersion: "v0.67.0", SkippedVersion: "v0.66.3"},
			expected: v0670,
		},
		{
			name:            "update installed already",
			kind:            InstallKindRelease,
			state:           config.UpdatesState{LatestVersion: "v0.67.0"},
			updateInstalled: true,
			expected:        nil,
		},
		{
			name:     "update.method never",
			kind:     InstallKindRelease,
			method:   "never",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "update.days 0",
			kind:     InstallKindRelease,
			days:     lo.ToPtr(int64(0)),
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "update.method background",
			kind:     InstallKindRelease,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "update.method background, but lazygit can't update itself",
			kind:     InstallKindHomebrew,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
		{
			name:     "dev build based on a release",
			kind:     InstallKindDevBuild,
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
		{
			name:     "update.method background, dev build",
			kind:     InstallKindDevBuild,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			executablePath := filepath.Join(t.TempDir(), "lazygit")
			writeOldExecutable(t, executablePath)

			updater := newTestUpdater(t, nil, "0.66.2", Installation{Kind: s.kind, ExecutablePath: executablePath})
			if s.method != "" {
				updater.UserConfig().Update.Method = s.method
			}
			if s.days != nil {
				updater.UserConfig().Update.Days = *s.days
			}
			updater.now = func() time.Time { return now }
			updater.appState.(*fakeAppStateStore).state.Updates = s.state
			if s.updateInstalled {
				assert.NoError(t, os.WriteFile(executablePath, []byte("new"), 0o755))
			}

			assert.Equal(t, s.expected, updater.DueReminder())
		})
	}
}

func TestResponsesToTheUpdateMenu(t *testing.T) {
	now := time.Date(2026, 11, 3, 9, 5, 0, 0, time.Local)
	v0670 := &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}

	updater := newTestUpdater(t, nil, "0.66.2", Installation{Kind: InstallKindRelease})
	updater.now = func() time.Time { return now }
	updater.appState.(*fakeAppStateStore).state.Updates = config.UpdatesState{LatestVersion: "v0.67.0"}
	assert.Equal(t, v0670, updater.DueReminder())

	updater.RemindTomorrow()
	assert.Nil(t, updater.DueReminder())
	now = time.Date(2026, 11, 3, 23, 59, 0, 0, time.Local)
	assert.Nil(t, updater.DueReminder())
	now = time.Date(2026, 11, 4, 0, 0, 0, 0, time.Local)
	assert.Equal(t, v0670, updater.DueReminder())

	// The user responds in two lazygit instances; the last response counts
	updater.RemindTomorrow()
	updater.SkipVersion(v0670)
	now = time.Date(2026, 11, 5, 9, 0, 0, 0, time.Local)
	assert.Nil(t, updater.DueReminder())

	updater.RemindTomorrow()
	assert.Nil(t, updater.DueReminder())
	now = time.Date(2026, 11, 6, 9, 0, 0, 0, time.Local)
	assert.Equal(t, v0670, updater.DueReminder())
}

func TestVersionToInstallInBackground(t *testing.T) {
	v0670 := &types.VersionNumber{Major: 0, Minor: 67, Patch: 0}

	scenarios := []struct {
		name            string
		kind            InstallKind
		method          string
		days            *int64
		state           config.UpdatesState
		updateInstalled bool
		expected        *types.VersionNumber
	}{
		{
			name:     "update available",
			kind:     InstallKindRelease,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
		{
			name:     "update.days 0",
			kind:     InstallKindRelease,
			method:   "background",
			days:     lo.ToPtr(int64(0)),
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "prompt",
			kind:     InstallKindRelease,
			method:   "prompt",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "installed with Homebrew",
			kind:     InstallKindHomebrew,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "installed with go install",
			kind:     InstallKindGoInstall,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: v0670,
		},
		{
			name:     "dev build",
			kind:     InstallKindDevBuild,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0"},
			expected: nil,
		},
		{
			name:     "no update",
			kind:     InstallKindRelease,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.66.2"},
			expected: nil,
		},
		{
			name:            "installed already",
			kind:            InstallKindRelease,
			method:          "background",
			state:           config.UpdatesState{LatestVersion: "v0.67.0"},
			updateInstalled: true,
			expected:        nil,
		},
		{
			name:     "skipped",
			kind:     InstallKindRelease,
			method:   "background",
			state:    config.UpdatesState{LatestVersion: "v0.67.0", SkippedVersion: "v0.67.0"},
			expected: nil,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			executablePath := filepath.Join(t.TempDir(), "lazygit")
			writeOldExecutable(t, executablePath)

			updater := newTestUpdater(t, nil, "0.66.2", Installation{Kind: s.kind, ExecutablePath: executablePath})
			updater.UserConfig().Update.Method = s.method
			if s.days != nil {
				updater.UserConfig().Update.Days = *s.days
			}
			updater.appState.(*fakeAppStateStore).state.Updates = s.state
			if s.updateInstalled {
				assert.NoError(t, os.WriteFile(executablePath, []byte("new"), 0o755))
			}

			assert.Equal(t, s.expected, updater.VersionToInstallInBackground())
		})
	}
}

func TestCanInstallInPlace(t *testing.T) {
	scenarios := []struct {
		name           string
		kind           InstallKind
		executablePath string
		goarch         string
		expected       bool
	}{
		{
			name:           "release archive",
			kind:           InstallKindRelease,
			executablePath: "/home/user/.local/bin/lazygit",
			goarch:         "amd64",
			expected:       true,
		},
		{
			name:           "go install",
			kind:           InstallKindGoInstall,
			executablePath: "/home/user/go/bin/lazygit",
			goarch:         "amd64",
			expected:       true,
		},
		{
			name:           "go install by mise",
			kind:           InstallKindGoInstall,
			executablePath: "/home/user/.local/share/mise/installs/go-github-com-jesseduffield-lazygit/0.66.2/bin/lazygit",
			goarch:         "amd64",
			expected:       false,
		},
		{
			name:           "go install at an unknown path",
			kind:           InstallKindGoInstall,
			executablePath: "",
			goarch:         "amd64",
			expected:       false,
		},
		{
			name:           "go install on a platform without release archives",
			kind:           InstallKindGoInstall,
			executablePath: "/home/user/go/bin/lazygit",
			goarch:         "riscv64",
			expected:       false,
		},
		{
			name:           "dev build",
			kind:           InstallKindDevBuild,
			executablePath: "/home/user/go/bin/lazygit",
			goarch:         "amd64",
			expected:       true,
		},
		{
			name:           "dev build in the Nix store",
			kind:           InstallKindDevBuild,
			executablePath: "/nix/store/0123456789abcdef-lazygit/bin/lazygit",
			goarch:         "amd64",
			expected:       false,
		},
		{
			name:           "Homebrew",
			kind:           InstallKindHomebrew,
			executablePath: "/home/linuxbrew/.linuxbrew/Cellar/lazygit/0.66.2/bin/lazygit",
			goarch:         "amd64",
			expected:       false,
		},
		{
			name:           "distribution package",
			kind:           InstallKindOther,
			executablePath: "/usr/bin/lazygit",
			goarch:         "amd64",
			expected:       false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			updater := newTestUpdater(t, nil, "0.66.2", Installation{Kind: s.kind, ExecutablePath: s.executablePath})
			updater.goarch = s.goarch
			assert.Equal(t, s.expected, updater.CanInstallInPlace())
		})
	}
}

func TestInstall(t *testing.T) {
	server := newReleaseServer(t)

	dir := t.TempDir()
	executablePath := filepath.Join(dir, "lazygit")
	writeOldExecutable(t, executablePath)

	updater := newTestUpdater(t, server, "0.66.2", Installation{Kind: InstallKindRelease, ExecutablePath: executablePath})
	assert.NoError(t, updater.CheckCanInstall())
	assert.False(t, updater.IsUpdateInstalled())

	assert.NoError(t, updater.Install(&types.VersionNumber{Major: 0, Minor: 67, Patch: 0}))
	assertFileContent(t, executablePath, "new")
	assertDirContains(t, dir, "lazygit")
	assert.True(t, updater.IsUpdateInstalled())
	assert.True(t, updater.Status().UpdateInstalled)

	// After a restart, the installed version is the running one
	restartedUpdater := newTestUpdater(t, server, "0.67.0", Installation{Kind: InstallKindRelease, ExecutablePath: executablePath})
	assert.False(t, restartedUpdater.IsUpdateInstalled())
}

func TestInstallFails(t *testing.T) {
	server := newReleaseServer(t)

	dir := t.TempDir()
	executablePath := filepath.Join(dir, "lazygit")
	writeOldExecutable(t, executablePath)

	updater := newTestUpdater(t, server, "0.66.2", Installation{Kind: InstallKindRelease, ExecutablePath: executablePath})
	err := updater.Install(&types.VersionNumber{Major: 0, Minor: 68, Patch: 0})
	assert.ErrorContains(t, err, "lazygit_0.68.0_linux_x86_64.tar.gz returned 404 Not Found")
	assertFileContent(t, executablePath, "old")
	assertDirContains(t, dir, "lazygit")
	assert.False(t, updater.IsUpdateInstalled())
}

func TestInstallFromTwoInstances(t *testing.T) {
	server := newReleaseServer(t)

	dir := t.TempDir()
	executablePath := filepath.Join(dir, "lazygit")
	writeOldExecutable(t, executablePath)

	installation := Installation{Kind: InstallKindRelease, ExecutablePath: executablePath}
	updater := newTestUpdater(t, server, "0.66.2", installation)
	otherUpdater := newTestUpdater(t, server, "0.66.2", installation)

	// The other lazygit has downloaded the update and is about to replace the
	// executable when this one finishes installing it
	newPath, err := writeNewExecutable(executablePath, []byte("from the other lazygit"))
	assert.NoError(t, err)
	assert.NoError(t, updater.Install(&types.VersionNumber{Major: 0, Minor: 67, Patch: 0}))

	assert.True(t, otherUpdater.IsUpdateInstalled())
	assert.NoError(t, otherUpdater.installNewExecutable(newPath))
	assertFileContent(t, executablePath, "new")
	assertDirContains(t, dir, "lazygit")

	// Installing again doesn't download anything; the server doesn't have this
	// version
	assert.NoError(t, otherUpdater.Install(&types.VersionNumber{Major: 0, Minor: 68, Patch: 0}))
	assertFileContent(t, executablePath, "new")
	assert.True(t, otherUpdater.Status().UpdateInstalled)
}

// newReleaseServer returns a server that has the release archive of v0.67.0
// for linux on x86_64, with "new" as the content of the lazygit binary
func newReleaseServer(t *testing.T) *httptest.Server {
	t.Helper()

	archive := makeTarGz(t, map[string]string{"LICENSE": "license", "lazygit": "new"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases/download/v0.67.0/lazygit_0.67.0_linux_x86_64.tar.gz" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(archive)
	}))
	t.Cleanup(server.Close)
	return server
}

// writeOldExecutable writes an executable with "old" as its content. It
// backdates the file, because some file systems record the modification time
// with a granularity of several milliseconds, and installing an update right
// afterwards could otherwise give the new file the same time.
func writeOldExecutable(t *testing.T, path string) {
	t.Helper()

	assert.NoError(t, os.WriteFile(path, []byte("old"), 0o755))
	modTime := time.Now().Add(-time.Hour)
	assert.NoError(t, os.Chtimes(path, modTime, modTime))
}

func newTestUpdater(t *testing.T, server *httptest.Server, currentVersion string, installation Installation) *Updater {
	t.Helper()

	version, err := types.ParseVersionNumber(currentVersion)
	assert.NoError(t, err)

	updater := &Updater{
		Common:            common.NewDummyCommon(),
		appState:          &fakeAppStateStore{state: &config.AppState{}},
		installation:      installation,
		currentVersion:    version,
		executableModTime: fileModTime(installation.ExecutablePath),
		goos:              "linux",
		goarch:            "amd64",
		now:               time.Now,
	}
	if server != nil {
		updater.httpClient = server.Client()
		updater.repoURL = server.URL
	}
	return updater
}

type fakeAppStateStore struct {
	state *config.AppState
}

func (self *fakeAppStateStore) ReadAppState() (*config.AppState, error) {
	state := *self.state
	return &state, nil
}

func (self *fakeAppStateStore) UpdateAppState(update func(state *config.AppState)) error {
	update(self.state)
	return nil
}
