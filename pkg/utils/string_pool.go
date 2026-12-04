package utils

import (
	"strings"

	"github.com/sasha-s/go-deadlock"
)

// A simple string pool implementation that can help reduce memory usage for
// cases where the same string is used multiple times.
//
// The zero value is an empty pool, and a pool can be used concurrently.
type StringPool struct {
	mutex   deadlock.Mutex
	entries map[string]*string
}

func (self *StringPool) Add(s string) *string {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	if poolEntry, ok := self.entries[s]; ok {
		return poolEntry
	}

	if self.entries == nil {
		self.entries = make(map[string]*string)
	}

	// If s is part of a longer string, such as a line of output from git,
	// keeping s in the pool would keep the whole string in memory
	s = strings.Clone(s)
	self.entries[s] = &s
	return &s
}
