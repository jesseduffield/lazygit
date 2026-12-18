package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecorationsText(t *testing.T) {
	assert.Equal(t, "", DecorationsText(nil))
	assert.Equal(t, "(HEAD -> main, tag: v1.0, origin/main, refs/stash)", DecorationsText([]Decoration{
		{Kind: DecorationHead, Name: "HEAD", Branch: "main"},
		{Kind: DecorationTag, Name: "v1.0"},
		{Kind: DecorationRemoteBranch, Name: "origin/main"},
		{Kind: DecorationStash, Name: "refs/stash"},
	}))
	assert.Equal(t, "(HEAD, main)", DecorationsText([]Decoration{
		{Kind: DecorationHead, Name: "HEAD"},
		{Kind: DecorationLocalBranch, Name: "main"},
	}))
}
