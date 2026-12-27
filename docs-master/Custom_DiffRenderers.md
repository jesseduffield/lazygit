# Custom Diff Renderers

By default, lazygit shows diffs with [its own renderer](#the-builtin-renderer). If you want something that it doesn't offer, such as syntax highlighting, you can use a different renderer instead. There are four types of diff renderers that lazygit supports:

- **stdin filters**, e.g. [delta](#delta) and [diff-so-fancy](#diff-so-fancy). They take git's raw output as stdin and produce something nicer on stdout, and they are hooked up using git's GIT_PAGER mechanism. (These used to be called "custom pagers" in earlier lazygit versions.)
- **external diff programs**, e.g. difftastic; these are called using git's `--ext-diff` flag, and they take over diff generation from git completely rather than post-processing git's output.
- **git's raw output**, optionally using custom arguments, for example `--word-diff` if you are color blind. For `--color-words`, use [lazygit's own renderer](#showing-changed-words-within-a-line) instead.
- **lazygit's own diff renderer**; see [below](#the-builtin-renderer). It needs no additional program.

Diff renderers are configured with the `diffRenderers` array in the `git` section of lazygit's config file; it is an array because you can have multiple entries that you can cycle through with the `|` key. This can be useful if you usually prefer a particular diff renderer, but want to use a different one for certain kinds of diffs.

Fields that are shared by all renderer types:

- **type** The type of diff renderer; choices are `stdinFilter`, `extDiff`, `rawGit`, or `builtin`. `stdinFilter` is the default, because it's the most common one; so you can omit this if you use delta.
- **name** A name that is shown in the status bar toast when cycling renderers; defaults to the first word of the renderer command, but can be useful e.g. to distinguish "delta" from "delta side-by-side" if you have entries for both.

Fields only for `stdinFilter`:

- **command** The command line to use for `GIT_PAGER`.

- **colorArg** whether you want the `--color=always` arg in your `git diff` command. Some diff renderers want it set to `always`, others want it set to `never`. The default is `always`, since that's what most renderers need.

Fields only for `extDiff`:

- **command** The command line to use for the `diff.external` git config. If left empty, it uses the global value of git's `diff.external` config; this can be useful if you also want to use it for diffs on the command line, and it also has the advantage that you can configure it per file type in `.gitattributes`; see https://git-scm.com/docs/gitattributes#_defining_an_external_diff_driver.

Fields only for `rawGit`:

- **args** The additional arguments to use in the `git diff` or `git show` call (e.g. `--color-words`), as an array of strings.

Fields only for `builtin`:

- **lineNumbers** Whether to show line numbers next to the lines of the diff. The default is `false`.
- **diffType** How to lay out the diff; choices are `unified` (the default), [`colorWords`](#showing-changed-words-within-a-line), or [`sideBySide`](#showing-the-two-versions-side-by-side).

The `command` of a `stdinFilter` or `extDiff` renderer is a [Go template](https://pkg.go.dev/text/template) with these variables:

- `{{width}}`: the width of the view that the diff is rendered into.
- `{{colorScheme}}`: `dark` or `light`, depending on whether the terminal has a dark or a light background. Lazygit asks the terminal about this; if yours doesn't tell, set `gui.colorScheme`.
- `{{columnWidth}}` (only for `stdinFilter`): the width of one side of a side-by-side rendering, e.g. for `ydiff -p cat -s -w {{columnWidth}}`.
- `{{diffContext}}` (only for `extDiff`): lazygit's current diff context size, the value controlled by the `{`/`}` keybindings.

A variable can also be written with a leading dot, as in `{{.width}}`. The command can use template expressions too; for example, `delta --paging=never {{if gt .width 160}}--side-by-side{{end}}` shows the diff side by side only when there is room for it, or `delta --syntax-theme={{if eq .colorScheme "light"}}Github{{else}}Dracula{{end}}` picks a different syntax theme based on the background.

Here's an example for a multi-renderer setup:

```yaml
git:
  diffRenderers:
    - command: delta --{{colorScheme}} --paging=never
    - command: ydiff -p cat
      colorArg: never
    - type: extDiff
      command: difft --color=always --background={{colorScheme}} --context={{diffContext}}
    - type: rawGit
      args: [--word-diff]
      name: word-diff
    - type: rawGit # git's own diff
      name: raw
```

## The builtin renderer

```yaml
git:
  diffRenderers:
    - type: builtin
```

This is the default if you don't configure any diff renderers, so you only need to list it if you want to cycle between it and others.

To see line numbers next to the lines of the diff, set `lineNumbers: true`. If you don't need the line numbers all the time, add a second entry, so that you can switch them on and off with the `|` key:

```yaml
git:
  diffRenderers:
    - type: builtin
    - type: builtin
      lineNumbers: true
      name: line numbers
```

### Showing changed words within a line

With `diffType: colorWords`, a changed line is shown only once, with the deleted and the added words in it. This is useful for small changes in long lines, and for text whose line breaks have changed. It is probably not what you want for all diffs, so add it as a second entry that you can switch to with the `|` key:

```yaml
git:
  diffRenderers:
    - type: builtin
    - type: builtin
      diffType: colorWords
      name: color words
```

This is similar to git's `--color-words`, except that the diff keeps this layout when you focus it to stage changes, and that it also shows what changed within the text between two spaces, for example the name of a method in a chain of calls. As in git, changes that affect only whitespace, such as a different indentation, are not visible. Diffs of merge commits and of files with conflicts are shown like with `unified`.

### Showing the two versions side by side

With `diffType: sideBySide`, the old version of the file is on the left, and the new one on the right:

```yaml
git:
  diffRenderers:
    - type: builtin
    - type: builtin
      diffType: sideBySide
      name: side by side
```

A changed line is next to its old version, and staging the row stages both. To stage only one of the two, switch to the `unified` layout with the `|` key. All other deleted and added lines have rows of their own.

This needs a wide view, so you may want to press `+` to switch to a larger screen mode. Lines that are too long for their column are always wrapped, even if `gui.wrapLinesInDiffView` is off. Files that were added or deleted, merge commits, and files with conflicts are shown like with `unified`.

### Using git's own diff instead

If you prefer git's own diff, for example because you have customized its colors with git's `color.diff` config, use this:

```yaml
git:
  diffRenderers:
    - type: rawGit
```

## Delta:

```yaml
git:
  diffRenderers:
    - command: delta --{{colorScheme}} --paging=never
```

![](https://i.imgur.com/QJpQkF3.png)

`--{{colorScheme}}` passes `--dark` or `--light` to delta, so that it matches the background of your terminal.

A cool feature of delta is --hyperlinks, which renders clickable links for the line numbers in the left margin, and lazygit supports these. To use them, set the `command:` field to `delta --{{colorScheme}} --paging=never --line-numbers --hyperlinks --hyperlinks-file-link-format="lazygit-edit://{path}:{line}"`; this allows you to click on an underlined line number in the diff to jump right to that same line in your editor.

Note that delta's `--navigate` option doesn't work in lazygit, for technical reasons.

## Diff-so-fancy

```yaml
git:
  diffRenderers:
    - command: diff-so-fancy
```

![](https://i.imgur.com/rjH1TpT.png)

## ydiff

```yaml
git:
  diffRenderers:
    - colorArg: never
      command: ydiff -p cat
```

![](https://i.imgur.com/vaa8z0H.png)
