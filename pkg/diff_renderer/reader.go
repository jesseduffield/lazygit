// Package diff_renderer renders git's diffs in the style of a graphical git client:
// with colored backgrounds instead of + and - signs, with the changed words of a
// line emphasized, and with headers that leave out git's technical details.
package diff_renderer

import (
	"bufio"
	"bytes"
	"io"

	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// Layout is how the lines of a diff are arranged
type Layout int

const (
	// Every line has a row of its own, the deleted lines of a change before the added ones
	UnifiedLayout Layout = iota
	// Changed lines are shown only once, with the deleted and the added words in them,
	// like git's --color-words does
	ColorWordsLayout
	// The old version of the file is on the left, and the new one on the right
	SideBySideLayout
)

// Options are what a rendering depends on besides the diff
type Options struct {
	// The width to render at, in columns
	Width int
	// Whether the view wraps lines that are longer than that
	WrapLines bool
	// The distance between tab stops, in columns
	TabWidth int
	// Whether to show line numbers next to the lines of the diff
	LineNumbers bool
	Layout      Layout
	// Whether the terminal has a light background
	LightBackground bool
	// The terminal's background color as #rrggbb, or empty if we don't know it
	BackgroundColor string
	// The number of colors that the terminal can show
	Colors int
	Tr     *i18n.TranslationSet
}

// Reader reads a diff from the output of a git command, and returns the rendered
// version of it. The command has to be run with --color=always and with GitConfigs.
//
// It reads no more of the output than it needs, so that a long diff can be shown
// before git is done with it.
type Reader struct {
	source   *bufio.Reader
	renderer *renderer
	output   bytes.Buffer
	err      error
}

func NewReader(source io.Reader, options Options) *Reader {
	reader := &Reader{source: bufio.NewReader(source)}
	reader.renderer = newRenderer(&reader.output, options)
	return reader
}

func (self *Reader) Read(p []byte) (int, error) {
	for self.output.Len() == 0 {
		if self.err != nil {
			return 0, self.err
		}

		line, err := self.source.ReadBytes('\n')
		if len(line) > 0 {
			self.renderer.addLine(string(bytes.TrimSuffix(line, []byte("\n"))))
		}
		if err != nil {
			self.err = err
			self.renderer.finish()
		}
	}
	return self.output.Read(p)
}
