# Editor Integrations

This page is for developers of editor and IDE integrations that run lazygit.

## Adding config files

An integration often needs some config of its own. For example, it sets `os.editPreset` or the `os.edit` commands, so that lazygit opens files in the editor that it runs in. Don't pass the user's config file together with your own to `--use-config-file` for this. That replaces any `LG_CONFIG_FILE` that the user has set, and your file ends up before the repo-specific config files, so these can override it. Instead, add your files with these args or env vars:

- `--base-config-file` or `LG_BASE_CONFIG_FILE`
- `--override-config-file` or `LG_OVERRIDE_CONFIG_FILE`

Like `--use-config-file`, they take a comma-separated list of paths.

Lazygit loads the config files in this order, and each file overrides the settings of the files before it:

1. the base config files
2. the user's global config file, or the files given with `--use-config-file` or `LG_CONFIG_FILE`
3. the `.lazygit.yml` files in the parent directories of the repo, outermost first
4. `<repo>/.git/lazygit.yml`
5. the override config files

Put defaults that suit the editor into a base config file, for example `gui.nerdFontsVersion`. Users can still change them in their own config.

Put settings that the integration needs in order to work into an override config file, for example the edit commands. Not even a repo-specific config file can change them. Settings for which the user's config is likely to have the wrong value belong there too. For example, many users copy the whole default config, and this sets `gui.commitGraphStyle` to `auto`. So if your integration knows that the editor's terminal can draw the detailed commit graph, set `gui.commitGraphStyle: detailed` in an override config file. Users can't change such settings in their lazygit config, so consider offering a setting of your integration for them.

### Combining with other integrations

The args don't replace the files in the env vars; they add their files to the end of the list. If you set the env vars yourself, add your files to the end of the existing list too. This way, an editor can set the env vars for all its terminals, and still pass more files to a lazygit that it starts itself. If another editor runs in one of these terminals, for example nvim in VS Code's terminal, lazygit loads the files of both, and the files of the inner editor win.

### Details

- Relative paths are relative to the directory that lazygit was started in.
- Lazygit exits with an error if one of the files doesn't exist.
- When its terminal gets the focus, lazygit reads the config files again if they have changed. So you can rewrite your files while lazygit is running, for example after the user switched to another color theme in the editor.
- The edit config command in the status panel only offers the user's own config files, not the base and override config files.

### Checking for support

Older versions of lazygit exit with an error if you pass these args, and they ignore the env vars. To check whether the lazygit that you run supports them, look for `--base-config-file` and `--override-config-file` in the output of `lazygit --help`. Note that lazygit prints the help text to stderr.

## Showing where a line came from

An editor can offer a command that shows the commit that last changed the line at the cursor. For this, run lazygit with `--blame=<path>:<line>` (or `-b`) in a terminal of the editor. Lazygit then selects that commit in the commits panel, focuses its diff, and selects the line there. The user sees the whole change and the commits around it.

- The path is absolute, or relative to the directory that lazygit is started in. Lines are numbered from 1.
- Lazygit opens the repo that the file is in, so your integration doesn't need to find it. If you pass `--path`, `--work-tree` or `--git-dir`, lazygit opens that repo instead, and shows an error if the file isn't in it. If the file isn't in any repo, lazygit prints an error and exits.
- Pass the number of the line in the file on disk. If the user has unsaved changes in the editor, the line at the cursor may have another number there.
- Changes that aren't staged don't count. For a line that they change, lazygit shows the origin of the line of the index that it replaces: the most similar one of the lines that the change replaces. If none of them is similar enough, lazygit shows the commit that changed one of them most recently. For a line that only the working tree or the index has, lazygit shows an error that the line hasn't been committed yet.
- In a large repo, the commit may be further down the list than lazygit has loaded yet. Lazygit then waits until the commit has loaded, and says in the diff pane which commit it waits for.
- Lazygit shows errors that it finds after it has started in a popup, for example if the file has fewer lines. It keeps running, so the user can go on using it.
- `--blame` can't be combined with `--filter`.

