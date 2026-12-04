# Separate lists for staged and unstaged files — design notes

**Status:** design / exploration. **Parked** pending the fold-staging project
(see "Relationship to the fold-staging project" below). Not yet implemented.
**Branch:** `separate-lists-for-staged-and-unstaged`

This is a living design doc. It captures decisions made so far and the questions
still open, so we can iterate on the design (and later the implementation) across
sessions. It is expected to be deleted before the feature lands.

## Motivation

Today the Files panel shows a single list of modified files regardless of their
state. Each file carries a colored two-character status (`M `, `MM`, ` M`) to
show whether its changes are staged, unstaged, or both. Selecting a file with
both staged and unstaged changes (or a directory that contains both) splits the
main view into an "Unstaged changes" half and a "Staged changes" half.

We want to explore showing **two separate sections** instead — one for unstaged
files and one for staged files — within the single Files panel. A partially
staged file appears in *both* sections.

Benefits:

- More familiar to newcomers: most other git clients (git gui, etc.) present
  staged and unstaged separately.
- The main view no longer needs to split on selection, which saves screen space.

The feature must be **optional** (config-gated); existing users may prefer the
current split-view behavior, and the split-view machinery has to stay regardless
(the custom patch-building view still uses it).

## Relationship to the fold-staging project

There is a large, separate prototyping effort on the
`fold-staging-functionality-into-main-view` branch (checked out in the `scratch`
worktree) that merges the staging / patch-building functionality into the main
view and **removes the `Staging` / `StagingSecondary` views**, so that `space`
acts in place in the main view. Its timeline to production is currently unclear.

**Decision (this session): park separate-lists until fold-staging has landed,
then build it on top.** Rationale:

- The two projects overlap far less than it first appears. Separate-lists splits
  into two layers:
  - a **list layer** — the composite two-tree view model, section headers,
    navigation, range-clamping, single-status-letter rendering, and
    direction-aware whole-file `space` / `a`. This is the novel work and is
    largely independent of how the main / staging view behaves.
  - a **staging-interaction layer** — entering line staging, `tab`-to-counterpart,
    last-hunk-exits, and the staging-context structure (open question below).
    Every part of this is defined in terms of `Staging` / `StagingSecondary`.
- All of separate-lists' heavy-conflict, throwaway-risk surface lives in the
  staging-interaction layer — which is exactly what fold-staging rewrites. So it
  makes no sense to build that layer now against an architecture on its way out.
- fold-staging is foundational and further along, so separate-lists rebases onto
  it. We will not run both in flight touching `renderWorkingTreeDiff`
  simultaneously.

Consequences for this doc:

- The **staging-interaction sections are provisional** and will likely be
  reframed (probably simplified) once there is no `Staging` /
  `StagingSecondary`. They are marked as such below.
- The **list layer survives largely unchanged** and is the recommended entry
  point when we resume: a first scope could be list-layer-only (two sections,
  no-split-on-*browse*, direction-aware whole-file `space` / `a`, range clamp,
  status letter) with the richer staging interaction deferred.
- This doc is also useful **input to fold-staging**: whoever designs the
  in-place-staging world should keep a two-section files panel + section-aware
  in-place staging in mind, so the eventual combination is clean rather than
  bolted on.

## Goals / non-goals

**Goals**

- One Files panel, two sections (`─── Unstaged changes`,
  `─── Staged changes`) with always-visible headers, following the precedent
  of the divergence view (`─── Remote` / `─── Local`) and the
  rebase-todos view (`─── Pending rebase todos` / `─── Commits`).
- A partially staged file appears in both sections.
- `space` and `a` become direction-aware (stage in the unstaged section, unstage
  in the staged section).
- Range selection cannot span the two sections.
- Config option to turn the whole feature on/off. Default off to start.

**Non-goals (for now)**

- A keybinding to jump between the two sections from the list itself. Users
  arrow-down or click to cross the boundary. May be added later. (But see the
  open question about unstaging a partially staged file.)
- A separate third section for untracked files. We keep untracked files in the
  unstaged section.

## UI overview

Single panel, two always-visible section headers. Each row shows a **single**
status character relevant to its section (not the current two-character `XY`
form, which becomes redundant/misleading once the section already tells you the
side).

```
─── Unstaged changes
   M cmd/main.go
   ? newfile.txt
     src/
   M   foo.go
─── Staged changes
   M cmd/main.go        (same file, its staged half)
   A added.go
```

- Headers are always shown even when a section is empty (matching the decision
  taken for the divergence and rebase-todos views). This wastes a line or two in
  the common case where one section is empty, but keeps the layout stable.
