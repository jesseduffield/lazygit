package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithRefsChanged(t *testing.T) {
	refs := []string{"refs/heads/b", "refs/tags/v1"}

	assert.Equal(t,
		[]string{"refs/heads/a", "refs/heads/b", "refs/remotes/origin/b"},
		withRefsChanged(refs, []string{"refs/remotes/origin/b", "refs/heads/a", "refs/heads/b"}, []string{"refs/tags/v1"}))
	assert.Equal(t, []string{"refs/heads/b", "refs/tags/v1"}, refs, "it doesn't modify refs")

	// As in a state.yml that was edited by hand
	assert.Equal(t,
		[]string{"refs/heads/a", "refs/heads/b"},
		withRefsChanged([]string{"refs/heads/b", "refs/heads/a", "refs/heads/b"}, nil, nil))
}