### Checking for support

Older versions of lazygit exit with an error if you pass `--blame`. To check whether the lazygit that you run supports it, look for `--blame` in the output of `lazygit --help`.

## Showing the history of lines

An editor can offer a command that shows the history of the selected lines, as `git log -L` does. For this, run lazygit with `--filter=<path> --line-range=<start>,<end>` in a terminal of the editor. Lazygit then shows only the commits that changed these lines, and the diff pane shows only the changes of the lines in each commit.

- Pass the numbers of the first and the last line in the file on disk, counted from 1. Lazygit maps them to the lines that they are in HEAD, through the staged and the unstaged changes of the file. If none of the lines are committed yet, lazygit shows an error and filters by the whole file.
- Lazygit maps the lines only once. If HEAD moves later, for example because the user makes a commit, lazygit uses the same line numbers in the new HEAD, so they may stand for other lines there.
- `--line-range` needs `--filter`, and the path of `--filter` has to be a file that exists in the working tree.
- The reflog, the stash and the commits of a branch in the sub-commits panel are filtered by the whole file. While the commits are filtered by lines, lazygit doesn't show the whole git graph.
- Lazygit itself has no command to filter by lines; only the arg does that.

### Checking for support

Older versions of lazygit exit with an error if you pass `--line-range`. To check whether the lazygit that you run supports it, look for `--line-range` in the output of `lazygit --help`.

## Sending requests to a running lazygit

An integration may offer commands that start lazygit with an arg, for example `--blame=<path>:<line>` to show the commit that last changed the line at the cursor, or `--filter=<path>` to show the history of a file. If lazygit runs in the editor's terminal already, quitting it and starting a new one loses what the user was doing in it, such as a commit message that they were typing. The new lazygit also has to load the commits again. Instead, your integration can send the request to the lazygit that is running:

- Start lazygit with `--listen=<socket>`. It then listens for requests at a Unix domain socket at that path. This works on Windows too.
- To send a request, run `lazygit --server=<socket>` together with `--blame` or `--filter`. This doesn't start the UI. It sends the request to the lazygit that listens at the socket, waits until that lazygit accepts or rejects it, and exits.

`--server` supports every arg that it makes sense for. Currently these are `--blame`, and `--filter` with or without `--line-range`.

### Exit codes

`lazygit --server` exits with:

- 0 if the listening lazygit accepted the request.
- 3 if no lazygit listens at the socket, for example because the user quit it. Start a new lazygit with `--listen=<socket>` and the same `--blame` or `--filter` arg then.
- 1 if the listening lazygit rejected the request, or didn't take it within 5 seconds. Lazygit rejects a request while a popup is open, such as the commit message panel with a message that the user is typing, or a menu that waits for an answer. It also rejects it while an operation is in progress, and while it runs another program in its terminal, such as an editor. `lazygit --server` prints the reason on stderr, so show it to the user. It also exits with 1 if its args are invalid.

So your integration doesn't need to keep track of whether lazygit is still running. Send the request with `--server` first, and start a new lazygit if that exits with 3.

