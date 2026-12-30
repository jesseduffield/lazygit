package utils

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
)

var (
	decoloriseCache = make(map[string]string)
	decoloriseMutex deadlock.RWMutex

	colorCodeRe = regexp.MustCompile(`\x1B\[([0-9]{1,3}(;[0-9]{1,3})*)?[mGK]`)
	linkRe      = regexp.MustCompile(`\x1B]8;[^;]*;(.*?)(\x1B.|\x07)`)
)

// Decolorise strips a string of color
func Decolorise(str string) string {
	decoloriseMutex.RLock()
	val, ok := decoloriseCache[str]
	decoloriseMutex.RUnlock()

	if ok {
		return val
	}

	ret := colorCodeRe.ReplaceAllString(str, "")
	ret = linkRe.ReplaceAllString(ret, "")

	decoloriseMutex.Lock()
	decoloriseCache[str] = ret
	decoloriseMutex.Unlock()

	return ret
}

func IsValidHexValue(v string) bool {
	if len(v) != 4 && len(v) != 7 {
		return false
	}

	if v[0] != '#' {
		return false
	}

	for _, char := range v[1:] {
		switch char {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f', 'A', 'B', 'C', 'D', 'E', 'F':
			continue
		default:
			return false
		}
	}

	return true
}

// MixHexColors mixes two colors given as #rrggbb. amount is how much of b to
// take: 0 gives a, 1 gives b.
func MixHexColors(a, b string, amount float64) string {
	channel := func(color string, i int) float64 {
		value, _ := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
		return float64(value)
	}

	result := "#"
	for i := range 3 {
		mixed := channel(a, i) + (channel(b, i)-channel(a, i))*amount
		result += fmt.Sprintf("%02x", int(math.Round(mixed)))
	}
	return result
}

func SetCustomColors(customColors map[string]string) map[string]*style.TextStyle {
	return lo.MapValues(customColors, func(c string, key string) *style.TextStyle {
		value := CustomColorStyle(c)
		return &value
	})
}

// CustomColorStyle returns the text style for a color that the user
// configured, either by the name of a terminal color or as a hex value.
func CustomColorStyle(c string) style.TextStyle {
	if s, ok := style.ColorMap[c]; ok {
		return s.Foreground
	}
	return style.New().SetFg(style.NewRGBColor(color.HEX(c, false)))
}
