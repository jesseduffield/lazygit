package blame_from_command_line

import (
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// commonSetup makes three commits, and changes the file in the working tree
// without staging the changes: line 2 is modified, and a line is added after
// line 3, which moves the lines after it down by one
func commonSetup(shell *Shell) {
	shell.CreateFileAndAdd("dir/file.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
	shell.Commit("01")
	shell.UpdateFileAndAdd("dir/file.txt", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n")
	shell.Commit("02")
	shell.CreateFileAndAdd("other.txt", "other\n")
	shell.Commit("03")
	shell.UpdateFile("dir/file.txt", "1\ntwo //\n3\nnew\n4\nfive\n6\n7\n8\n9\n")
}
