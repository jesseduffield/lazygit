package models

// LineRange is a range of lines of a file, counted from 1, with both ends
// included
type LineRange struct {
	Start int
	End   int
}