- Colors: the current scheme (green = staged, yellow = both) needs revisiting,
  since "both" is no longer expressed on a single row. Likely: a single status
  letter per row, colored per side. It may still be valuable to distinguish, by
  color, a row whose file has changes *only* in this section from one whose file
  *also* has changes in the other section — worth trying out. Easy to tweak once
  we can see it.

## Architecture

### Model: one concatenated list (Option A)

We keep a single list context with a single cursor. The navigable model is the
concatenation `[unstaged rows] ++ [staged rows]`, so its length is
`unstagedVisibleCount + stagedVisibleCount`. A partially staged file therefore
occupies two distinct rows — one in each section.

This differs from the divergence / rebase-todos precedent in an important way:
those partition their items into **disjoint** sections (a commit is local or
remote, a todo or a real commit — never both), so the header mechanism only has
to insert non-selectable divider rows into one underlying list. Here the *same*
file must appear in both sections, so:

- the model holds the same `*models.File` twice (once per section), and
- **the selection must carry section identity** — every action depends on which
  side the selected row is on.

We build **two trees** from the same `c.Model().Files`, one filtered to unstaged
files and one to staged files. The existing `FileTreeDisplayFilter`
(`DisplayUnstaged` / `DisplayStaged`, see `pkg/gui/filetree/file_tree.go`)
already does this filtering and already scopes directory-node aggregation to the
filtered set, so a directory that has both staged and unstaged children shows in
both sections with correctly-scoped contents.

A composite view model presents the two trees as one navigable list: `Len()` is
the sum, `Get(i)` dispatches to the correct sub-tree, and the selection resolves
to (node, section). The section can also be derived from the cursor index versus
the boundary (start of the staged rows).

> Note: the two trees are independent, so the same directory can be collapsed in
> one section and expanded in the other, and single-child compression
> (`Compress()`) is computed per tree. This is acceptable.

We rejected **Option B** (two independent view models joined by a cursor that
spans both). It would make cross-section selection impossible by construction,
but there is no precedent for one cursor spanning two view models, and it
diverges from how every other list in the app works.

### Section headers

Reuse the existing `NonModelItem` mechanism (`pkg/gui/context/list_renderer.go`)
and the `getNonModelItems` callback, exactly like `local_commits_context.go` and
`sub_commits_context.go`. Two headers: one at index 0 (unstaged) and one at the
boundary (start of staged rows). Consecutive headers (when a section is empty)
are already supported — see `list_renderer_test.go`.

Reuse the existing header strings where possible: the split-view titles today are
`UnstagedChanges` / `StagedChanges` in `pkg/i18n/english.go`.

### Range selection constrained to a section

There is no section-aware clamping today: `ListCursor.clampValue`
(`pkg/gui/context/traits/list_cursor.go`) only clamps to `[0, len-1]`, and the
divergence / rebase views currently *do* allow range selection across their
dividers. So this is net-new behavior. With Option A, clamp the range extension
at the section boundary — most likely in `HandleRangeSelectChange`
(`pkg/gui/controllers/list_controller.go`) or via a context-provided boundary.

### Config option

A new `gui.` boolean. Off = today's behavior (single list, split main view on
selection). On = two sections. Both code paths coexist; the split-view code is
not removed (it is also required by the custom patch-building view).

## Behavior specification

### Navigation and selection

- Arrow keys move through the concatenated list, skipping header rows (handled by
  the existing view/model index mapping).
- Range selection is clamped to a single section (see above).
- Cursor relocation after a refresh must keep the selection **within the same
  section**. `FileTreeViewModel.SetTree` relocates the cursor by path today;
  with the same path potentially present in both sections, path-only relocation
  is ambiguous and must be made section-aware.

### `space` — stage / unstage (direction-aware)

- In the unstaged section: stage (`git add`) the selected file(s)/hunks. The file
  leaves the unstaged section (and appears/updates in the staged section).
- In the staged section: unstage (`git reset`).

### `a` — stage-all / unstage-all (direction-aware)

- In the unstaged section: stage everything unstaged.
- In the staged section: unstage everything staged.

### Status letter

Show a single status character per row, relevant to the section, replacing the
two-character `XY` display for this mode. Revisit `formatFileStatus`
(`pkg/gui/presentation/files.go`) and the color scheme.

> **Provisional (pending fold-staging).** The three subsections below — `enter`,
> `tab`-to-counterpart, and last-hunk-exit — are the staging-interaction layer.
> They are defined in terms of `Staging` / `StagingSecondary`, which the
> fold-staging project removes, so they will likely be reframed (probably
> simplified) once that lands. See "Relationship to the fold-staging project".