`lazygit --server` never waits for a key before it exits, even if `LAZYGIT_PAUSE_ON_ERROR` is set (see [Keeping error messages on screen](#keeping-error-messages-on-screen)).

### What lazygit does with a request

The listening lazygit does what the arg does at startup. It also turns off the modes that would keep it from showing the result in the same way:

- For `--blame`, it turns off filtering and diffing mode, and switches to the screen mode of the `gui.screenMode` config. The commit may not be in the filtered list, and in diffing mode the diff pane shows a diff against another commit.
- For `--filter`, it replaces a filter by an author, and turns off diffing mode. It focuses the commits panel and switches to the half screen mode, as `--filter` does at startup. With `--line-range`, it maps the lines to HEAD as it does at startup. Without it, it filters by the whole file, also if it was filtering by lines of the file before.

If the path is in another repo than the one that lazygit has open, lazygit switches to that repo first. If that repo is a submodule of the current one, directly or through other submodules, escape goes back to the current repo, as after entering the submodule from the submodules panel.

Lazygit answers once it has started on the request, so `lazygit --server` may exit before the result is shown. If an error happens after that, for example because the line isn't committed yet, lazygit shows it in a popup, as it does for `--blame` at startup.

The request doesn't bring lazygit's terminal to the front. Your integration has to show the terminal itself.

### Details

- Relative paths are relative to the directory that the lazygit process with the arg was started in. This holds for `--blame` and `--filter` with `--server` too: they are relative to the directory of `lazygit --server`, not to that of the listening lazygit.
- Use a separate socket path for each lazygit. If another lazygit listens at the path already, lazygit exits with an error at startup. The same happens if it can't create the socket, for example because its directory doesn't exist or the path is too long. Operating systems limit the path of a Unix domain socket to about 100 bytes.
- Lazygit removes the socket when it quits, also if SIGHUP or SIGTERM terminate it, for example because its terminal closes. If a lazygit didn't quit cleanly and left its socket behind, the next lazygit that listens at the path replaces it.

### Checking for support

Older versions of lazygit exit with an error if you pass `--listen` or `--server`. To check whether the lazygit that you run supports them, look for `--server` in the output of `lazygit --help`. If it is there, `--server` supports both `--blame` and `--filter`. If `--line-range` is there too, `--server` supports it as well.

## Keeping error messages on screen

If your integration runs lazygit in a terminal that closes when lazygit exits, the user can't read the message of an error that lazygit exits with. For example, lazygit exits with an error if the file of `--blame` isn't in a git repository. To keep the terminal open, set the environment variable `LAZYGIT_PAUSE_ON_ERROR` to any value but an empty string for this lazygit. Before lazygit exits with an exit code other than 0, it then prints "Press any key to continue..." and waits for a key.

- This covers the errors that lazygit reports at startup, the errors that end the UI, and crashes of the UI.
- After the key, lazygit exits with the same exit code as without the variable.

Older versions of lazygit ignore the variable, so you can set it without checking which version you run.

## Finding out whether lazygit has the focus

An integration may need to know whether lazygit's terminal has the focus. For example, a key that toggles lazygit can hide lazygit if it has the focus, and focus it if it is visible but the focus is in another part of the editor's window. Some editors, such as VS Code, don't tell their extensions which part of the window has the focus. Lazygit knows it from the focus reports of its terminal.

To find out, set the environment variable `LAZYGIT_FOCUS_STATE_FILE` to the path of a file for this lazygit. Lazygit then writes `focused` or `unfocused` to the file, at startup and whenever its terminal gains or loses the focus. Read the file whenever you need to know, for example when the user presses the key.

- The file has no newline at the end. Lazygit replaces the file in one step, so you never read a half-written file.
- Use a separate path for each lazygit, in a directory that exists. Lazygit doesn't create the directory, and it doesn't remove the file when it quits.
- Relative paths are relative to the directory that lazygit was started in.
- If the terminal doesn't send focus reports, the file says `focused` all the time.
- While lazygit runs another program in its terminal, such as an editor, the file keeps the state from before. The same holds while lazygit waits for a key after an error (see [Keeping error messages on screen](#keeping-error-messages-on-screen)).
- Lazygit removes the variable from its environment, so that the programs that it runs don't inherit it. Otherwise, a lazygit that the user starts in lazygit's terminal, for example from a shell, would write to the same file.

### Checking for support

Older versions of lazygit ignore the variable and never create the file. So if the file doesn't exist, the lazygit that you run doesn't support it, or hasn't started yet. In both cases, behave as you would without the file.
