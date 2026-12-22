package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestKeybindingUnmarshalYAML(t *testing.T) {
	scenarios := []struct {
		name     string
		input    string
		expected Keybinding
		wantErr  bool
	}{
		{
			name:     "scalar string",
			input:    `q`,
			expected: NewKeybinding("q"),
		},
		{
			name:     "scalar with special characters",
			input:    `<esc>`,
			expected: NewKeybinding("<esc>"),
		},
		{
			name:     "sequence with one element",
			input:    `[q]`,
			expected: NewKeybinding("q"),
		},
		{
			name:     "sequence with multiple elements",
			input:    `["q", "<esc>"]`,
			expected: NewKeybinding("q", "<esc>"),
		},
		{
			name:     "empty sequence",
			input:    `[]`,
			expected: Keybinding{Keys: []string{}},
		},
		{
			name:     "scalar <disabled> decodes to empty",
			input:    `<disabled>`,
			expected: Keybinding{Keys: []string{}},
		},
		{
			name:     "scalar empty string decodes to empty",
			input:    `""`,
			expected: Keybinding{Keys: []string{}},
		},
		{
			name:     "<disabled> entries are filtered out of a sequence",
			input:    `["q", "<disabled>", "<esc>"]`,
			expected: NewKeybinding("q", "<esc>"),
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
			assert.Equal(t, s.expected, k)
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
		assert.Equal(t, original, decoded)
	}
}

func TestKeybindingConfigYAMLAcceptsBothForms(t *testing.T) {
	scenarios := []struct {
		name     string
		yaml     string
		expected Keybinding
	}{
		{
			name:     "scalar form",
			yaml:     "quit: q\n",
			expected: NewKeybinding("q"),
		},
		{
			name:     "sequence form",
			yaml:     "quit: [q, <esc>]\n",
			expected: NewKeybinding("q", "<esc>"),
		},
		{
			name:     "block sequence form",
			yaml:     "quit:\n  - q\n  - <esc>\n",
			expected: NewKeybinding("q", "<esc>"),
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			var cfg KeybindingUniversalConfig
			assert.NoError(t, yaml.Unmarshal([]byte(s.yaml), &cfg))
			assert.Equal(t, s.expected, cfg.Quit)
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
	expected := []Keybinding{NewKeybinding("1"), NewKeybinding("2", "@"), NewKeybinding("3"), NewKeybinding("4"), NewKeybinding("5")}
	assert.Equal(t, expected, cfg.JumpToBlock)
}
