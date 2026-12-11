package app

import (
	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
)

// StartArgs is the struct that represents some things we want to do on program start
type StartArgs struct {
	// GitArg determines what context we open in
	GitArg GitArg
	// integration test (only relevant when invoking lazygit in the context of an integration test)
	IntegrationTest integrationTypes.IntegrationTest
	// FilterPath determines which path we're going to filter on so that we only see commits from that file.
	FilterPath string
	// ScreenMode determines the initial Screen Mode (normal, half or full) to use
	ScreenMode string
	// BlamePath and BlameLine name a line of a file whose origin to show: the
	// commit that last changed it, with the line selected in its diff.
	// BlamePath is absolute, and "" if there is no such line.
	BlamePath string
	BlameLine int
}

type GitArg string

const (
	GitArgNone   GitArg = ""
	GitArgStatus GitArg = "status"
	GitArgBranch GitArg = "branch"
	GitArgLog    GitArg = "log"
	GitArgStash  GitArg = "stash"
)

func NewStartArgs(
	filterPath string, gitArg GitArg, screenMode string, blamePath string, blameLine int,
	test integrationTypes.IntegrationTest,
) StartArgs {
	return StartArgs{
		FilterPath:      filterPath,
		GitArg:          gitArg,
		ScreenMode:      screenMode,
		BlamePath:       blamePath,
		BlameLine:       blameLine,
		IntegrationTest: test,
	}
}
