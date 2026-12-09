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
- Changes that aren't staged don't count. For a line that they change, lazygit shows the origin of the line of the index that it replaces. For a line that only the working tree or the index has, lazygit shows an error that the line hasn't been committed yet.
- In a large repo, the commit may be further down the list than lazygit has loaded yet. Lazygit then waits until the commit has loaded, and says in the diff pane which commit it waits for.
- Lazygit shows errors that it finds after it has started in a popup, for example if the file has fewer lines. It keeps running, so the user can go on using it.
- `--blame` can't be combined with `--filter`.

### Checking for support

Older versions of lazygit exit with an error if you pass `--blame`. To check whether the lazygit that you run supports it, look for `--blame` in the output of `lazygit --help`.

## Keeping error messages on screen

If your integration runs lazygit in a terminal that closes when lazygit exits, the user can't read the message of an error that lazygit exits with. For example, lazygit exits with an error if the file of `--blame` isn't in a git repository. To keep the terminal open, set the environment variable `LAZYGIT_PAUSE_ON_ERROR` to any value but an empty string for this lazygit. Before lazygit exits with an exit code other than 0, it then prints "Press any key to continue..." and waits for a key.

- This covers the errors that lazygit reports at startup, the errors that end the UI, and crashes of the UI.
- After the key, lazygit exits with the same exit code as without the variable.

Older versions of lazygit ignore the variable, so you can set it without checking which version you run.
