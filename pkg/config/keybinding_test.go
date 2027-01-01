package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestKeybindingUnmarshalYAML(t *testing.T) {
	scenarios := []struct {
		name     string
		input    string
		expected []string
		wantErr  bool
	}{
		{
			name:     "scalar string",
			input:    `q`,
			expected: []string{"q"},
		},
		{
			name:     "scalar with special characters",
			input:    `<esc>`,
			expected: []string{"<esc>"},
		},
		{
			name:     "sequence with one element",
			input:    `[q]`,
			expected: []string{"q"},
		},
		{
			name:     "sequence with multiple elements",
			input:    `["q", "<esc>"]`,
			expected: []string{"q", "<esc>"},
		},
		{
			name:     "empty sequence",
			input:    `[]`,
			expected: []string{},
		},
		{
			name:     "scalar <disabled> decodes to empty",
			input:    `<disabled>`,
			expected: []string{},
		},
		{
			name:     "scalar empty string decodes to empty",
			input:    `""`,
			expected: []string{},
		},
		{
			name:     "<disabled> entries are filtered out of a sequence",
			input:    `["q", "<disabled>", "<esc>"]`,
			expected: []string{"q", "<esc>"},
		},
		{
			name:    "mapping is rejected",
			input:   `{key: q}`,
			wantErr: true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			var k Keybinding
			err := yaml.Unmarshal([]byte(s.input), &k)
			if s.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expected, k.Keys)
		})
	}
}

func TestKeybindingMarshalYAML(t *testing.T) {
	scenarios := []struct {
		name     string
		input    Keybinding
		expected string
	}{
		{
			name:     "single key emits a scalar",
			input:    NewKeybinding("q"),
			expected: "q\n",
		},
		{
			name:     "multiple keys emit a flow sequence",
			input:    NewKeybinding("q", "<esc>"),
			expected: "[q, <esc>]\n",
		},
		{
			name:     "empty keybinding emits an empty sequence",
			input:    Keybinding{},
			expected: "[]\n",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			out, err := yaml.Marshal(s.input)
			assert.NoError(t, err)
			assert.Equal(t, s.expected, string(out))
		})
	}
}

func TestKeybindingMarshalJSON(t *testing.T) {
	scenarios := []struct {
		name     string
		input    Keybinding
		expected string
	}{
		{
			name:     "single key emits a string",
			input:    NewKeybinding("q"),
			expected: `"q"`,
		},
		{
			name:     "multiple keys emit an array",
			input:    NewKeybinding("q", "esc"),
			expected: `["q","esc"]`,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			out, err := json.Marshal(s.input)
			assert.NoError(t, err)
			assert.Equal(t, s.expected, string(out))
		})
	}
}

func TestKeybindingIsUserAssigned(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	assert.NoError(t, os.WriteFile(path, []byte("keybinding:\n"+
		"  universal:\n"+
		"    quit: [x, <c-c>]\n"), 0o644))

	userConfig, err := loadUserConfigWithDefaults([]*ConfigFile{
		{Path: path, Policy: ConfigFilePolicyErrorIfMissing},
	}, true)
	assert.NoError(t, err)

	isUserAssigned := func(keybinding Keybinding, label string) bool {
		return keybinding.IsUserAssigned(GetValidatedKeyBindingKey(label))
	}
	universal := userConfig.Keybinding.Universal
	assert.True(t, isUserAssigned(universal.Quit, "x"))
	// The default <ctrl+c> under another name
	assert.False(t, isUserAssigned(universal.Quit, "<c-c>"))
	assert.False(t, isUserAssigned(universal.Return, "<esc>"))
	assert.True(t, isUserAssigned(NewKeybinding("x"), "x"))
}

func TestKeybindingIsSetInConfigFile(t *testing.T) {
	dir := t.TempDir()
	globalPath := filepath.Join(dir, "global.yml")
	repoPath := filepath.Join(dir, "repo.yml")
	assert.NoError(t, os.WriteFile(globalPath, []byte("keybinding:\n"+
		"  files:\n"+
		"    commitChanges: c\n"), 0o644))
	assert.NoError(t, os.WriteFile(repoPath, []byte("keybinding:\n"+
		"  files:\n"+
		"    stashAllChanges: x\n"), 0o644))

	userConfig, err := loadUserConfigWithDefaults([]*ConfigFile{
		{Path: globalPath, Policy: ConfigFilePolicyErrorIfMissing},
		{Path: repoPath, Policy: ConfigFilePolicyErrorIfMissing},
	}, true)
	assert.NoError(t, err)

	files := userConfig.Keybinding.Files
	// The default key, and the file that is loaded last doesn't mention it
	assert.True(t, files.CommitChanges.IsSetInConfigFile())
	assert.True(t, files.StashAllChanges.IsSetInConfigFile())
	assert.False(t, files.ToggleStagedAll.IsSetInConfigFile())
}

func TestKeybindingYAMLRoundTrip(t *testing.T) {
	scenarios := []Keybinding{
		NewKeybinding("q"),
		NewKeybinding("q", "<esc>"),
		NewKeybinding("<ctrl+c>", "<ctrl+d>", "<esc>"),
	}
	for _, original := range scenarios {
		out, err := yaml.Marshal(original)
		assert.NoError(t, err)
		var decoded Keybinding
		assert.NoError(t, yaml.Unmarshal(out, &decoded))
		assert.Equal(t, original.Keys, decoded.Keys)
	}
}

func TestKeybindingConfigYAMLAcceptsBothForms(t *testing.T) {
	scenarios := []struct {
		name     string
		yaml     string
		expected []string
	}{
		{
			name:     "scalar form",
			yaml:     "quit: q\n",
			expected: []string{"q"},
		},
		{
			name:     "sequence form",
			yaml:     "quit: [q, <esc>]\n",
			expected: []string{"q", "<esc>"},
		},
		{
			name:     "block sequence form",
			yaml:     "quit:\n  - q\n  - <esc>\n",
			expected: []string{"q", "<esc>"},
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			var cfg KeybindingUniversalConfig
			assert.NoError(t, yaml.Unmarshal([]byte(s.yaml), &cfg))
			assert.Equal(t, s.expected, cfg.Quit.Keys)
		})
	}
}

func TestJumpToBlockYAMLAcceptsMixedForms(t *testing.T) {
	yamlInput := `
jumpToBlock:
  - "1"
  - ["2", "@"]
  - "3"
  - "4"
  - "5"
`
	var cfg KeybindingUniversalConfig
	assert.NoError(t, yaml.Unmarshal([]byte(yamlInput), &cfg))
	keys := lo.Map(cfg.JumpToBlock, func(keybinding Keybinding, _ int) []string { return keybinding.Keys })
	assert.Equal(t, [][]string{{"1"}, {"2", "@"}, {"3"}, {"4"}, {"5"}}, keys)
}
