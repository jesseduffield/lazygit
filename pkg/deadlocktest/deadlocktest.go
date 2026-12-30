// Package deadlocktest helps the tests of packages that lock go-deadlock's
// mutexes
package deadlocktest

import (
	"flag"
	"testing"

	"github.com/sasha-s/go-deadlock"
)

// Run runs the tests and benchmarks of a package; call it from TestMain.
//
// Nothing turns off go-deadlock's checks in a test binary, so tests check the
// locking of go-deadlock's mutexes. The checks make each lock take a few
// hundred nanoseconds. This distorts what benchmarks measure, so Run turns the
// checks off if the -test.bench flag is given.
func Run(m *testing.M) int {
	flag.Parse()
	if flag.Lookup("test.bench").Value.String() != "" {
		deadlock.Opts.Disable = true
	}
	return m.Run()
}
