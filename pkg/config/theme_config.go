package config

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// ThemeForBackground returns gui.theme with the overrides for a dark or a light
// background applied, and with the defaults for that background in the fields
// that neither of them sets. backgroundColor is the terminal's background color
// as #rrggbb, or empty if we don't know it.
func (c *GuiConfig) ThemeForBackground(lightBackground bool, backgroundColor string) ThemeConfig {
	override := lo.Ternary(lightBackground, c.LightTheme, c.DarkTheme)
	return mergeFields(override, c.Theme, themeDefaults(lightBackground, backgroundColor))
}

// themeDefaults returns the defaults of the theme fields whose default depends
// on the terminal's background. GetDefaultConfig leaves these fields empty in
// gui.theme, so that a value there comes from the user, and wins over these.
//
// Most of them are derived from the background color, so that they keep the
// same distance from it however dark or light it is. If we don't know the
// background color, we assume black or white.
func themeDefaults(lightBackground bool, backgroundColor string) ThemeConfig {
	if len(backgroundColor) != 7 || !utils.IsValidHexValue(backgroundColor) {
		backgroundColor = lo.Ternary(lightBackground, "#ffffff", "#000000")
	}

	if lightBackground {
		return ThemeConfig{
			// The colors of a light palette are dark enough to read as text on
			// the background, so none of them works as a background for text.
			// Some blue mixed into the background keeps the colored text on the
			// selected line as readable as elsewhere.
			SelectedLineBgColor:             []string{utils.MixHexColors(backgroundColor, "#0064ff", 0.25)},
			InactiveViewSelectedLineBgColor: []string{utils.MixHexColors(backgroundColor, "#000000", 0.15)},
		}
	}

	return ThemeConfig{
		// Dark palettes make their blue dark enough to work as a background for
		// text. Unlike a color derived from a dark background, it doesn't turn
		// into black on terminals with only 8 colors.
		SelectedLineBgColor:             []string{"blue"},
		InactiveViewSelectedLineBgColor: []string{utils.MixHexColors(backgroundColor, "#ffffff", 0.3)},
	}
}

// mergeFields takes each field from the first of the themes that sets it. For
// maps and color patterns it merges the entries instead, and an entry of an
// earlier theme wins over one with the same key in a later theme. T is
// ThemeConfig, or the type of a struct in it.
func mergeFields[T any](themes ...T) T {
	var result T
	resultValue := reflect.ValueOf(&result).Elem()
	for i := range resultValue.NumField() {
		values := lo.Map(themes, func(theme T, _ int) any {
			return reflect.ValueOf(theme).Field(i).Interface()
		})
		resultValue.Field(i).Set(reflect.ValueOf(mergeThemeField(values)))
	}
	return result
}

func mergeThemeField(values []any) any {
	switch values[0].(type) {
	case []string:
		return lo.FindOrElse(lo.Map(values, func(v any, _ int) []string { return v.([]string) }), nil,
			func(v []string) bool { return len(v) > 0 })
	case map[string]string:
		merged := map[string]string{}
		for _, v := range slices.Backward(values) {
			maps.Copy(merged, v.(map[string]string))
		}
		return merged
	case ColorPatterns:
		return lo.Reduce(values, func(merged ColorPatterns, v any, _ int) ColorPatterns {
			return merged.over(v.(ColorPatterns))
		}, nil)
	case string:
		return lo.CoalesceOrEmpty(ofType[string](values)...)
	case DiffColorsConfig:
		return mergeFields(ofType[DiffColorsConfig](values)...)
	case StyleConfig:
		return mergeFields(ofType[StyleConfig](values)...)
	default:
		panic(fmt.Sprintf("don't know how to merge a theme field of type %T", values[0]))
	}
}

func ofType[T any](values []any) []T {
	return lo.Map(values, func(v any, _ int) T { return v.(T) })
}
