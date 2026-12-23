package models

import (
	"strings"

	"github.com/samber/lo"
)

// The kind of ref that a decoration of a commit is
type DecorationKind int

const (
	DecorationHead DecorationKind = iota
	DecorationLocalBranch
	DecorationRemoteBranch
	DecorationTag
	DecorationStash
	// Any other ref, or what git log shows for a commit whose parents a
	// shallow clone doesn't have ("grafted")
	DecorationOther
)

// A decoration of a commit: a ref that points to the commit, as git log
// shows it next to the commit
type Decoration struct {
	Kind DecorationKind
	// The name that git log shows: a branch or a tag without its refs/heads/,
	// refs/remotes/ or refs/tags/ prefix, and other refs in full
	Name string
	// For HEAD: the branch that HEAD is on, if that branch points to the
	// commit too. git log shows the two together, as "HEAD -> main".
	Branch string
}

// Text returns the decoration as git log shows it
func (self Decoration) Text() string {
	switch self.Kind {
	case DecorationHead:
		if self.Branch != "" {
			return self.Name + " -> " + self.Branch
		}
		return self.Name
	case DecorationTag:
		return "tag: " + self.Name
	case DecorationLocalBranch, DecorationRemoteBranch, DecorationStash, DecorationOther:
		return self.Name
	}
	return self.Name
}

// DecorationsText returns the decorations of a commit as git log shows them,
// e.g. "(HEAD -> main, origin/main, tag: v1.0)", or "" if there are none
func DecorationsText(decorations []Decoration) string {
	if len(decorations) == 0 {
		return ""
	}

	return "(" + strings.Join(lo.Map(decorations, func(decoration Decoration, _ int) string {
		return decoration.Text()
	}), ", ") + ")"
}
