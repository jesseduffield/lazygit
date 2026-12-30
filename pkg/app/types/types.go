package app

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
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
	// FilterLines is the range of lines of the file at FilterPath that the
	// commits are filtered by, as lines of the file in the working tree, or
	// nil if they are filtered by the whole file
	FilterLines *models.LineRange
	// ScreenMode determines the initial Screen Mode (normal, half or full) to use
	ScreenMode string
	// BlamePath and BlameLine name a line of a file whose origin to show: the
	// commit that last changed it, with the line selected in its diff.
	// BlamePath is absolute, and "" if there is no such line.
	BlamePath string
	BlameLine int
	// ListenPath is the absolute path of a Unix domain socket at which to
	// listen for requests from other lazygit processes, as the --listen option
	// asks, or "" if there is none
	ListenPath string
	// FocusStateFile is the file that lazygit writes the focus state of its
	// terminal to, for editor integrations, or empty if there is none
	FocusStateFile string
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
	filterPath string, filterLines *models.LineRange, gitArg GitArg, screenMode string, blamePath string,
	blameLine int, listenPath string, focusStateFile string, test integrationTypes.IntegrationTest,
) StartArgs {
	return StartArgs{
		FilterPath:      filterPath,
		FilterLines:     filterLines,
		GitArg:          gitArg,
		ScreenMode:      screenMode,
		BlamePath:       blamePath,
		BlameLine:       blameLine,
		ListenPath:      listenPath,
		FocusStateFile:  focusStateFile,
		IntegrationTest: test,
	}
}
