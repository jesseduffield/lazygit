package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEditTemplate(t *testing.T) {
	trueVal := true

	scenarios := []struct {
		name                              string
		osConfig                          *OSConfig
		guessDefaultEditor                func() string
		expectedEditTemplate              string
		expectedEditAtLineTemplate        string
		expectedEditAtLineAndWaitTemplate string
		expectedSuspend                   bool
	}{
		{
			"Default template is vim",
			&OSConfig{},
			func() string { return "" },
			"vim -- {{filename}}",
			"vim +{{line}} -- {{filename}}",
			"vim +{{line}} -- {{filename}}",
			true,
		},
		{
			"Setting a preset",
			&OSConfig{
				EditPreset: "vscode",
			},
			func() string { return "" },
			"code --reuse-window -- {{filename}}",
			"code --reuse-window --goto -- {{filename}}:{{line}}",
			"code --reuse-window --goto --wait -- {{filename}}:{{line}}",
			false,
		},
		{
			"Setting a preset wins over guessed editor",
			&OSConfig{
				EditPreset: "vscode",
			},
			func() string { return "nano" },
			"code --reuse-window -- {{filename}}",
			"code --reuse-window --goto -- {{filename}}:{{line}}",
			"code --reuse-window --goto --wait -- {{filename}}:{{line}}",
			false,
		},
		{
			"Overriding a preset with explicit config (edit)",
			&OSConfig{
				EditPreset:    "vscode",
				Edit:          "myeditor {{filename}}",
				SuspendOnEdit: &trueVal,
			},
			func() string { return "" },
			"myeditor {{filename}}",
			"code --reuse-window --goto -- {{filename}}:{{line}}",
			"code --reuse-window --goto --wait -- {{filename}}:{{line}}",
			true,
		},
		{
			"Overriding a preset with explicit config (edit at line)",
			&OSConfig{
				EditPreset:    "vscode",
				EditAtLine:    "myeditor --line={{line}} {{filename}}",
				SuspendOnEdit: &trueVal,
			},
			func() string { return "" },
			"code --reuse-window -- {{filename}}",
			"myeditor --line={{line}} {{filename}}",
			"code --reuse-window --goto --wait -- {{filename}}:{{line}}",
			true,
		},
		{
			"Overriding a preset with explicit config (edit at line and wait)",
			&OSConfig{
				EditPreset:        "vscode",
				EditAtLineAndWait: "myeditor --line={{line}} -w {{filename}}",
				SuspendOnEdit:     &trueVal,
			},
			func() string { return "" },
			"code --reuse-window -- {{filename}}",
			"code --reuse-window --goto -- {{filename}}:{{line}}",
			"myeditor --line={{line}} -w {{filename}}",
			true,
		},
		{
			"Unknown preset name",
			&OSConfig{
				EditPreset: "thisPresetDoesNotExist",
			},
			func() string { return "" },
			"vim -- {{filename}}",
			"vim +{{line}} -- {{filename}}",
			"vim +{{line}} -- {{filename}}",
			true,
		},
		{
			"Guessing a preset from guessed editor",
			&OSConfig{},
			func() string { return "emacs" },
			"emacs -- {{filename}}",
			"emacs +{{line}} -- {{filename}}",
			"emacs +{{line}} -- {{filename}}",
			true,
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			template, suspend := GetEditTemplate("bash", s.osConfig, s.guessDefaultEditor)
			assert.Equal(t, s.expectedEditTemplate, template)
			assert.Equal(t, s.expectedSuspend, suspend)

			template, suspend = GetEditAtLineTemplate("bash", s.osConfig, s.guessDefaultEditor)
			assert.Equal(t, s.expectedEditAtLineTemplate, template)
			assert.Equal(t, s.expectedSuspend, suspend)

			template = GetEditAtLineAndWaitTemplate("bash", s.osConfig, s.guessDefaultEditor)
			assert.Equal(t, s.expectedEditAtLineAndWaitTemplate, template)
		})
	}
}

