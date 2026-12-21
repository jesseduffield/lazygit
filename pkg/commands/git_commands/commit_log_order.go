package git_commands

import (
	"cmp"
	"container/heap"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// The order in which git log outputs the commits of a log depends on nothing
// but their parents, the commits that git log starts at, and some of their
// dates. sortLikeGitLog puts commits into that order, the way git's
// sort_in_topological_order does, so that a log can change without git log
// having to output all of its commits again.

// startPoints returns the commits that the git log of a log of several refs
// for refName and otherRefs starts at, in the order in which git log gets them:
// the commit that refName points to, followed by those that the refs of
// otherRefs point to, each kind sorted by the names of the refs, and those that
// the refs that otherRefs names one by one point to (see refNames). For an
// annotated tag, it is the object that the tag points to. Older versions of git
// peel only one tag, though, so for a tag that points to another tag, it is
// that other tag then.
func (self *refTargets) startPoints(refName string, otherRefs OtherRefs) []string {
	names := slices.Sorted(maps.Keys(self.refs))
	result := []string{self.target(refName)}
	for _, kind := range otherRefs.kinds() {
		for _, name := range names {
			if strings.HasPrefix(name, kind.prefix) {
				result = append(result, self.refs[name])
			}
		}
	}
	for _, name := range self.refNames(otherRefs) {
		result = append(result, self.refs[name])
	}
	return result
}

// sortLikeGitLog returns commits, all commits of a log, in the order in which
// git log outputs them for the given git.log.order config, if it starts at
// startPoints. It returns false if it can't tell that order:
//   - For date-order, git log sorts the commits by their committer dates, which
//     we don't load.
//   - If a commit that no other commit has as its parent isn't among
//     startPoints, git log got to it through a tag that points to another tag.
//     Where git log puts it depends on its place among startPoints.
func (self *CommitLoader) sortLikeGitLog(commits []*models.Commit, order string, startPoints []string) ([]*models.Commit, bool, error) {
	if order != "topo-order" && order != "author-date-order" {
		return nil, false, nil
	}

	index := make(map[*string]int32, len(commits))
	for i, commit := range commits {
		index[commit.HashPtr()] = int32(i)
	}
	// For each commit, the number of its children among commits that aren't
	// in the result yet. git log outputs a commit only after its children.
	children := make([]int32, len(commits))
	for _, commit := range commits {
		for _, parent := range commit.ParentPtrs() {
			if i, ok := index[parent]; ok {
				children[i]++
			}
		}
	}

	tips, ok, err := self.orderTips(commits, children, startPoints)
	if err != nil || !ok {
		return nil, false, err
	}

	result := make([]*models.Commit, 0, len(commits))
	queue := newCommitQueue(order, commits, tips)
	for !queue.empty() {
		i := queue.pop()
		result = append(result, commits[i])
		for _, parent := range commits[i].ParentPtrs() {
			if j, ok := index[parent]; ok {
				children[j]--
				if children[j] == 0 {
					queue.push(j)
				}
			}
		}
	}
	return result, true, nil
}

// orderTips returns the indices of the commits that have no children, given
// how many children each of commits has, in the order in which git log starts
// with them. git log sorts its start points by their committer dates, the most
// recent first, and keeps the order in which it got them for equal dates.
// orderTips returns false if one of these commits isn't among startPoints.
func (self *CommitLoader) orderTips(commits []*models.Commit, children []int32, startPoints []string) ([]int32, bool, error) {
	positions := make(map[string]int, len(startPoints))
	for i, hash := range startPoints {
		if _, ok := positions[hash]; !ok {
			positions[hash] = i
		}
	}

	var tips []int32
	for i, commit := range commits {
		if children[i] == 0 {
			if _, ok := positions[commit.Hash()]; !ok {
				return nil, false, nil
			}
			tips = append(tips, int32(i))
		}
	}
	if len(tips) < 2 {
		return tips, true, nil
	}

	dates, err := self.getCommitterDates(lo.Map(tips, func(i int32, _ int) string { return commits[i].Hash() }))
	if err != nil {
		return nil, false, err
	}
	if lo.SomeBy(tips, func(i int32) bool {
		_, ok := dates[commits[i].Hash()]
		return !ok
	}) {
		return nil, false, nil
	}
	slices.SortFunc(tips, func(a, b int32) int {
		return cmp.Or(
			cmp.Compare(dates[commits[b].Hash()], dates[commits[a].Hash()]),
			cmp.Compare(positions[commits[a].Hash()], positions[commits[b].Hash()]),
		)
	})
	return tips, true, nil
}

// getCommitterDates returns the committer dates of the given commits, as Unix
// timestamps
func (self *CommitLoader) getCommitterDates(hashes []string) (map[string]int64, error) {
	output, err := self.cmd.New(
		NewGitCmd("log").Arg("--no-walk=unsorted", "--stdin", "--format=%H %ct", "--no-show-signature").ToArgv(),
	).SetStdin(strings.Join(hashes, "\n")).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}

	result := make(map[string]int64, len(hashes))
	for _, line := range utils.SplitLines(output) {
		hash, date, found := strings.Cut(line, " ")
		if !found {
			continue
		}
		if timestamp, err := strconv.ParseInt(date, 10, 64); err == nil {
			result[hash] = timestamp
		}
	}
	return result, nil
}

