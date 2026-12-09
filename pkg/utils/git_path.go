package utils

import (
	"strconv"
	"strings"
)

// UnquoteGitPath decodes a path that git C-quotes as a whole when it contains
// characters that git won't print raw. With core.quotePath enabled (the
// default), these include every non-ASCII byte, so `café` arrives as
// `"caf\303\251"`. The quoting is Go's string syntax, octal escapes included,
// so strconv decodes it for us. A path that isn't quoted is returned as it is.
func UnquoteGitPath(path string) (string, error) {
	if !strings.HasPrefix(path, `"`) {
		return path, nil
	}
	return strconv.Unquote(path)
}
