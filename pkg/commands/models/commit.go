package models

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Special commit hash for empty tree object
const EmptyTreeCommitHash = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

type CommitStatus uint8

const (
	StatusNone CommitStatus = iota
	StatusUnpushed
	StatusPushed
	StatusMerged
	StatusRebasing
	StatusCherryPickingOrReverting
	StatusApplyingPatch
	StatusConflicted
	StatusReflog
)

const (
	// Conveniently for us, the todo package starts the enum at 1, and given
	// that it doesn't have a "none" value, we're setting ours to 0
	ActionNone todo.TodoCommand = 0
)

type Divergence uint8

// For a divergence log (left/right comparison of two refs) this is set to
// either DivergenceLeft or DivergenceRight for each commit; for normal
// commit views it is always DivergenceNone.
const (
	DivergenceNone Divergence = iota
	DivergenceLeft
	DivergenceRight
)

// Commit : A git commit
type Commit struct {
	hash          *string
	Name          string
	tags          []string
	extraInfo     string // something like 'HEAD -> master, tag: v0.15.2'
	AuthorName    string // something like 'Jesse Duffield'
	AuthorEmail   string // something like 'jessedduffield@gmail.com'
	UnixTimestamp int64

	// Hashes of parent commits (will be multiple if it's a merge commit)
	parents []*string

	// When filtering by path, this contains the paths that were changed in this
	// commit; nil when not filtering by path.
	filterPaths []string

	Status     CommitStatus
	Action     todo.TodoCommand
	actionFlag string     // e.g. "-C" for fixup -C
	Divergence Divergence // set to DivergenceNone unless we are showing the divergence view

	// For a patch that "git am" hasn't applied yet, the file that contains
	// it; empty for all other commits.
	patchFile string
}

type NewCommitOpts struct {
	Hash          string
	Name          string
	Status        CommitStatus
	Action        todo.TodoCommand
	ActionFlag    string
	Tags          []string
	ExtraInfo     string
	AuthorName    string
	AuthorEmail   string
	UnixTimestamp int64
	Divergence    Divergence
	Parents       []string
	PatchFile     string
}

func NewCommit(hashPool *utils.StringPool, opts NewCommitOpts) *Commit {
	return &Commit{
		hash:          hashPool.Add(opts.Hash),
		Name:          opts.Name,
		Status:        opts.Status,
		Action:        opts.Action,
		actionFlag:    opts.ActionFlag,
		tags:          opts.Tags,
		extraInfo:     opts.ExtraInfo,
		AuthorName:    opts.AuthorName,
		AuthorEmail:   opts.AuthorEmail,
		UnixTimestamp: opts.UnixTimestamp,
		Divergence:    opts.Divergence,
		patchFile:     opts.PatchFile,
		parents:       lo.Map(opts.Parents, func(s string, _ int) *string { return hashPool.Add(s) }),
	}
}

func (c *Commit) Tags() []string {
	return c.tags
}

func (c *Commit) ExtraInfo() string {
	return c.extraInfo
}

func (c *Commit) FilterPaths() []string {
	return c.filterPaths
}

func (c *Commit) ActionFlag() string {
	return c.actionFlag
}

func (c *Commit) PatchFile() string {
	return c.patchFile
}

func (c *Commit) SetTags(tags []string) {
	c.tags = tags
}

func (c *Commit) SetExtraInfo(extraInfo string) {
	c.extraInfo = extraInfo
}

func (c *Commit) SetFilterPaths(filterPaths []string) {
	c.filterPaths = filterPaths
}

func (c *Commit) SetActionFlag(actionFlag string) {
	c.actionFlag = actionFlag
}

func (c *Commit) Hash() string {
	return *c.hash
}

func (c *Commit) HashPtr() *string {
	return c.hash
}

func (c *Commit) ShortHash() string {
	return utils.ShortHash(c.Hash())
}

func (c *Commit) FullRefName() string {
	return c.Hash()
}

func (c *Commit) RefName() string {
	return c.Hash()
}

func (c *Commit) ShortRefName() string {
	return c.Hash()[:7]
}

func (c *Commit) ParentRefName() string {
	if c.IsFirstCommit() {
		return EmptyTreeCommitHash
	}
	return c.RefName() + "^"
}

func (c *Commit) Parents() []string {
	return lo.Map(c.parents, func(s *string, _ int) string { return *s })
}

func (c *Commit) ParentPtrs() []*string {
	return c.parents
}

func (c *Commit) IsFirstCommit() bool {
	return len(c.parents) == 0
}

func (c *Commit) ID() string {
	return c.RefName()
}

func (c *Commit) Description() string {
	return CommitDescription(c.Hash(), c.Name)
}

// CommitDescription returns the short hash and the subject of a commit, e.g.
// "6f71c57 Fix the thing".
func CommitDescription(hash string, subject string) string {
	return fmt.Sprintf("%s %s", hash[:min(7, len(hash))], subject)
}

func (c *Commit) IsMerge() bool {
	return len(c.parents) > 1
}

// returns true if this commit is not actually in the git log but instead
// is from a TODO file for an interactive rebase.
func (c *Commit) IsTODO() bool {
	return c.Action != ActionNone
}

func IsHeadCommit(commits []*Commit, index int) bool {
	return !commits[index].IsTODO() && (index == 0 || commits[index-1].IsTODO())
}

func HeadCommitIdx(commits []*Commit) int {
	for index, commit := range commits {
		if !commit.IsTODO() {
			return index
		}
	}

	return -1
}
