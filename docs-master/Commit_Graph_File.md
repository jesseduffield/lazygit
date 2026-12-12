# The commit-graph file

A commit-graph is a file in the `.git` directory in which git stores the parents
of all commits in a form that it can read quickly. It holds nothing that isn't
in the commits themselves. So writing one doesn't change your repository, and
git works without it, only more slowly.

## Why it makes lazygit faster

By default, lazygit shows the commits in topological order: every commit appears
above its parents. Without a commit-graph, git has to read the whole history
before it can output the first commit in this order. In a large repository, this
takes seconds, and lazygit waits for it every time it loads the commits. In the
Linux kernel repository, with more than a million commits, loading the first 300
commits takes 5 seconds without a commit-graph and 30 milliseconds with one.

## Why a repository may not have one

A fresh clone has no commit-graph. Git writes one on its own later:

- Git 2.54 and later write one during the automatic maintenance that runs after
  commands such as `git fetch` and `git commit`.
- Older versions write one only when `git gc` runs. Git runs it automatically
  once enough new objects have accumulated. In a repository that you mostly
  fetch into, this can take a long time.

## What lazygit does

With git older than 2.54, if git takes longer than a second to output the first
300 commits, the history has more commits than that, and the repository has no
commit-graph, lazygit offers to write one with this command:

```
git commit-graph write --reachable
```

In a large repository, this takes a while, but you only need to do it once.

Lazygit asks at most once per session for each repository. If you choose
"Don't ask again for this repository", it stops asking for that repository. You
can still write a commit-graph yourself with the command above.

If you set `core.commitGraph` to false, lazygit doesn't offer to write one,
because git doesn't read the file then.

With git 2.54 and later, lazygit doesn't offer it, because git writes the file
on its own after the next fetch or commit. Lazygit fetches in the background by
default, so this usually happens soon after you open the repository. If you
turned off git's automatic maintenance, for example by setting
`maintenance.auto` to false, write the commit-graph yourself with the command
above.

## Keeping it up to date

Git 2.54 and later update the commit-graph during their automatic maintenance,
so you don't need to do anything to keep it up to date.

Older versions update it only when `git gc` runs. Commits that were added after
the last update aren't in the file, so git has to read them the slow way. This
costs little at first, but if `git gc` rarely runs, loading the commits
gradually gets slower again. To prevent this, set `fetch.writeCommitGraph` to
true; git then adds the new commits to the file after every fetch. Add
`--global` to do this in all your repositories:

```
git config fetch.writeCommitGraph true
```

Alternatively, run `git maintenance start` in the repository. It sets up
maintenance that runs in the background every hour and also updates the
commit-graph. See [git-maintenance](https://git-scm.com/docs/git-maintenance)
for what else it does.
