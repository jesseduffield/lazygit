package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnquoteGitPath(t *testing.T) {
	path, err := UnquoteGitPath("dir/file.txt")
	assert.NoError(t, err)
	assert.Equal(t, "dir/file.txt", path)

	path, err = UnquoteGitPath(`"dir/caf\303\251.txt"`)
	assert.NoError(t, err)
	assert.Equal(t, "dir/café.txt", path)

	path, err = UnquoteGitPath(`"a \"quoted\" name\tand a tab"`)
	assert.NoError(t, err)
	assert.Equal(t, "a \"quoted\" name\tand a tab", path)

	_, err = UnquoteGitPath(`"unterminated`)
	assert.Error(t, err)
}
