package git_commands

// ReftableHeadStub is the content of the HEAD file of a repo that keeps its refs
// in a reftable. The refs live in a binary table there, and the branch that the
// file names resolves nowhere, so that a reader of the file gets an error
// instead of a stale answer.
const ReftableHeadStub = "ref: refs/heads/.invalid"
