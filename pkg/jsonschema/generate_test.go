package jsonschema

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/karimkhaleel/jsonschema"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type testColors struct {
	Border []string `yaml:"border"`
}

type testGui struct {
	Theme     testColors `yaml:"theme"`
	DarkTheme testColors `yaml:"darkTheme"`
}

type testConfig struct {
	Gui        testGui    `yaml:"gui"`
	OtherTheme testColors `yaml:"otherTheme"`
}

func TestInlineSharedStructDefinitions(t *testing.T) {
	r := &jsonschema.Reflector{FieldNameTag: "yaml"}
	schema := r.Reflect(&testConfig{})

	repeatedStructs := inlineSharedStructDefinitions(schema, "testConfig")
	setDefaultVals(schema, schema.Definitions["testConfig"], testConfig{
		Gui: testGui{Theme: testColors{Border: []string{"green"}}},
	})

	gui := getSubSchema(schema, schema.Definitions["testConfig"], "gui")
	theme := getSubSchema(schema, gui, "theme")
	darkTheme := getSubSchema(schema, gui, "darkTheme")
	otherTheme := getSubSchema(schema, schema.Definitions["testConfig"], "otherTheme")

	assert.Equal(t, []*jsonschema.Schema{darkTheme, otherTheme}, repeatedStructs)
	assert.NotContains(t, schema.Definitions, "testColors")

	assert.Equal(t, []string{"green"}, getSubSchema(schema, theme, "border").Default)
	assert.Nil(t, getSubSchema(schema, darkTheme, "border").Default)
	assert.Nil(t, getSubSchema(schema, otherTheme, "border").Default)
}

type testStyle struct {
	Bold bool `yaml:"bold"`
}

type testStyles struct {
	Header testStyle `yaml:"header"`
}

type testNestedConfig struct {
	Dark  testStyles `yaml:"dark"`
	Light testStyles `yaml:"light"`
}

func TestInlineNestedSharedStructDefinitions(t *testing.T) {
	r := &jsonschema.Reflector{FieldNameTag: "yaml"}
	// The order in which the definitions are visited is random
	for range 100 {
		schema := r.Reflect(&testNestedConfig{})
		inlineSharedStructDefinitions(schema, "testNestedConfig")
		assert.Equal(t, []string{"testNestedConfig"}, lo.Keys(schema.Definitions))
	}
}

func TestLanguagesMatchTranslations(t *testing.T) {
	translationSets, err := i18n.GetTranslationSets()
	assert.NoError(t, err)
	languages := append([]string{"auto"}, lo.Keys(translationSets)...)

	schema, _ := customReflect(&config.UserConfig{})
	gui := getSubSchema(schema, schema.Definitions["UserConfig"], "gui")
	language := getSubSchema(schema, gui, "language")

	assert.ElementsMatch(t, languages, language.Enum)
	for _, l := range languages {
		assert.Contains(t, language.Description, "'"+l+"'")
	}
}