func TestNvimRemotePresetForShell(t *testing.T) {
	type templates struct {
		edit            string
		editAtLine      string
		openDirInEditor string
	}

	posix := templates{
		edit:            `[ -z "$NVIM" ] && (nvim -- {{filename}}) || (nvim --server "$NVIM" --remote-send "q" && nvim --server "$NVIM" --remote-tab {{filename}})`,
		editAtLine:      `[ -z "$NVIM" ] && (nvim +{{line}} -- {{filename}}) || (nvim --server "$NVIM" --remote-send "q" &&  nvim --server "$NVIM" --remote-tab {{filename}} && nvim --server "$NVIM" --remote-send ":{{line}}<CR>")`,
		openDirInEditor: `[ -z "$NVIM" ] && (nvim -- {{dir}}) || (nvim --server "$NVIM" --remote-send "q" && nvim --server "$NVIM" --remote-tab {{dir}})`,
	}
	fish := templates{
		edit:            `begin; if test -z "$NVIM"; nvim -- {{filename}}; else; nvim --server "$NVIM" --remote-send "q"; nvim --server "$NVIM" --remote-tab {{filename}}; end; end`,
		editAtLine:      `begin; if test -z "$NVIM"; nvim +{{line}} -- {{filename}}; else; nvim --server "$NVIM" --remote-send "q"; nvim --server "$NVIM" --remote-tab {{filename}}; nvim --server "$NVIM" --remote-send ":{{line}}<CR>"; end; end`,
		openDirInEditor: `begin; if test -z "$NVIM"; nvim -- {{dir}}; else; nvim --server "$NVIM" --remote-send "q"; nvim --server "$NVIM" --remote-tab {{dir}}; end; end`,
	}
	nushell := templates{
		edit:            `if ($env.NVIM? | is-empty) { nvim -- {{filename}} } else { nvim --server $env.NVIM --remote-send "q"; nvim --server $env.NVIM --remote-tab {{filename}} }`,
		editAtLine:      `if ($env.NVIM? | is-empty) { nvim +{{line}} -- {{filename}} } else { nvim --server $env.NVIM --remote-send "q"; nvim --server $env.NVIM --remote-tab {{filename}}; nvim --server $env.NVIM --remote-send ":{{line}}<CR>" }`,
		openDirInEditor: `if ($env.NVIM? | is-empty) { nvim -- {{dir}} } else { nvim --server $env.NVIM --remote-send "q"; nvim --server $env.NVIM --remote-tab {{dir}} }`,
	}
	/* EXPECTED:
	cmd := templates{
		edit:            `if not defined NVIM (nvim -- {{filename}}) else (nvim --server "%NVIM%" --remote-send "q" && nvim --server "%NVIM%" --remote-tab {{filename}})`,
		editAtLine:      `if not defined NVIM (nvim +{{line}} -- {{filename}}) else (nvim --server "%NVIM%" --remote-send "q" && nvim --server "%NVIM%" --remote-tab {{filename}} && nvim --server "%NVIM%" --remote-send ":{{line}}<CR>")`,
		openDirInEditor: `if not defined NVIM (nvim -- {{dir}}) else (nvim --server "%NVIM%" --remote-send "q" && nvim --server "%NVIM%" --remote-tab {{dir}})`,
	}
	*/

	scenarios := []struct {
		name      string
		shell     string
		nuVersion string
		expected  templates
	}{
		{name: "bash", shell: "/bin/bash", expected: posix},
		{name: "fish", shell: "/usr/bin/fish", expected: fish},
		{name: "nushell", shell: "/usr/bin/nu", expected: nushell},
		/* EXPECTED:
		{name: "zsh started from nushell", shell: "/bin/zsh", nuVersion: "0.117.0", expected: posix},
		ACTUAL: */
		{name: "zsh started from nushell", shell: "/bin/zsh", nuVersion: "0.117.0", expected: nushell},
		/* EXPECTED:
		{name: "cmd", shell: "cmd", expected: cmd},
		ACTUAL: */
		{name: "cmd", shell: "cmd", expected: posix},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			t.Setenv("NU_VERSION", s.nuVersion)
			osConfig := &OSConfig{EditPreset: "nvim-remote"}
			guessDefaultEditor := func() string { return "" }

			template, _ := GetEditTemplate(s.shell, osConfig, guessDefaultEditor)
			assert.Equal(t, s.expected.edit, template)

			template, _ = GetEditAtLineTemplate(s.shell, osConfig, guessDefaultEditor)
			assert.Equal(t, s.expected.editAtLine, template)

			template, _ = GetOpenDirInEditorTemplate(s.shell, osConfig, guessDefaultEditor)
			assert.Equal(t, s.expected.openDirInEditor, template)
		})
	}
}
