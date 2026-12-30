package terminfo

type stack []any

func (s *stack) push(v any) {
	*s = append(*s, v)
}

func (s *stack) pop() any {
	if len(*s) == 0 {
		return nil
	}
	v := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return v
}

// popInt pops a number. ncurses keeps a number in a C int, so one that does not
// fit in 32 bits wraps. A string counts as 0.
func (s *stack) popInt() int {
	switch v := s.pop().(type) {
	case int:
		return int(int32(v)) //nolint:gosec // ncurses wraps in the same way
	case int32:
		return int(v)
	case byte:
		return int(v)
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

// popUint pops a number for %o, %x and %X, which have no sign.
func (s *stack) popUint() uint32 {
	return uint32(s.popInt()) //nolint:gosec // C reads the same bits without a sign
}

// popBool pops a number, and determines if it is not 0.
func (s *stack) popBool() bool {
	return s.popInt() != 0
}

// popByte pops a number for %c. ncurses writes 0 as 0x80, because a zero byte
// ends a string in C.
func (s *stack) popByte() byte {
	if b := byte(s.popInt()); b != 0 { //nolint:gosec // %c writes the low byte
		return b
	}
	return 0x80
}

func (s *stack) popString() string {
	if a, ok := s.pop().(string); ok {
		return a
	}
	return ""
}

func (s *stack) reset() {
	*s = (*s)[:0]
}
