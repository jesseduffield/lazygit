package models

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// The hash of the empty tree object depends on the hash algorithm of the repo.
// Git knows this object even if the repo doesn't contain it.
const (
	emptyTreeHashSha1   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	emptyTreeHashSha256 = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"
)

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
	AuthorName    string // something like 'Jesse Duffield'
	AuthorEmail   string // something like 'jessedduffield@gmail.com'
	UnixTimestamp int64

	// Hashes of parent commits (will be multiple if it's a merge commit)
	parents []*string

	// The fields that most commits don't have; nil if the commit has none of
	// them. A repository can have millions of commits, so keeping these fields
	// out of Commit saves a lot of memory. A copy of a commit shares them with
	// the original, so they are never modified; the setters replace them.
	rare *rareCommitFields

	Status     CommitStatus
	Action     todo.TodoCommand
	Divergence Divergence // set to DivergenceNone unless we are showing the divergence view

	// In a log of all branches, whether the ref that the log is for (usually
	// HEAD) can't reach the commit. A rebase of the current branch can't
	// change such a commit.
	NotOnCurrentBranch bool
}

type rareCommitFields struct {
	tags        []string
	decorations []Decoration

	// When filtering by path, the paths that were changed in this commit; nil
	// when not filtering by path.
	filterPaths []string

	// When filtering by a range of lines, the ranges that git log -L shows the
	// changes of for this commit: where the lines are in the commit's version
	// of the file. The path of the file in the commit is the last of
	// filterPaths. nil for a merge commit, for which git log -L shows no
	// changes.
	lineRanges []LineRange

	actionFlag string // e.g. "-C" for fixup -C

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
	Decorations   []Decoration
	AuthorName    string
	AuthorEmail   string
	UnixTimestamp int64
	Divergence    Divergence
	Parents       []string
	PatchFile     string

	// See Commit.NotOnCurrentBranch
	NotOnCurrentBranch bool
}

func NewCommit(hashPool *utils.StringPool, opts NewCommitOpts) *Commit {
	var rare *rareCommitFields
	if len(opts.Tags) > 0 || len(opts.Decorations) > 0 || opts.ActionFlag != "" || opts.PatchFile != "" {
		rare = &rareCommitFields{
			tags:        opts.Tags,
			decorations: opts.Decorations,
			actionFlag:  opts.ActionFlag,
			patchFile:   opts.PatchFile,
		}
	}

	return &Commit{
		hash:          hashPool.Add(opts.Hash),
		Name:          opts.Name,
		Status:        opts.Status,
		Action:        opts.Action,
		AuthorName:    opts.AuthorName,
		AuthorEmail:   opts.AuthorEmail,
		UnixTimestamp: opts.UnixTimestamp,
		Divergence:    opts.Divergence,
		parents:       lo.Map(opts.Parents, func(s string, _ int) *string { return hashPool.Add(s) }),
		rare:          rare,

		NotOnCurrentBranch: opts.NotOnCurrentBranch,
	}
}

func (c *Commit) Tags() []string {
	if c.rare == nil {
		return nil
	}
	return c.rare.tags
}

func (c *Commit) Decorations() []Decoration {
	if c.rare == nil {
		return nil
	}
	return c.rare.decorations
}

// ExtraInfo returns the decorations of the commit as git log shows them, e.g.
// "(HEAD -> master, tag: v0.15.2)"
func (c *Commit) ExtraInfo() string {
	return DecorationsText(c.Decorations())
}

func (c *Commit) FilterPaths() []string {
	if c.rare == nil {
		return nil
	}
	return c.rare.filterPaths
}

func (c *Commit) LineRanges() []LineRange {
	if c.rare == nil {
		return nil
	}
	return c.rare.lineRanges
}

func (c *Commit) ActionFlag() string {
	if c.rare == nil {
		return ""
	}
	return c.rare.actionFlag
}

func (c *Commit) PatchFile() string {
	if c.rare == nil {
		return ""
	}
	return c.rare.patchFile
}

func (c *Commit) SetTags(tags []string) {
	c.updateRare(func(rare *rareCommitFields) { rare.tags = tags })
}

func (c *Commit) SetDecorations(decorations []Decoration) {
	c.updateRare(func(rare *rareCommitFields) { rare.decorations = decorations })
}

func (c *Commit) SetFilterPaths(filterPaths []string) {
	c.updateRare(func(rare *rareCommitFields) { rare.filterPaths = filterPaths })
}

func (c *Commit) SetLineRanges(lineRanges []LineRange) {
	c.updateRare(func(rare *rareCommitFields) { rare.lineRanges = lineRanges })
}

func (c *Commit) SetActionFlag(actionFlag string) {
	c.updateRare(func(rare *rareCommitFields) { rare.actionFlag = actionFlag })
}

// updateRare replaces the rare fields of the commit with a modified copy, so
// that copies of the commit keep theirs
func (c *Commit) updateRare(modify func(rare *rareCommitFields)) {
	var rare rareCommitFields
	if c.rare != nil {
		rare = *c.rare
	}
	modify(&rare)
	c.rare = &rare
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
		return emptyTreeHash(c.Hash())
	}
	return c.RefName() + "^"
}

// emptyTreeHash returns the hash of the empty tree object in the repo that has
// the given commit. The length of the commit's hash tells which hash algorithm
// the repo uses.
func emptyTreeHash(commitHash string) string {
	if len(commitHash) == len(emptyTreeHashSha256) {
		return emptyTreeHashSha256
	}
	return emptyTreeHashSha1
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

// IsPendingRevert reports whether this is a todo of a revert that is in
// progress, rather than the commit that it reverts. The revert applies the diff
// of that commit the other way round.
func (c *Commit) IsPendingRevert() bool {
	return c.Action == todo.Revert
}

func IsHeadCommit(commits []*Commit, index int) bool {
	return HeadCommitIdx(commits) == index
}

// HeadCommitIdx returns the index of the commit that the ref of the log points
// to (HEAD, usually), or -1 if it isn't among the commits. It is the first
// commit that is neither a rebase todo nor a commit of another branch, because
// git log lists the children of a commit before the commit.
func HeadCommitIdx(commits []*Commit) int {
	for index, commit := range commits {
		if !commit.IsTODO() && !commit.NotOnCurrentBranch {
			return index
		}
	}

	return -1
}
