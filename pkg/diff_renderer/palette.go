package diff_renderer

import (
	"fmt"
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// style is the colors and the attributes of some text. Both parts are parameters of an
// escape sequence, and they are empty for normal text.
type style struct {
	// The color of the text, and attributes such as bold
	text string
	// The background color, or the reverse attribute
	background string
}

func (self style) with(other style) style {
	return style{
		text:       joinParameters(self.text, other.text),
		background: joinParameters(self.background, other.background),
	}
}

func (self style) isEmpty() bool {
	return self == style{}
}

// escapeSequence returns the escape sequence that turns the style on
func (self style) escapeSequence() string {
	return "\x1b[" + joinParameters(self.text, self.background) + "m"
}

func joinParameters(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + ";" + b
}

var (
	bold = style{text: "1"}
	dim  = style{text: "2"}
)

// changeStyles are the styles of the deleted lines or of the added ones
type changeStyles struct {
	normal style
	// for the words that changed in a line that changed only in part
	emphasized style
	// for lines that were moved from here or to here. If these are backgrounds, they are
	// less saturated, so that moved lines stand out less than other changes.
	moved            style
	movedAlternative style
}

type palette struct {
	deleted, added  changeStyles
	whitespaceError style
	// for text that matters less than the diff itself
	faint style
	// for the name of a file, for what else there is to say about it, and for the rule
	// after that
	fileHeader, fileHeaderNote, fileHeaderRule style
	// for the position of a hunk, and for the function that it is in
	hunkHeader, hunkHeaderNote style
	// for the bars that split the diff of a conflict into sections
	conflictHeader, conflictHeaderNote style
	conflictEnd                        style

	// Whether to show + and - signs in front of the lines. This is needed if deleted and
	// added lines have no background, because blank ones would look unchanged otherwise.
	showSigns bool
}

// newPalette returns the colors that go with the terminal's background.
// backgroundColor is given as #rrggbb, or empty if we don't know it. colorCount is
// the number of colors that the terminal can show. coloredText says whether to show
// changes with colored text instead of colored backgrounds.
func newPalette(lightBackground bool, backgroundColor string, colorCount int, coloredText bool) palette {
	var result palette
	var changedWords style
	switch {
	case colorCount >= 1<<24:
		if len(backgroundColor) != 7 || !utils.IsValidHexValue(backgroundColor) {
			backgroundColor = lo.Ternary(lightBackground, "#ffffff", "#000000")
		}
		result = rgbPalette(lightBackground, backgroundColor)
		changedWords = rgbBackground(lo.Ternary(lightBackground,
			utils.MixHexColors(backgroundColor, "#000000", 0.08),
			utils.MixHexColors(backgroundColor, "#ffffff", 0.12)))
	case colorCount >= 256:
		result = palette256(lightBackground)
		changedWords = background256(lo.Ternary(lightBackground, 254, 236))
	default:
		return basicPalette()
	}

	if coloredText {
		result.deleted, result.added = coloredTextStyles(changedWords)
		result.showSigns = true
	}
	return result
}

// withCustomColors returns the palette with the colors that the user has configured in
// place of its own ones
func (self palette) withCustomColors(colors config.DiffColorsConfig) palette {
	set := func(s *style, custom config.StyleConfig) {
		if len(custom.Fg) > 0 {
			s.text = theme.GetTextStyle(custom.Fg, false).Code()
		}
		if custom.Bg != "" {
			s.background = theme.GetTextStyle([]string{custom.Bg}, true).Code()
		}
	}

	set(&self.deleted.normal, colors.DeletedLine)
	set(&self.deleted.emphasized, colors.DeletedWords)
	set(&self.deleted.moved, colors.MovedFrom)
	set(&self.deleted.movedAlternative, colors.MovedFromAlternative)
	set(&self.added.normal, colors.AddedLine)
	set(&self.added.emphasized, colors.AddedWords)
	set(&self.added.moved, colors.MovedTo)
	set(&self.added.movedAlternative, colors.MovedToAlternative)
	set(&self.whitespaceError, colors.WhitespaceError)
	set(&self.conflictHeader, colors.ConflictHeader)
	set(&self.conflictHeaderNote, colors.ConflictHeaderNote)
	set(&self.conflictEnd, colors.ConflictEnd)
	set(&self.fileHeader, colors.FileHeader)
	set(&self.fileHeaderNote, colors.FileHeaderNote)
	set(&self.fileHeaderRule, colors.FileHeaderRule)
	set(&self.hunkHeader, colors.HunkHeader)
	set(&self.hunkHeaderNote, colors.HunkHeaderNote)
	set(&self.faint, colors.Faint)
	return self
}

// rgbPalette derives all colors from the background color. This way they keep the
// same distance from it however dark or light it is, and they take on its tint.
func rgbPalette(lightBackground bool, backgroundColor string) palette {
	bg := func(color string, amount float64) style {
		return rgbBackground(utils.MixHexColors(backgroundColor, color, amount))
	}
	fg := func(color string, amount float64) style {
		return style{text: "38;2;" + rgbParameters(utils.MixHexColors(backgroundColor, color, amount))}
	}

	if lightBackground {
		note := fg("#000000", 0.55)
		return palette{
			deleted: changeStyles{
				normal:           bg("#ff0000", 0.27),
				emphasized:       bg("#ff0000", 0.45),
				moved:            bg("#ff40a0", 0.14),
				movedAlternative: bg("#ff8000", 0.2),
			},
			added: changeStyles{
				normal:           bg("#00ff00", 0.27),
				emphasized:       bg("#00f000", 0.7),
				moved:            bg("#00d0a0", 0.16),
				movedAlternative: bg("#a0d000", 0.25),
			},
			whitespaceError:    bg("#ff0000", 0.8),
			faint:              note,
			fileHeader:         fg("#806000", 0.9).with(bold),
			fileHeaderNote:     note,
			fileHeaderRule:     fg("#d0a800", 0.9),
			hunkHeader:         fg("#0050c0", 0.9).with(bold),
			hunkHeaderNote:     fg("#0050c0", 0.9),
			conflictHeader:     bg("#ffb000", 0.35).with(bold),
			conflictHeaderNote: bg("#ffb000", 0.35),
			conflictEnd:        fg("#ffb000", 0.8),
		}
	}

	note := fg("#ffffff", 0.55)
	return palette{
		deleted: changeStyles{
			normal:           bg("#800000", 0.75),
			emphasized:       bg("#d01818", 0.8),
			moved:            bg("#a03050", 0.35),
			movedAlternative: bg("#a05020", 0.4),
		},
		added: changeStyles{
			normal:           bg("#005000", 0.75),
			emphasized:       bg("#128812", 0.8),
			moved:            bg("#208880", 0.3),
			movedAlternative: bg("#909040", 0.3),
		},
		whitespaceError:    bg("#ff0000", 0.9),
		faint:              note,
		fileHeader:         fg("#ffe040", 0.95).with(bold),
		fileHeaderNote:     note,
		fileHeaderRule:     fg("#ffe040", 0.95),
		hunkHeader:         fg("#60a8ff", 0.9).with(bold),
		hunkHeaderNote:     fg("#60a8ff", 0.9),
		conflictHeader:     bg("#ffb000", 0.3).with(bold),
		conflictHeaderNote: bg("#ffb000", 0.3),
		conflictEnd:        fg("#ffb000", 0.7),
	}
}

func rgbBackground(color string) style {
	return style{background: "48;2;" + rgbParameters(color)}
}

func rgbParameters(color string) string {
	rgb, _ := strconv.ParseUint(color[1:], 16, 32)
	return fmt.Sprintf("%d;%d;%d", rgb>>16&0xff, rgb>>8&0xff, rgb&0xff)
}

// palette256 uses the colors of the 256-color palette that come closest to the
// ones of rgbPalette for a black or a white background.
func palette256(lightBackground bool) palette {
	bg := background256
	fg := func(color int) style { return style{text: fmt.Sprintf("38;5;%d", color)} }

	if lightBackground {
		return palette{
			deleted:            changeStyles{normal: bg(217), emphasized: bg(210), moved: bg(224), movedAlternative: bg(223)},
			added:              changeStyles{normal: bg(157), emphasized: bg(83), moved: bg(194), movedAlternative: bg(193)},
			whitespaceError:    bg(196),
			faint:              fg(243),
			fileHeader:         fg(94).with(bold),
			fileHeaderNote:     fg(243),
			fileHeaderRule:     fg(178),
			hunkHeader:         fg(25).with(bold),
			hunkHeaderNote:     fg(25),
			conflictHeader:     bg(223).with(bold),
			conflictHeaderNote: bg(223),
			conflictEnd:        fg(214),
		}
	}
	// There are no shades of red and green between the background and the ones of the
	// other changes, so moved lines get a gray background with colored text on it.
	return palette{
		deleted:            changeStyles{normal: bg(52), emphasized: bg(124), moved: bg(236).with(fg(168)), movedAlternative: bg(236).with(fg(173))},
		added:              changeStyles{normal: bg(22), emphasized: bg(28), moved: bg(236).with(fg(71)), movedAlternative: bg(236).with(fg(143))},
		whitespaceError:    bg(196),
		faint:              fg(245),
		fileHeader:         fg(221).with(bold),
		fileHeaderNote:     fg(245),
		fileHeaderRule:     fg(221),
		hunkHeader:         fg(75).with(bold),
		hunkHeaderNote:     fg(75),
		conflictHeader:     bg(58).with(bold),
		conflictHeaderNote: bg(58),
		conflictEnd:        fg(136),
	}
}

func background256(color int) style {
	return style{background: fmt.Sprintf("48;5;%d", color)}
}

var (
	red     = style{text: "31"}
	green   = style{text: "32"}
	yellow  = style{text: "33"}
	blue    = style{text: "34"}
	magenta = style{text: "35"}
	cyan    = style{text: "36"}
	reverse = style{background: "7"}
)

// basicPalette is for terminals with only 8 or 16 colors. None of these work as a
// background for a whole line, so the text itself gets the colors of the diff.
func basicPalette() palette {
	deleted, added := coloredTextStyles(reverse)
	return palette{
		deleted:            deleted,
		added:              added,
		whitespaceError:    red.with(reverse),
		faint:              dim,
		fileHeader:         yellow.with(bold),
		fileHeaderNote:     dim,
		fileHeaderRule:     yellow,
		hunkHeader:         cyan.with(bold),
		hunkHeaderNote:     cyan,
		conflictHeader:     yellow.with(reverse),
		conflictHeaderNote: yellow.with(reverse),
		conflictEnd:        yellow,
		showSigns:          true,
	}
}

// coloredTextStyles shows changes with the same colors as git's own diffs. changedWords is
// added to them for the words that changed in a line.
func coloredTextStyles(changedWords style) (deleted, added changeStyles) {
	deleted = changeStyles{
		normal:           red,
		emphasized:       red.with(changedWords),
		moved:            magenta.with(bold),
		movedAlternative: blue.with(bold),
	}
	added = changeStyles{
		normal:           green,
		emphasized:       green.with(changedWords),
		moved:            cyan.with(bold),
		movedAlternative: yellow.with(bold),
	}
	return deleted, added
}