// commitQueue holds the indices of the commits that git log can output next,
// because it has output all of their children
type commitQueue interface {
	push(index int32)
	pop() int32
	empty() bool
}

// newCommitQueue returns a queue that holds tips, in the order in which git
// log starts with them
func newCommitQueue(order string, commits []*models.Commit, tips []int32) commitQueue {
	if order == "author-date-order" {
		queue := &authorDateQueue{commits: commits}
		for _, tip := range tips {
			queue.push(tip)
		}
		return queue
	}

	stack := &commitStack{}
	// The first one comes out first
	for _, tip := range slices.Backward(tips) {
		stack.push(tip)
	}
	return stack
}

// commitStack is the queue for topo-order. git log outputs the commit that
// it got last, so that it follows a line of history for as long as it can.
type commitStack []int32

func (self *commitStack) push(index int32) {
	*self = append(*self, index)
}

func (self *commitStack) pop() int32 {
	index := (*self)[len(*self)-1]
	*self = (*self)[:len(*self)-1]
	return index
}

func (self *commitStack) empty() bool {
	return len(*self) == 0
}

// authorDateQueue is the queue for author-date-order. git log outputs the
// commit with the most recent author date, and of those, the one that it got
// first.
type authorDateQueue struct {
	commits []*models.Commit
	heap    authorDateHeap
	// The number of commits that the queue got so far
	count int
}

func (self *authorDateQueue) push(index int32) {
	heap.Push(&self.heap, authorDateEntry{
		index:     index,
		timestamp: self.commits[index].UnixTimestamp,
		count:     self.count,
	})
	self.count++
}

func (self *authorDateQueue) pop() int32 {
	return heap.Pop(&self.heap).(authorDateEntry).index
}

func (self *authorDateQueue) empty() bool {
	return len(self.heap) == 0
}

type authorDateEntry struct {
	index     int32
	timestamp int64
	// The number of commits that the queue got before this one
	count int
}

// authorDateHeap implements heap.Interface for authorDateQueue
type authorDateHeap []authorDateEntry

func (self authorDateHeap) Len() int {
	return len(self)
}

func (self authorDateHeap) Less(i, j int) bool {
	return cmp.Or(
		cmp.Compare(self[j].timestamp, self[i].timestamp),
		cmp.Compare(self[i].count, self[j].count),
	) < 0
}

func (self authorDateHeap) Swap(i, j int) {
	self[i], self[j] = self[j], self[i]
}

func (self *authorDateHeap) Push(entry any) {
	*self = append(*self, entry.(authorDateEntry))
}

func (self *authorDateHeap) Pop() any {
	entry := (*self)[len(*self)-1]
	*self = (*self)[:len(*self)-1]
	return entry
}
