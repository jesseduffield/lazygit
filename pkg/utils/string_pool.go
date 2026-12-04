package utils

import (
	"strings"
	"sync"
)

// A simple string pool implementation that can help reduce memory usage for
// cases where the same string is used multiple times.
type StringPool struct {
	sync.Map
}

func (self *StringPool) Add(s string) *string {
	if poolEntry, ok := self.Load(s); ok {
		return poolEntry.(*string)
	}

	// If s is part of a longer string, such as a line of output from git,
	// keeping s in the pool would keep the whole string in memory
	s = strings.Clone(s)
	poolEntry, _ := self.LoadOrStore(s, &s)
	return poolEntry.(*string)
}