### `enter` — line-by-line staging (single view, no split)

Entering staging does **not** split the main view in this mode.

- From an unstaged-section file: enter line staging showing only the *unstaged*
  hunks. `space` there stages hunks.
- From a staged-section file: enter line staging showing only the *staged* hunks.
  `space` there unstages hunks.

### `tab` inside line staging — jump to the counterpart

While in line staging, `tab` switches to the counterpart half if one exists
(i.e. the file has changes on the other side). Concretely:

1. It moves the underlying **Files panel selection** to the counterpart entry in
   the other section.
2. The staging view switches to show the counterpart's hunks (staged ⇄
   unstaged). The main view is not split; it simply shows the other side.
3. If you then press `esc`, you exit staging into the section you tabbed *to*
   (e.g. you started in unstaged, staged a hunk, tabbed, and now land on the
   staged-section entry). This is acceptable.

This is essentially today's `TogglePanel` (Staging ⇄ StagingSecondary) plus the
new requirement that it relocate the Files panel selection, because the two
halves are now two separate list entries rather than two panes of one file.

`tab` is only meaningful when a counterpart exists (the file has both staged and
unstaged changes). Otherwise it does nothing / is disabled.

### Staging the last hunk — exit, don't auto-tab

Today, when you stage the last hunk in the staging panel (it becomes empty), the
view switches to the other split half, as if you had pressed `tab`. In this mode
we don't want that. Instead:

- Staging the last unstaged hunk should **exit staging**, returning to the Files
  panel in the **unstaged section** with the next stageable file selected (your
  original file is gone from the unstaged section because it is now fully staged).
- Symmetrically, unstaging the last staged hunk should exit into the **staged
  section** with the next file selected.

## Interactions with existing features

### Existing staged/unstaged/all status filter

There is already a per-panel filter menu (`files_controller.go`, around the
`setStatusFiltering` calls) with radio buttons for staged-only / unstaged-only /
all, driven by `SetStatusFilter` on the Files view model.

