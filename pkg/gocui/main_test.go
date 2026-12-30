package gocui

import (
	"os"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/deadlocktest"
)

func TestMain(m *testing.M) {
	os.Exit(deadlocktest.Run(m))
}
