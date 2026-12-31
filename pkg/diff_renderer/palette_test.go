package diff_renderer

import (
	"bytes"
	"os"
	"regexp"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestCustomColors(t *testing.T) {
	original := rgbPalette(false, "#000000")
	assert.Equal(t, original, original.withCustomColors(config.DiffColorsConfig{}))

	custom := original.withCustomColors(config.DiffColorsConfig{
		DeletedLine:  config.StyleConfig{Bg: "red"},
		DeletedWords: config.StyleConfig{Fg: []string{"white", "bold"}},
		AddedLine:    config.StyleConfig{Fg: []string{"green"}, Bg: "default"},
		FileHeader:   config.StyleConfig{Fg: []string{"yellow"}},
	})
	assert.Equal(t, style{background: "41"}, custom.deleted.normal)
	assert.Equal(t, style{text: "37;1", background: original.deleted.emphasized.background}, custom.deleted.emphasized)
	assert.Equal(t, style{text: "32", background: "49"}, custom.added.normal)
	assert.Equal(t, style{text: "33"}, custom.fileHeader)
	assert.Equal(t, original.added.emphasized, custom.added.emphasized)
}

func TestCustomColorsWithFewColors(t *testing.T) {
	custom := basicPalette().withCustomColors(config.DiffColorsConfig{
		DeletedWords: config.StyleConfig{Bg: "blue"},
		AddedWords:   config.StyleConfig{Fg: []string{"cyan"}},
	})
	assert.Equal(t, style{text: "31", background: "44"}, custom.deleted.emphasized)
	assert.Equal(t, style{text: "36", background: "7"}, custom.added.emphasized)
}

func TestColoredTextScheme(t *testing.T) {
	colors := config.DiffColorsConfig{
		Scheme:       "coloredText",
		DeletedWords: config.StyleConfig{Bg: "blue"},
	}
	palette := newRenderer(nil, Options{Colors: 1 << 24, CustomColors: colors}).palette
	assert.Equal(t, style{text: "31"}, palette.deleted.normal)
	assert.Equal(t, style{text: "31", background: "44"}, palette.deleted.emphasized)
	assert.Equal(t, style{text: "32"}, palette.added.normal)
	assert.Equal(t, style{text: "32", background: "48;2;31;31;31"}, palette.added.emphasized)
	assert.Equal(t, rgbPalette(false, "#000000").fileHeader, palette.fileHeader)
}

// The documentation lists all colors with their defaults for a black background
func TestDocumentedColorsAreTheDefaults(t *testing.T) {
	docs, err := os.ReadFile("../../docs-master/Custom_DiffRenderers.md")
	assert.NoError(t, err)
	example := regexp.MustCompile("(?s)```yaml\n(gui:\n  theme:\n    diffColors:\n      deletedLine:.*?)```").FindSubmatch(docs)
	assert.NotNil(t, example)

	var userConfig config.UserConfig
	decoder := yaml.NewDecoder(bytes.NewReader(example[1]))
	decoder.KnownFields(true)
	assert.NoError(t, decoder.Decode(&userConfig))

	assert.Equal(t, rgbPalette(false, "#000000"), palette{}.withCustomColors(userConfig.Gui.Theme.DiffColors))
}