**Decision:** let the features coexist without special handling. If a user
filters to unstaged-only while in sections mode, the staged section is simply
empty. This is a minor UI oddity, not a technical problem. (The two trees in
sections mode need their own filtering regardless, independent of this
user-facing filter's state.)

### Conflicted auto-filter

During a merge, the panel is auto-filtered to `DisplayConflicted`
(`refresh_helper.go`), and reset to `DisplayAll` afterward. Conflicted files
(`UU`, `AA`, …) are unstaged-only (their staged status char is `U`, so
`HasStagedChanges` is false), so they naturally land in the unstaged section.

**Decision (tentative):** leave this behavior unchanged. During a conflict the
`─── Unstaged changes` section shows the conflicted files and
`─── Staged changes` is empty. Acceptable. We *could* consider hiding the
section headers while the `DisplayConflicted` filter is active — see open
questions.

Update: since this document was written, the filter behavior has changed.
Conflicted files that had their conflicts resolved stay visible now (in the
staged section), so that the user can inspect the resulting diff after conflict
resolution. If further changes to a conflicted file are made, e.g. to fix the
build, the file will appear in both sections while the auto-filter is active. We
need to pay attention that all common workflows around this work well.

### Split view retained

The split main view is kept for config-off users and remains required by the
custom patch-building view. This feature does not remove it.

## Open questions

1. **`d` (discard) semantics per section.** Today `d` on a file shows a menu
   ("discard all changes" / "discard unstaged changes"); `d` on a hunk in the
   staged panel unstages it. In sections mode:
   - Unstaged section, file: naturally "discard unstaged changes" — likely a
     confirmation rather than a menu, since there's only one meaning.
   - Staged section, file: unclear. Unstage (mirroring staged-hunk discard)?
     That may not be useful. Discard the staged changes destructively? Needs a
     decision.
   - **Discard-everything flow must not regress.** Today you can press `<` to
     select the root node, then `d` `enter` to discard all staged *and* unstaged
     changes at once (a frequently used shortcut). With two section roots this
     becomes awkward. We need a way to keep "discard the entire working tree" a
     quick, single action.

2. **Unstaging a partially staged file from the list.** Losing the old
   double-`space` trick is a mild regression: the concrete case is staging a few
   hunks, escaping to the Files panel, then deciding to unstage the whole file.
   Reaching the staged-section entry to `space` it is cumbersome. Options:
   - A dedicated "navigate to counterpart" keybinding usable from the list.
     (`tab` can't serve this in the Files panel — there it switches main panels.)
     Worth it only if counterpart navigation has value beyond this one case.
   - An explicit "unstage" keybinding that works in place, e.g. `alt+space`
     (should be available in modern-enough terminals).
   - Leaning toward `alt+space` for explicit unstage unless counterpart
     navigation earns its keep independently. Needs more thought.

3. **Hide headers under the conflicted auto-filter?** When `DisplayConflicted`
   is active during a merge, the staged section is always empty; we could
   suppress the headers for that case. Minor.

   Update: no longer a question. Section headers stay visible during
   auto-filtering, since non-conflicted files can also show in the staged
   section now. We might decide to hide them when filtering for staged or
   unstaged files using the `ctrl+b` filter, since the panel's upper-right
   corner shows "(only staged)"/"(only unstaged)" in that case; but I don't find
   this important.

4. **Staging-context structure (implementation).** *Provisional — likely moot
   after fold-staging.* With no split on entry, line staging shows a single half
   in the main view and `tab` swaps halves. It may be cleaner to drive this from
   one staging context with a direction flag than to reuse the two-context
   (Staging / StagingSecondary) split machinery in a non-split way. To be
   settled during implementation — but fold-staging removes these contexts
   entirely, so this question probably dissolves.

## Implementation approach

**Parked until fold-staging lands.** When we resume, build on top of fold-staging
and start with the list layer (phases 1–3, 5), which survives that project
largely unchanged; the staging-interaction phase (4) gets reframed against the
post-fold-staging world. Given the entangled unknowns (the composite view model,
section-aware selection / cursor relocation), still prototype the hard mechanisms
first on a throwaway basis before committing to the production structure. Rough
phasing to refine later:

1. Composite two-tree view model + always-visible headers + navigation (no
   actions yet). *(list layer)*
2. Section-aware `space` / `a` and status-letter rendering. *(list layer)*
3. Range-selection clamping at the section boundary. *(list layer)*
4. Line-staging entry, `tab`-to-counterpart, and last-hunk exit behavior.
   *(staging-interaction layer — reframe against fold-staging)*
5. Cursor relocation within section after refresh. *(list layer)*
6. `d` / unstage-in-place, once those open questions are settled.
7. Config gating and docs (`docs-master/`), plus integration tests for the
   on-mode (existing tests stay valid in the default off-mode).

## Appendix: key code references

Verified during the initial exploration (paths relative to repo root).

- File model & status derivation: `pkg/commands/models/file.go`
  (`File`, `SetStatusFields`, `deriveStatusFields`). Untracked `??` →
  `HasUnstagedChanges = true`, so untracked files fall in the unstaged section.
- Tree filtering: `pkg/gui/filetree/file_tree.go`
  (`FileTreeDisplayFilter`, `getFilesForDisplay`, `SetStatusFilter`).
- Tree building & directory aggregation: `pkg/gui/filetree/build_tree.go`,
  `pkg/gui/filetree/node.go` (`SomeFile`), `pkg/gui/filetree/file_node.go`.
- View model & cursor relocation: `pkg/gui/filetree/file_tree_view_model.go`
  (`SetTree`, `GetSelected`, `GetSelectedItems`).
- Files context: `pkg/gui/context/working_tree_context.go`.
- Rendering: `pkg/gui/presentation/files.go`
  (`RenderFileTree`, `getFileLine`, `formatFileStatus`).
- Files controller (staging, filter menu, main-view render):
  `pkg/gui/controllers/files_controller.go`
  (`press`/`toggleStaged`, optimistic `stageStatusMap`/`unstageStatusMap`,
  `renderWorkingTreeDiff`, `EnterFile`, `setStatusFiltering`).
- Section headers: `pkg/gui/context/list_renderer.go`
  (`NonModelItem`, `prepareConversionArrays`, `ViewIndexToModelIndex`,
  `ModelIndexToViewIndex`), used by `pkg/gui/context/local_commits_context.go`
  and `pkg/gui/context/sub_commits_context.go`.
- Range selection: `pkg/gui/context/traits/list_cursor.go`
  (`rangeSelectMode`, `ExpandNonStickyRange`, `GetSelectionRange`, `clampValue`),
  `pkg/gui/controllers/list_controller.go` (`HandleRangeSelectChange`).
- Split main view: `pkg/gui/controllers/files_controller.go`
  (`renderWorkingTreeDiff`, `split := ...`), `pkg/gui/main_panels.go`
  (`splitMainPanel`), `GuiRepoState.SplitMainPanel`.
- Staging contexts & tab: `pkg/gui/context/setup.go`
  (`Staging`, `StagingSecondary`), `pkg/gui/controllers/staging_controller.go`
  (`TogglePanel`), `pkg/gui/controllers/helpers/staging_helper.go`
  (`RefreshStagingPanel`).
- Conflicted auto-filter: `pkg/gui/controllers/helpers/refresh_helper.go`.

## Prototype findings

From building the throwaway prototype on `separate-lists-prototype`
(config `gui.showStagedFilesSeparately`). Findings from daily use go below
these.

- **Composite model.** `SectionedFileTree` holds two `FileTree`s behind the
  existing `IFileTree` interface, each with a section predicate on top of the
  user's filters, and `FileNode` carries a `Section`. With the option off, the
  second tree is empty and the whole e2e suite passes unchanged. The only
  calls that needed section-aware variants were the path-based ones
  (`GetIndexForPath`, `ExpandToPath`, `ToggleCollapsed`, `GetRoot`), and all
  of their callers start from the selected node, so they know the section.
- **Each section has its own `/` root row** (with `showRootItemInFileTree`),
  and its own collapsed directories.
- **Cursor relocation:** the selection looks for its node in the same section,
  first forward, then backward; only when the section is empty does it follow
  the file into the other section. With the option off it behaves as before.
- **Range clamping** is a bounds callback on `ListCursor`. It covers `v`,
  shift-arrows and mouse drags without touching the list controller.
- **Staging interaction came almost for free from fold-staging.**
  `renderWorkingTreeDiff` picks the pane by section; `space`/`d` in the
  focused main view needed no change; `tab` only moves the files selection,
  and `followFocusIntoWorkablePane` moves the focus into the other pane.
- **Last change of a row:** the main view carries on with the next row of the
  section by default; `gui.exitMainViewAfterLastChangeOfFile` (prototype
  only) returns to the files panel instead, so that both can be compared.
  Without sections code, the reveal after the action targeted the hidden pane
  and ended its input block only because clearing that pane counts as a
  render; the prototype picks the target explicitly.
- **Conflicts:** an auto-staged resolved file moves to the staged section
  while the conflict filter is active; editing it again puts it in both.
- **Empty panel:** both headers are hidden while neither section has a file,
  since an empty files panel is common and the two headers distracted there.
  One empty section still shows its header. Unlike the divergence and
  rebase-todos views, both sections can be empty here, so there was no
  precedent to follow.
- **Conflicted files** (any unmerged status, e.g. `UU`, `DU`, `AA`) are in the
  unstaged section only, with both letters of their status. Their letters say
  what each side of the merge did, not what is staged, and there is no staged
  half to unstage. While the unstaged section has one, its status column is
  two wide (` M` for the other rows), so that the names stay aligned.
- **Colors:** a row is yellow if its path also has a row in the other section;
  for a directory, if the other section has files in it. This keeps master's
  rule that a directory with both staged and unstaged files is yellow.
  Otherwise rows are default in the unstaged section and green in the staged
  one. Section headers are magenta, in every panel that has them.
- **Status filter:** "only staged" and "only unstaged" (`ctrl+b`) leave the
  other section empty, with its header in place. A file that has both stays
  yellow, and so does a directory that contains one, even though the other
  section is hidden. Numstat keeps showing the combined counts of both sides
  on either row, which avoids a second `git diff --numstat`. Directories
  collapse separately per section.
- **`<` / `>`** stop at the beginning of the staged section: `>` goes there
  from the unstaged section before going to the bottom, and `<` goes there
  from further down in the staged section before going to the top.
- **Optimistic staging** rebuilds the trees, so that a staged file leaves its
  section right away. Without this, it showed its new status in its old
  section until the refresh moved it.
- **Defaults:** both options default to true on the prototype branch; the
  existing unit and e2e tests pin them to false.
- **`d`** asks for confirmation instead of opening the discard menu, and
  discards the changes of the section's side of the selected rows. In the
  unstaged section, these are the unstaged changes; a conflicted file has
  nothing else, so all of its changes are discarded, as "Discard all changes"
  does. In the staged section, these are the staged changes, from both the
  index and the working tree, using the same code as `d` on staged lines in
  the main view and "Discard only staged changes" in the menu (branches
  `discard-staged-changes-in-main-view` and
  `discard-only-staged-changes-of-files`); if that isn't possible, it says
  so before asking. The confirmation is always shown, since
  `skipDiscardChangeWarning` is about the main view. There is no special case
  for the root; to discard everything, press `a` and then `d`, or `d` in
  both sections.
- **Not done yet:** toggling the option at runtime takes effect at the next
  files refresh (untested).
