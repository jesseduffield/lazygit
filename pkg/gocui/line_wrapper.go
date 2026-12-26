package gocui

// LineWrapper decides where to break a line that is too long for a view. It gets the
// characters of the line one by one, and splits the line into segments that are at most as
// wide as the given number of columns. It breaks the line at a space or after a hyphen if
// it can.
//
// The positions of the characters can be indices of any kind, for example into a slice of
// cells or into the bytes of a string, as long as the character after a space or a hyphen
// is at the next index.
type LineWrapper struct {
	columns int
	// How far the segments after the first one are indented
	indent int

	onBreak func(end int, next int)

	// The width of the current segment so far, including its indentation
	width int
	// The position of the last space or hyphen in the current segment, or -1
	breakIndex int
	// Whether it is a hyphen. Unlike a space, a hyphen stays at the end of its segment.
	breakIsHyphen bool
	// The width of the current segment up to there, including the space or the hyphen
	widthUpToBreak int
}

// NewLineWrapper returns a LineWrapper that calls onBreak for every break, with the position
// where a segment ends and the one where the next segment starts. These differ if the line is
// broken at a space, which is left out.
func NewLineWrapper(columns int, indent int, onBreak func(end int, next int)) *LineWrapper {
	return &LineWrapper{columns: columns, indent: indent, onBreak: onBreak, breakIndex: -1}
}

// Add takes the next character of the line, and breaks the line if the current segment has no
// room for it.
func (self *LineWrapper) Add(index int, chr string, width int) {
	self.width += width
	if self.width <= self.columns {
		// The text to the left of the indent stays together with what follows it
		if (chr == " " || chr == "-") && self.width > self.indent {
			self.breakIndex = index
			self.breakIsHyphen = chr == "-"
			self.widthUpToBreak = self.width
		}
		return
	}

	breakIndex := self.breakIndex
	self.breakIndex = -1

	if chr == " " {
		// If a segment ends in a space, we leave it out. This means that there is no way to
		// distinguish between a clean break and one within a word, but it is worth it.
		self.onBreak(index, index+1)
		self.width = self.indent
		return
	}

	if chr != "-" && breakIndex != -1 {
		end := breakIndex
		if self.breakIsHyphen {
			end++
		}
		self.onBreak(end, breakIndex+1)
		self.width = self.indent + self.width - self.widthUpToBreak
		// If the segment started with the space or the hyphen, breaking there gains only one
		// column. This may not be enough for a wide character.
		if self.width <= self.columns {
			return
		}
	}

	// Break the line within a word, or before a hyphen
	self.onBreak(index, index)
	self.width = self.indent + width
}
