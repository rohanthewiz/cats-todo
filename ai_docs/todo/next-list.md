# Next list — cats-todo

The project's living list of follow-ups. Sessions edit this file in place:
they add what they raise, move what they finish to Closed, and correct what
they find stale. They do not copy the list into their session doc. A session
doc's `## Next` says only `Closed: N-… Raised: N-…`, so each item has one
home, and an item that disappears shows up as a deletion in git history.

The cats-todo **Next List** page (`ctrl+g`, `nextlist.go`) reads the Open,
Validate and Roadmap sections of this file, so keep the item grammar below
exact. It also writes four moves the user makes there (`nextedit.go`): ✓ Close
as done (to the top of Closed), ◎ Move to Validate (⇡ back to Open), ⇣/⇡
between Open and Roadmap, and ⊘ Mark as non-goal. The records it writes look
like `- **N-###** · closed <date> · raised \`<stem>\``
(or `declined <date>`), with `— <note>` on the next line.

Seeded 2026-09-24 by `/next-list seed` from the 15 session docs
`2026-0904-1132-form-toolbar-to-the-top` … `2026-0924-1231-prompt-editor-autosave`.

## Conventions

- **IDs are permanent** (`N-001`, `N-002`, …) and never reused, even after
  an item closes.
- **`raised`** is the stem of the session doc the item first appeared in
  (`ai_docs/claude_sessions/<stem>.md`), looked up across all the docs, not
  just a recent window.
- **Age is computed, never stored.** It is the number of session docs written
  since `raised`, so an item raised in the newest doc has age 0.
- **Value** is the payoff of doing the item, not the effort:
  - `high`: something is worked around today, or a second independent
    consumer has arrived;
  - `medium`: it blocks one named thing, or it is a visible defect nobody has
    to route around yet;
  - `low`: a gap nobody has bumped into, or it depends on something that does
    not exist yet.
- **Open** is what we intend to pick up next. **Roadmap** is wanted, but
  later: parked, not declined. **Non-goals** are what we are likely never to
  do, kept here so they stay visibly declined.
- **Validate** sits directly below Open: items whose remaining work is purely
  testing (a hand check in a real terminal or app, a run on real data or
  hardware, or a test to write or repair), with no product change planned. A
  check that finds a defect raises it as a new Open item; an Open item whose
  fix has landed but is unchecked moves to Validate.
- **Nothing leaves Open, Validate or Roadmap without a line in another
  section.** A finished item moves to Closed with its date and what showed
  it. A declined one moves to Non-goals with its reason. A duplicate moves
  to Closed as `merged into N-xxx`. Moving among Open, Validate and Roadmap
  is fine.
- **Open, Validate and Roadmap stay in ID order.** Sorting is done by
  `/next-list` when it prints a view, never in this file.
- Item grammar: `- **N-###** · raised \`<stem>\` · value <v>` at column 0, then
  the text indented two spaces on the lines below.

**Next ID:** N-100

## Open

- **N-012** · raised `2026-0912-2234-carried-indent-and-release` · value low
  Consider back-tagging the releases that have a `chore(release)` commit but
  no tag: v0.14.0, v0.21.1, v0.30.0, v0.30.1 and v0.30.2 (checked
  2026-09-24). Not asked for; raise it with the user before doing it. *Lapsed* in
  `2026-0922-0943-info-annotation`.
  **Needs the user**, as the item says (2026-09-27).

## Validate

Items whose remaining work is purely testing: hand checks in a real terminal
or app, runs on real data or hardware, and tests to write or repair. No
product change is planned unless a check finds a defect, which is then raised
as a new Open item. Split out of Open on 2026-10-07; each item kept its ID
and `raised`.

- **N-033** · raised `2026-0924-1146-info-mark-blue-chip` · value low
  Check the info chip by eye. Look at an info row in cats, both plain and
  highlighted, plus the bar and the menu. If the fullwidth `ｉ` looks thin or
  odd in the fallback font, the fallbacks are a plain `i` padded inside the
  chip, or the `ℹ️` emoji (blue square, but its "i" isn't italic).
  Seen 2026-09-27 on the annotation bar in cats' web page (Chrome, light
  theme, `2026-0927-0145-hover-card-live-and-release`): the `ｉ` draws as an italic i in a slate box, and it reads
  as a chip. The list rows (plain and highlighted) and the menu were not
  looked at, and the user's own theme is still theirs to judge.
  **Needs the user**: the rest is how it looks in their own theme (2026-09-27).

- **N-039** · raised `2026-0924-1924-nextlist-send-value-levels-v0.36.0` · value low
  Check the value marks and the annotation bar by eye in cats: that 🔷 draws
  two cells in the cats font, that the faint `│` rules read as dividers, and
  that the bare tier's reverse-lit radio is visible. At 100 cells the bar keeps
  the Value/Priority labels and drops the checkbox words (the words need 110
  since the checkboxes became `[ ]`, three cells; 104 before);
  swap the two tiers if the words turn out to matter more.
  Seen 2026-09-27 in cats' web page (light theme, `2026-0927-0145-hover-card-live-and-release`): the `│` rules
  are faint but read as dividers. 🔷 draws as a flat slate diamond, wider
  than ◆, and a grid `read` found the text column on the same cell for
  🔷, ◆ and bare rows. The bare tier's radio was not seen, because the pane
  was wide.
  **Needs the user**: the rest is how it looks in their own theme (2026-09-27).

- **N-066** · raised `2026-0926-2057-card-width-tint-and-brighter-greys` · value low
  Eyeball the brightened grey ramp in cats (`styles.go`): `colMuted`,
  `colDim` and `colFaint` each rose ~9 points per channel, and
  `colCardBody` to `#d0ccae`. Check that the four text tiers still separate
  on colBg and colPanel, that finished prompts and footers still read as
  quiet, and that the Next List card's yellow stays a tint, not a color.
  **Needs the user**: it is about the user's own theme. Cats' web page in
  Chrome drew in a light theme, so it could not stand in (2026-09-27).
  The card's yellow read as a color, not a tint: `colCardBody` went
  `#d0ccae` → `#d3d1c5`, half the saturation and five points lighter
  (2026-10-05). The card body still needs an eyeball in cats.

- **N-077** · raised `2026-0927-2023-batch-drop-confirm-dialog` · value medium
  Live-test the ▶ Drop now dialog (`batchconfirm.go`) in cats with
  `catctl probe`. Open the composer with a loop and with all at once, press
  `alt+enter`, and dump the pane: the box should be centred over the
  composer, the summary should read right, and the buttons should be lit.
  Check that `esc` leaves nothing in `batches.json` and that `enter` drops.
  Also check a short pane scrolls (`↓` and the hint's range), and that a
  click on ✕ Back and a click off the box both go back. Unit tests cover
  all of this against the model, but not against catway's rendering.

- **N-082** · raised `2026-1003-1147-next-list-close-park-decline` · value medium
  Live-test the Next List's four moves in cats (`catctl probe`, a scratch
  repo with a copy of a real `next-list.md`): `ctrl+t` with a comment, a
  right-click ⊘ Mark as non-goal… (the pad anchored at the menu's cell),
  `ctrl+f` twice (Open → Roadmap → Open, file byte-identical), ◎ Move to
  Validate and then its ⇡ Move to Open (the file gains only an empty
  `## Validate` if it had none), `ctrl+f` on a Validate item (→ Roadmap),
  and a move refused after another pane edited the file. Only unit tests
  and rendered frames have exercised them. The user tried the v0.45.0 build
  by hand (`go run`, `2026-1007-1526-next-list-validate-section-v0.45.0`)
  and found it good, but no scripted probe run has been made. Also check
  the 18-row menu on a short pane, and that the footer's two lines read
  well.

- **N-083** · raised `2026-1007-0200-batch-splitter-and-bracket-checkboxes` · value medium
  Live-test the batch composer's splitter and the `[ ]`/`[x]` checkboxes in
  cats. `catctl probe` has no motion op, so drag the rule from cats' page in
  Chrome (`http://127.0.0.1:8422/?ws=<id>`): press on the `│` (or the blank
  either side), drag both ways past the 24/36-column limits, let go, reopen
  the composer and see it keep the split; check the rule lights green while
  held. Then look at the checkboxes by eye in the Pick pane, the annotation
  bar (including the 29-cell bare tier in a 30-column pane), the list menu
  and the spelling panel. Also the composer's hover card
  (`2026-1007-0210-composer-hover-card`): rest on a Pick row's title (card),
  then on its `[ ]`/`[x]` (no card, and a standing one comes down); the Next
  List tab's card; and that a splitter drag still works under all-motion
  mouse mode. Only unit tests and rendered frames have seen them.

- **N-085** · raised `2026-1014-1446-drop-picker-this-project-first` · value low
  Live-check the drop picker's new order in cats. In a workspace with a
  running claude (and, for the fold, agents in other projects), open the
  picker from the backlog, the Next List page and a schedule: the
  `(this project)` rows lead and the highlight opens on the first, the
  new-session rows follow, `… More drop targets` is still last, and a bare
  enter drops into the agent beside you. Also open the batch composer's
  Target row on a new batch (opens on this project's pane) and on one already
  aimed at a new session (opens on that row). Only unit tests have seen it.

- **N-086** · raised `2026-1016-1651-drop-picker-new-cleared-tags` · value low
  Live-check the drop picker's `[new]` / `[cleared]` tags in cats, once the
  Mac app runs a build with cats `ab1d06a` (PaneMeta.AgentBlank). Open the
  picker beside a claude freshly launched (`[new]`), one just `/clear`ed
  (`[cleared]`), and one that has answered a prompt (`[idle]`); drop into the
  cleared one and reopen the picker (back to `[working]`, then `[idle]`).
  Against an older catway every row stays `[idle]`. Only unit tests have seen
  it.

- **N-087** · raised `2026-1023-1156-soft-wrap-toggle` · value medium
  Live-check ☑ Soft wrap in cats. Editor: `alt+z` reaches the form (cats
  forwards alt), the chip flips ☑/☐ flush right at 120 and at a narrow
  pane, a long line stays on one row and scrolls with the caret (typing at
  the right edge, `end`/`home`), a click and a drag on a scrolled row land
  under the pointer, the caret row's field and the selection survive the
  crop, and the setting survives a relaunch. Next List: `alt+z` and the chip
  wrap items under their first line, the highlight covers every line, a
  click on a wrapped line picks the item, ↑/↓ and pgup/pgdown keep the item
  fully drawn in a short pane, no hover card comes up while the page is
  wrapped (it does again once wrap is off), and the right-click menu still
  anchors on wrapped rows. Also check the add form's title now reads
  `… Prompt Editor · Project backlog` and `ctrl+g` flips it. Only unit tests
  have seen it.

- **N-089** · raised `2026-1023-1405-prompt-list-soft-wrap` · value low
  Live-check the prompt list's ☑ Soft wrap in cats: `alt+z` and the chip
  (flush right, ☐/☑) wrap each prompt under its title in the desc grey,
  sub-bullets keep their indent, an untitled prompt is not drawn twice, a
  click on a wrapped line picks the prompt, a drag still reorders, ↑/↓ keep
  the highlighted prompt fully drawn, a very long prompt ends in "…" inside
  the pane, a resize re-wraps, no hover card comes up while wrapped, and the
  setting survives a relaunch. Only unit tests have seen it.

- **N-095** · raised `2026-1024-1340-list-wheel-scroll` · value low
  Live-check the mouse wheel in cats (`wheel.go`): on the prompt list and
  the Next List, wrapped and unwrapped, a notch scrolls the page a row
  under a still highlight, which is dragged along only at the window's
  edges, the wheel stops at both ends without blank lines, and it passes
  the group and section headings without sticking. The same on the
  Batches page, the `@` file picker and the snippets picker, and in the
  batch composer each pane scrolls only while the pointer is over it.
  Under an open right-click menu, note pad or drop dialog, and during a
  drag, the wheel does nothing. Also confirm cats really delivers the
  wheel as mouse events (`catctl probe`'s `wheel:` op). Only unit tests
  have seen it.

- **N-098** · raised `2026-1118-1332-attach-clip-cyan` · value medium
  Live-check the Nerd Font paper clip (`attachGlyph`, U+F0C6) in cats. On
  the editor's attachment line it should be grey beside "no images" and
  cyan once an image is attached. On the list, an open row's clip-and-count
  mark should be cyan, and a done or frozen row's grey. Also confirm the
  glyph fits in one cell, without clipping into the count that follows it.
  Only unit tests have seen it.

- **N-099** · raised `2026-1128-2104-drop-runs-on-model-effort` · value medium
  Live-check the "runs <model> · <effort> (source)" segment (`runson.go`)
  in cats. On the drop picker: a new Claude Code row names the model from
  `~/.claude/settings.json` (`opus (user settings)`), a prompt with ⚙
  Session model/effort reads `(this drop)`, a running claude pane shows
  its live values with the context fill after them, and a cleared pane
  reads `model and effort not reported for this session`. Also check that
  a narrow pane cuts the directory tail, not the segment. On the batch
  Drop now dialog: a same-session loop's later prompts read `set by prompt
  1`. Also confirm the new tab's claude really runs on what the row
  promised, since the env vars are read from the manager's process while
  cats launches the tab. Only unit tests have seen it.

## Roadmap

Wanted, but not now: parked until something they wait on arrives, not
declined.

- **N-021** · raised `2026-0913-1932-existing-pane-session-settings` · value low
  Apply a todo's permission mode to a running pane, if Claude Code gains a
  set-mode command. Until then, not applying it is deliberate (see N-022).
  *Lapsed* in `2026-0915-1637-prompt-editor-paste-line-cap`.

- **N-071** · raised `2026-0927-0037-probe-driven-live-tests` · value low
  Arrow keys slow down linearly with the prompt's length: measured live,
  ~7ms per key at 30 lines, ~20ms at 300 and ~50ms at 1,000. In process,
  1,000 lines cost ~13ms in Update and ~10ms in View, and 3,000 lines cost
  ~37ms + ~28ms. The cost is bubbles' textarea (v2.1.1): `Update` and
  `View` both render every line of the value into the viewport
  (`textarea.go:1329` and `:1455`) and let it slice. cats-todo adds almost
  nothing on top. At a fast key repeat (~30ms), a held arrow falls behind
  past a few hundred lines. The fix is a textarea that renders only the
  rows in view: a fork, or an upstream patch.
  **Needs the user**: the fix is a textarea fork or an upstream patch to
  bubbles, which is a dependency decision (2026-09-27).

## Non-goals

- **N-006** · declined `2026-0912-2234-carried-indent-and-release` — Fixed tab
  stops, both for `tab` at a caret (raised in
  `2026-0912-2110-multi-caret-enter-paste-tab-indent` and built in
  `2026-0912-2125-tab-stops-and-skill-fixes`) and for rounding swept lines.
  The user chose carried indents instead.
- **N-008** · declined `2026-0912-2110-multi-caret-enter-paste-tab-indent` —
  Literal `\t` characters in the prompt. They are blocked by the textarea's
  private sanitizer, cell-width rendering, and delivery as keystrokes to
  Claude Code.
- **N-009** · declined `2026-0912-2110-multi-caret-enter-paste-tab-indent` — A
  keyboard road *out of* the prompt field. The user chose `tab`/`shift+tab`
  as indent/outdent there, with a click as the way out.
- **N-015** · declined `2026-0913-1813-done-stamp-v0.31.0` — Preserving
  `doneAt` when a binary older than v0.31.0 saves a backlog. It drops the
  key, the same accepted limitation as `images`/`schedule`. Nothing to fix,
  but worth knowing if stamps "disappear" on a machine running an old build.
- **N-016** · declined `2026-0913-1813-done-stamp-v0.31.0` — Sorting the done
  group by `doneAt`. Array order stays the user's order, and the stamp is a
  record only.
- **N-022** · declined `2026-0913-1932-existing-pane-session-settings` —
  Setting permission mode on a running pane with `shift+tab` or `/plan`.
  `shift+tab` cycles from an unknown starting mode, and `/plan` opens the
  plan view on a pane already in plan mode. See N-021 for the version that
  waits on Claude Code.

## Closed

- **N-078** · closed 2026-12-09 · raised `2026-0927-2023-batch-drop-confirm-dialog`
  — Already done: the drop dialog (`35bc69c`, ▶ Drop now asks first) went
  out in v0.43.0, and every release since carries it. The item was never
  closed when that release was cut. Closed on 2026-12-09 while cutting
  v0.50.0. N-077 (the live check of the dialog) stays in Validate.

- **N-081** · closed 2026-12-09, `2026-1209-1427-backlog-offer-remembered-decline` · raised `2026-1002-1322-backlog-search-repo-boundary`
  — The offer gained a third answer, `d don't ask again in <repo>`. It
  declines as `n` does and records the repo root in settings.json
  (`backlogOfferOff`). Later launches there skip the question. `n` stays a
  per-launch answer. The remembered "no" is visible in three places: the
  launch status line, a `· backlog offer off` header tag, and a **Backlog
  offer** row in the View panel, drawn only in a project with no backlog,
  which also turns the offer back on. `cats-todo init` clears the entry.

- **N-088** · closed 2026-12-09, `2026-1209-1417-tests-isolated-config` · raised `2026-1023-1156-soft-wrap-toggle`
  — A package `TestMain` (testmain_test.go) points `CATS_TODO_CONFIG_DIR`
  at a fresh temp dir before any test runs, so `newModel`'s
  `loadSettings` finds no file and every fixture starts from
  `defaultSettings()`. It is one process-wide override rather than a
  defaults-built fixture because it also covers writes (a test toggling
  alt+z or a View-panel row would `saveSettings` into the real file) and
  the other `configBaseDir` readers: the spell user dictionary, the
  prompt library and init. `t.Setenv` in `newModelInTemp` and
  `TestConfigBaseDir` still overrides it per test. The premise held: with
  `spellcheck`/`softWrap` off and `listSoftWrap`/`orderByPriority` on and
  `showFrozen` off, 21 tests failed before the change (form click/selection,
  hover cards, list window/rows). After it, `go test ./...` is green with
  that file supplied through `CATS_TODO_CONFIG_DIR` or `XDG_CONFIG_HOME`,
  and the file is left unwritten.

- **N-093** · closed 2026-12-09, `2026-1209-1410-export-picker-window` · raised `2026-1024-1340-list-wheel-scroll`
  — The export picker is windowed: `sizeExportWindow` (export.go) fits
  `setMaxRows` to the pane (less `exportRowsRow`, `exportChromeBelow` —
  the blank + footer cap — and `separatorLines` for its headings), called
  from `startExportSubject`, from `applyPeers` (the beacon's answer grows
  the list under the window), from `applySizes`, and from `backToExport`
  on the return from the folder browser or the host prompt; `wheelExport`
  (wheel.go) routes `tea.MouseWheelMsg` to `fuzzyList.scrollBy`. The
  premise's "folder browser's long directories" was already covered: the
  browser is the file picker's stage, windowed by `filePicker.resize` and
  wheeled by `wheelFiles`, so the overflow this fixed was the picker's own
  rows (workspaces, recents, peers). Tests in wheel_test.go pin the frame
  height, the ▾ count, the highlight staying drawn, `rowAtLine` on a
  scrolled window, resize, the refit on the way back from both screens,
  the unwindowed open with no height, and the wheel.
- **N-080** · closed 2026-11-06, `2026-1106-1154-export-announces-new-backlog` · raised `2026-1002-1322-backlog-search-repo-boundary`
  — Said, not asked: the picker row already reads `no backlog yet — will
  be created` and the user chose it, so a second question would confirm a
  confirm. `performExport` (export.go) notes before the first write
  whether the destination project has no `.cats-todo`, and after the run
  (success or failure, since a failed first transfer can still leave the
  directory behind) appends `started a new backlog in <dir>` with the
  `git add .cats-todo` hint (`startedBacklogNote`), leading the trailing
  notes. An export into an existing backlog says nothing new.
  Tests: `TestExportAnnouncesOnlyANewBacklog`, and `TestExportBrowseFlow`
  checks the browse road. README under *Exporting a prompt to another
  project*.
- **N-094** · closed 2026-11-06 · raised `2026-1024-1340-list-wheel-scroll`
  — The import picker is windowed: `sizeImportWindow` (import.go) fits
  `setMaxRows` to the pane (less `importRowsRow`, `importChromeBelow` —
  the blank + footer cap — and `separatorLines`), called from
  `beginImport`, from `applyPeers` (the beacon's answer grows the list
  under the window), from `applySizes`, and from `backToImport` on the
  return from the file browser or the host prompt; `wheelImport`
  (wheel.go) routes `tea.MouseWheelMsg` to `fuzzyList.scrollBy`. Tests in
  wheel_test.go pin the frame height, the ▾ count, the highlight staying
  drawn, `rowAtLine` on a scrolled window, resize, the refit on the way
  back, and the wheel.
- **N-096** · closed 2026-11-06 · raised `2026-1105-1848-typed-drops-pane-send-keys`
  — Answered from Claude Code 2.1.319's bundle. The survey has no keys of
  its own: a digit-capture hook watches the main input and rates only when
  the input's whole value is one accepted rune, on Enter at once or after a
  400ms debounce, and then clears it. `2 things to fix` is never `2` alone
  long enough for that (one typed write, or one paste), so the survey closed
  "typed over" and there was no rating, whether typed or pasted. The real
  hole was a prompt that *is* one rune: a dropped `2` rated the session and
  was never sent. `guardLoneKey` (typing.go) leads any one-rune message with
  a space. It covers deliverPrompt's typed road and both of deliverLine's
  roads; the drop's paste road already carries pasteAsk. Test:
  `TestLoneRuneIsNotASurveyAnswer`. README under *A drop into Claude Code is
  typed, not pasted*.

- **N-090** · closed 2026-11-06, `2026-1106-1046-list-wrap-chip-yields-first` · raised `2026-1023-1405-prompt-list-soft-wrap`
  — The wrap chip now shrinks to its glyph first. A new tier,
  `tierLeanHints` (ui.go), sits between `tierHints` and `tierLabels`. It is
  picked only by a bar with a `yieldsFirst` chip, and only the prompt list's
  ☑ Soft wrap is one (`listSoftWrapAction`). There the six action chips keep
  their chords and the wrap chip is ☑/☐ alone. That holds from 112 columns
  (114 with `shift+enter`) up to 127 (129), so 120 keeps its chords. The
  footer adds `alt+z soft wrap` after `ctrl+l view options` (`barTeachesWrap`).
  At 120 that pushes `right-click menu`, the footer's last segment, off the
  line. The View-panel option was not needed. Tests:
  `TestListWrapChipYieldsFirst`, `TestLeanTierOnlyOnTheList`; README under
  Soft wrap.

- **N-084** · closed 2026-11-06 · raised `2026-1007-0200-batch-splitter-and-bracket-checkboxes`
  — A double-click on the composer's rule resets the split. `splitPressCount`
  (batchcompose.go) counts presses the way `promptClickCount` does: within
  `doubleClickWindow`, cycling 1 → 2 → 1. Any cell or row of the rule counts.
  A press that moved the rule, or a press elsewhere in between, starts a new
  count. On the second press `resetBatchSplit` stores 0, not 0.45, so
  `batchSplit` leaves settings.json as if deleted by hand. It does not take
  hold of the rule, and it says "already at the default" when nothing would
  change. Tests in batch_test.go; README covers it under the splitter.

- **N-092** · closed 2026-11-06 · raised `2026-1024-1340-list-wheel-scroll`
  — The spelling panel is windowed: `sizeSpellWindow` (spellpanel.go) fits
  `setMaxLines` to the pane (less `spellRowsRow` and `spellChromeBelow`, the
  blank + error line + footer cap). It is a line window because the rows are
  split by blank spacer items. It is called from `openSpellPanel` before the
  rows go in, so the right-click road's ✚ Add highlight scrolls into view, and
  from `applySizes` on resize. `wheelSpell` (wheel.go) routes
  `tea.MouseWheelMsg` to `fuzzyList.scrollBy`. The premise was slightly off:
  the panel is about one word, so its rows are capped at about 14 lines and
  do not grow with the number of misspellings. It overflowed only in short
  panes. Tests in spellpanel_test.go.
- **N-091** · closed 2026-11-06 · raised `2026-1024-1340-list-wheel-scroll`
  — The drop picker is windowed: `sizeTargetWindow` (ui.go) fits
  `setMaxRows` to the pane (less `targetRowsRow`, the blank + footer cap,
  and `separatorLines`), called from `buildTargetsFor` so every road in is
  covered and from `applySizes` on resize; `wheelTarget` (wheel.go) routes
  `tea.MouseWheelMsg` to `fuzzyList.scrollBy`. Tests in wheel_test.go pin
  the frame height, the ▾ count, the highlight staying drawn, `rowAtLine`
  on a scrolled window, resize and the wheel.
- **N-097** · closed 2026-11-05, `2026-1105-1948-model-picker-session-only` · raised `2026-1105-1948-model-picker-session-only`
  — Released v0.47.0: typed drops (N-072) and the session-only model pick
  (N-079) committed as `d7ca6ea`, both version files bumped,
  `chore(release): v0.47.0` tagged `v0.47.0` and pushed with the code.
- **N-079** · closed 2026-11-05, `2026-1105-1948-model-picker-session-only` · raised `2026-0927-2107-pane-drops-stop-saving-defaults`
  — A drop into a running claude pane sets the prompt's model and effort
  again, for that session only, through the bare `/model` picker
  (modelpick.go, `paneSetsModelEffort` on). In 2.1.318 the picker opens on
  the list, not in search (2.1.283's search box is left with `↓` first), and
  its `←/→` effort goes with the pick, so one picker carries both: `s`
  prints `Set model to Sonnet 5.5 for this session only with high effort`.
  The drive reads the screen (`capture`) after every key: `Home`, the whole
  list, ↑/↓ to the row, effort one press at a time, then `s`, the key read
  from `keybindings.json`. It never presses Enter in the picker, and every
  refusal is Esc first (unknown row, missing level, no effort, no
  session-only footer, a remapped or unknowable key, no `pane.send_keys`).
  `saved as your default` stops the drop. Live on a dev catway (2.1.318):
  Clear on to sonnet/high, `PONG-A` whole after the 400ms settle; Clear off
  to haiku through *Switch model?*; effort alone; a hook's ask; Fable; a
  refusal (*Haiku 4.5 takes no effort setting*, picker cancelled). The
  settings.json checksum held throughout. Tests: `TestParsePickerLive`,
  `TestPickerLabelFor`, `TestPickerRowFor`, `TestSessionOnlyKey`,
  `TestPickSessionOnly*` (a scripted picker that fails on Enter),
  `TestPaneSessionPick`. README: "Model and effort in a running pane".
- **N-017** · closed 2026-11-05, `2026-1105-1948-model-picker-session-only` · raised `2026-0913-1932-existing-pane-session-settings`
  — Run live with N-079: a Clear-on drop to sonnet at high effort typed its
  prompt whole 400ms after the picker's result line (`PONG-A`), as did
  three Clear-off drops after it. `clearSettle` is long enough after the
  picker; the typed `/model X` it was asked about is gone.
- **N-043** · closed 2026-11-05, `2026-1105-1948-model-picker-session-only` · raised `2026-0924-2007-redo-and-switch-confirm`
  — Live with N-079 on 2.1.318: a Clear-off drop to haiku into a pane that
  had just answered raised *Switch model?* after `s`; the drive pressed Yes,
  the prompt arrived (`PONG-B`) and the note said `(confirmed the switch: the
  conversation is re-read uncached)`. An effort-only change (to low) raised
  no confirm and went through. A PreModelSwitch `ask` hook in the scratch
  project's settings stopped the drop with the dialog up (*n079 live test
  asks*); Esc there goes back to the picker, not to the prompt.
- **N-044** · closed 2026-11-05, `2026-1105-1948-model-picker-session-only` · raised `2026-0924-2007-redo-and-switch-confirm`
  — On this account (Claude Max, 2.1.318) picking Fable session-only raised
  no usage-credits consent, only the cache confirm, and switched. The
  binary's picker variant of that consent is titled `Switch to Fable?`;
  the drive matches it (`pickerConsentRe`) and stops the drop with it up,
  since it is a spending decision. The scripted picker covers that road.
Closures from before this file was seeded live in the session docs. The ones
below were found done or overtaken while seeding.

- **N-072** · closed 2026-11-05, `2026-1105-1848-typed-drops-pane-send-keys` · raised `2026-0927-0053-live-autosave-and-next-send`
  — Road (a) is in. cats gained `pane.send_keys` (wire, 8a9937c): typed
  text or named keys through the key encoder the browser uses, one write
  per call, the same gates as `send_input`, plus `catctl type`/`keys`.
  cats-todo pins it and types every prose drop into a claude pane
  (typing.go): calls of at most 64 keys 10ms apart, shift+Enter newlines,
  then Enter, and no `pasteAsk`. Slash commands, a leading `!` (a typed `!`
  is bash mode), control characters, other agents and an older cats still
  paste, the lead with them. The loop's finish is a prompt, its between
  command a line (`deliverLine`). Live on a dev catway against Claude Code
  2.1.318 and Haiku 5.5: a typed drop answered TYPED and the same text
  pasted answered PASTED; the framed ALPHA11 prompt and a 3,400-character,
  44-line one went through `performDrop` intact. The burst check: ~1000
  characters in one write became `[Pasted text #2]`, 700 did not. Tests:
  `TestTypesKeys`, `TestTypeBatches`, `TestDeliverPromptTyped`,
  `TestDeliverPromptTypedFailsPartWay`, `TestDeliverLine`,
  `TestDropIntoPaneTypes`. README: "A drop into Claude Code is typed, not
  pasted".

- **N-070** · closed 2026-09-27, `2026-0927-2107-pane-drops-stop-saving-defaults` · raised `2026-0927-0032-drop-settings-side-effect-v0.42.1`
  — The user chose (b) now and (c) later. A drop into a running pane no
  longer sends `/model` or `/effort`. Since Claude Code 2.1.283 each one
  saves the pick as the user's default for new sessions. The picker row
  names model/effort as not applied (`won't be applied to a running
  claude`), as it names permission mode. So does the Drop now dialog (`model
  not applied, the running pane keeps its own`). One switch,
  `paneSetsModelEffort` (session.go, off), gates both `paneSetupCommands`
  and `paneUnapplied`, and the `/model`/`/effort` plumbing and
  `applyPaneSetup`'s confirm handling are kept for the road. The
  session-only road (c) was found in the binary and filed as N-079. Tests:
  `TestPaneSetupCommands`, `TestPaneUnapplied`, `TestDropConfirmSummaryLoop`.
  README: "Model and effort in a running pane".

- **N-076** · closed 2026-09-27, `2026-0927-0145-hover-card-live-and-release` · raised `2026-0927-0145-hover-card-live-and-release`
  — Released v0.42.2: both version files bumped, `chore(release): v0.42.2`
  tagged `v0.42.2` and pushed with the code. It carries tonight's fixes:
  esc on a Next List draft goes back to the page, the armed delete names
  the menu row, the record screen follows a moving batch, a loop moves the
  view once, Drop now refuses a gone pane, and the picker's session topics.
- **N-075** · closed 2026-09-27, `2026-0927-0145-hover-card-live-and-release` · raised `2026-0927-0111-batches-menu-and-batch-runs-live`
  — A running pane's picker row now says what its session is about, right
  after its state (`00e1594`). That is the pane's own name, else the title
  Claude Code keeps for the conversation with the status glyph cut
  (`paneTopic`, `context.go`), and nothing for a bare "Claude Code". Live:
  two claude panes in one project read `“README.md line count report”` and
  `“Report current git branch”`. Tests: `TestPaneTopic`, and a titled row in
  `TestRunningPaneRowShowsContextFill`. README updated.
- **N-041** · closed 2026-09-27, `2026-0927-0145-hover-card-live-and-release` · raised `2026-0924-1939-nextlist-hover-card`
  — Driven live with real pointer motion: Chrome on cats' own page
  (`http://127.0.0.1:8422/?ws=<id>` opens a separate window on one
  workspace) through the Claude-in-Chrome tools, with keys from `catctl
  probe`. A rest on a row brought the card up (`N-003 · Open · value
  high`, the body in the card tint, `raised …` foot). It closed on a click,
  on a key (↓), and on leaving the rows. The warm window worked: from an open
  card, moving to another row showed that row's card at once. On a long item
  with sub-bullets the card kept the bullets with hanging indents, stopped
  the body at 13 rows with `…`, came to 15 rows in all, and was about 88
  cells wide. There was no lag with the page asking for all motion. The
  short-pane shrink was not driven; `TestNextHoverCardIsCapped` and a
  throwaway test at heights 24–60 found a card on every row. Beware in the
  rig: Chrome's pointer lands lower than the screenshot says, and more so
  further down, so aim by what gets highlighted.
- **N-074** · closed 2026-09-27, `2026-0927-0138-loop-view-and-gone-target` · raised `2026-0927-0111-batches-menu-and-batch-runs-live`
  — ▶ Drop now checks a running-pane target against pane.list on the press
  (`batchTargetGoneWhy`, `a57c04a`), and refuses in words: `the target
  pane is gone — enter on the Target row to pick another`, or that its
  agent has exited. Nothing is written. It is in `dropBatch` rather than
  `batchDropWhy`, which greys the button on every frame and must not cost a
  socket round trip. Test: `TestComposerRefusesAGoneTargetPane`, with the
  fake control socket. Checked live: a duplicate of the batch aimed at the
  closed pane 356 was refused. The Target row still names the old pane
  until then. ◷ Schedule is not checked, because the fire checks.
- **N-073** · closed 2026-09-27, `2026-0927-0138-loop-view-and-gone-target` · raised `2026-0927-0111-batches-menu-and-batch-runs-live`
  — A same-session loop now moves the view on its first landing only
  (`9ffbf76`). `pendingAction.keepView` makes `performDropAt` skip its
  `focusPane`, and `loopAction` sets it once any run has landed
  (`Batch.landedOnce`). Fresh-each steps still open their own tabs, and
  cats focuses a new tab itself. Test: `TestLoopSameSessionRunsInOrder`
  checks the first step moves the view and a later one does not. A
  scheduled single drop still moves the view when it fires; that was left
  as it is.
- **N-056** · closed 2026-09-27, `2026-0927-0127-scheduled-batches-and-loops-live` · raised `2026-0925-1409-batch-loop-phase3`
  — Driven live through `catctl probe` with real claude sessions.
  - A same-session loop of three into a new session, `/clear` between:
    `1/3 sent` → `sent /clear — waiting on it` → `2/3 sent … waiting for
    it to finish`. Each prompt waited for the last.
  - `/compact` between: waited ~13s for the compaction, then `2/2 sent,
    finished`.
  - Fresh each onto worktrees: one checkout and session per prompt, the
    second only after the first finished. Removed afterwards.
  - Blocked: the agent stopped on a permission question mid-prompt (a read
    outside its dir), and the loop held at 2/3 until Enter answered it.
  - The manager was quit mid-loop and reopened. The new one took the loop
    over on its tick and finished it. The record screen, open meanwhile,
    kept its opening copy and read `paused … no manager is driving it` over
    the finished loop. Fixed in `11b250a` (`TestBatchViewFollowsTheRecord`).
  - A scheduled drop into a claude pane whose agent was quit (`/exit`, shell
    left): the row read `missed 01:27`, the status `the scheduled pane's
    agent has exited — send manually`, and nothing reached the shell. cats
    kept reporting `agent: claude` for a few seconds after the exit. The
    label had cleared by the fire; a fire inside that window would pass the
    check.
  - ■ Stop from the menu (N-058). The chord is the same action.
  - Quick prompts registered as working and then idle in time. The
    one-hour lapse was not waited out, and the tests cover it.
- **N-053** · closed 2026-09-27, `2026-0927-0127-scheduled-batches-and-loops-live` · raised `2026-0925-1344-batch-scheduling-phase2`
  — Driven live through `catctl probe`. A batch scheduled `in 1m` onto a
  new worktree fired on time: a `todo/n-006-…` checkout, the prompt worked
  there, and the heading read `1/1 sent, finished · marked done`. The
  worktree and branch were removed. A batch onto new sessions fired with a
  record showing Scheduled and Dropped (01:15 / 01:15). The list rows wore
  `⧉ HH:MM` while scheduled, and ✕ Unschedule (ctrl+u) took the mark off.
  The manager was quit before a fire and reopened after the 2-minute
  grace: the row read `missed 01:21`, and enter opened the composer with
  `missed 01:21 — the manager was not open at 01:21 · set a new time, or
  drop it now`. Scheduled into a running pane that was then closed, every
  step read `✗ … — the scheduled pane is gone — send manually` (checked
  under N-048, where it also turned up N-074).
- **N-048** · closed 2026-09-27, `2026-0927-0111-batches-menu-and-batch-runs-live` · raised `2026-0925-1315-multi-drop-batches-phase1`
  — Driven live through `catctl probe`. All at once onto new worktrees: two
  workspaces opened one after the other, each prompt landed whole and ran
  (one reported its own `todo/n-005-…` branch), and both were marked done.
  The worktrees and branches were removed afterwards. One prompt, listed,
  into a running pane: one message, `This is a batch of 2 tasks…`, with
  both sections whole. Failure part-way: a scheduled batch with one prompt
  deleted before the fire dropped the other, and the record showed
  `✗ … — the prompt is no longer in the backlog`. Next List items picked in
  the composer (✚) became backlog prompts, reusing an open copy where there
  was one, and were marked done when sent. ⧉ Duplicate after a failure
  brought back exactly the still-open prompts, and refused in words when
  none were left. The narrow layout (90 columns) had the `Pick · Batch (n)`
  tabs: clicks picked rows and switched tabs, and alt+↓ reordered. Not
  driven: dragging (the probe has no motion op). Raised along the way:
  N-074 (a duplicated pane target that is gone) and N-075 (identical rows
  in the picker).
- **N-058** · closed 2026-09-27, `2026-0927-0111-batches-menu-and-batch-runs-live` · raised `2026-0925-1739-batches-menu-and-loop-default`
  — Driven live through `catctl probe` with real loops into a claude pane.
  The right-click shows ✎ Edit… on a scheduled batch and on a plan (it opens
  the composer), ☰ Open record on a finished one (the record view), and
  ■ Stop on a running loop. That stopped it mid-pause: no second prompt
  went, and the heading said the pane carries on. ✕ Unschedule turned a
  scheduled batch into a plan (◌). The two-press delete worked from the
  menu. Decided: yes, the armed note now names both second presses,
  `press ctrl+x again, or ✖ Confirm delete on the menu, …` (`5aa4480`).
  The box and the re-sort: `reloadBatches` never touches the menu, and
  presses go by batch ID (tested). But live, the menu never outlived a loop
  step, because each step's drop moves the view to the agent's tab, and
  hiding the manager's tab closes its menus. Raised as N-073.
- **N-064** · closed 2026-09-27, `2026-0927-0104-picker-fold-and-double-click-live` · raised `2026-0926-2033-prompt-editor-double-click-word`
  — Driven live through `catctl probe`, whose `mouse` op sends the page's
  press-and-release pair. In a prompt holding `alpha bravo charlie delta`,
  two clicks on `charlie` 0, 150 and 350ms apart painted it in the selection
  background (`#4a6656`, read from the ANSI capture), and 650ms apart
  painted nothing, so cats delivers both presses inside the 500ms
  `doubleClickWindow`. A plain terminal (Terminal.app, iTerm) was not driven.
  It needs a person at the mouse, and it goes through the same bubbletea
  mouse parsing the tests cover.
- **N-060** · closed 2026-09-27, `2026-0927-0104-picker-fold-and-double-click-live` · raised `2026-0926-1520-next-card-and-target-fold`
  — Driven live through `catctl probe`, with claude panes in three
  workspaces: the scratch project's own, a decoy `ct-other`, and this
  session's. The backlog, Next List, schedule and batch pickers each listed
  only the two new-session rows and `claude · ct-live (this project)`, with
  `… More drop targets (2 running agents in other projects)` last. Enter on
  it (backlog, schedule) and a click on it (Next List, batch) both unfolded
  the list, with the highlight on the first revealed agent. The unfolded
  list is in workspace order, so this project's agent sits between the two
  others. Each picker was left with esc. On the way, an ↑ from the top row
  (it does not wrap) and an enter scheduled one drop by accident, and it was
  cleared from the list (ctrl+s, empty box, enter).
- **N-046** · closed 2026-09-27, `2026-0927-0058-next-list-marks-and-menu-live` · raised `2026-0925-1104-nextlist-context-menu`
  — Driven live through `catctl probe`. The right-click opened all 15
  rows. ⧉ Copy ID put `N-002` on the pasteboard, and ⧉ Copy as prompt the
  whole cited prompt. ⚙ Session… and ◫ Images… opened over the draft, and esc
  landed on it. A second esc went to the *prompt list*, off the page, which
  was fixed in `511feaf`: a draft made from an item now cancels back to the
  Next List with the highlight kept (`TestNextListDraftEscReturnsToThePage`).
  ◷ Schedule… added the item (6 → 7) and opened the scheduler, whose esc
  lands on the prompt list with the new row highlighted, as the README says.
  With an open copy in the backlog the ⤓ Add rows grey out (`#728377` against
  `#d6ddd6`). The box fits below the pointer in a 30-row pane and flips above
  it for a low row. At 20 and 24 rows neither side fits, so it pins to the
  top with every row showing. ✔ Save on such a draft still lands on the
  prompt list, which was left alone.
- **N-062** · closed 2026-09-27, `2026-0927-0058-next-list-marks-and-menu-live` · raised `2026-0926-1840-dimmer-greys-and-next-list-backlog-record`
  — Driven live through `catctl probe`. A successful send left a done copy
  and read `… · recorded done in the project backlog` (run and paste). An esc
  from the picker, and a send whose pane was closed under the open picker
  (`send failed: cats error: unknown pane 332`), both left the backlog as it
  was. After ⤓ Add from the menu, the green ⤓ (`#4db380`) showed on the row
  at once. The probe's `read` found the text starting on cell 13 for a ◆ ⤓
  row, a bare row and a 🔷 ⤓ row alike. Done copies earn no mark, as
  designed.
- **N-038** · closed 2026-09-27, `2026-0927-0053-live-autosave-and-next-send` · raised `2026-0924-1924-nextlist-send-value-levels-v0.36.0`
  — Driven live through `catctl probe`, in a scratch project with its own
  next-list.md and backlog. esc from the picker went back to the page with
  the highlight kept (N-003), and the backlog stayed `[]`. A running pane,
  run mode: `N-001 dropped → claude · recorded done in the project
  backlog`, the prompt arrived whole and submitted, and a done copy was
  written with the value carried. A running pane, paste mode: `N-002 pasted →
  claude · press enter there to run · …`, with the text left in the input
  box. A new session: the tab opened in the list's project, and the prompt
  landed and was worked on. A worktree session, paste mode: branch
  `todo/n-002-…` in a new workspace, and claude in the checkout with the
  paste waiting. The workspace, worktree and branch were removed afterwards.
  What claude then *did* with a drop is another matter, raised as N-072.
- **N-034** · closed 2026-09-27, `2026-0927-0053-live-autosave-and-next-send` · raised `2026-0924-1231-prompt-editor-autosave`
  — Driven live through `catctl probe`, with `autosaveSeconds: 15` in a
  scratch config. Typing one key a second through the tick, the note
  `autosaved HH:MM` came up on its own row under the ⚙ line, in the same
  muted tone as the 📎 and ⚙ lines (`#92a498`). The prompt rows and the
  caret did not move, only the footer dropped a row, and the next key cleared
  the note as designed. After the first write the add became an edit, so the
  footer lost `ctrl+g scope`, which is right. esc after an autosaved add left
  no row (`cancelled · autosaved changes taken back`). esc after an
  autosaved edit (`ZZZ` on disk) put the original text back.
- **N-026** · closed 2026-09-27, `2026-0927-0037-probe-driven-live-tests` · raised `2026-0915-1836-prompt-editor-undo-v0.32.0`
  — Driven live through `catctl probe`, which sends the same `key` message
  (mods bit 8 for Cmd) the cats page sends. cmd+z undid a word at a time,
  and shift+cmd+z, ctrl+y, ctrl+z and ctrl+shift+z all did their jobs. The
  menu's ↶ Undo and ↷ Redo rows (printing `cmd+z` and `shift+cmd+z`) did the
  same on a click. Undo after an `@` insert went back to the typed `@`, and
  after a spelling fix (`teh` → `the` from the ctrl+l panel) back to `teh`.
  Redo put both back. The page forwards ⌘Z/⌘⇧Z to a kitty pane
  (cats `cmd/catway/web/js/20-keys.js:214`). In Cats.app the Edit menu's
  Undo/Redo key equivalents don't swallow them; cats checked that in
  `2026-0727-1706-cmdz-undo-forwarding-and-esc-leader-chaining` with r-ed.
- **N-023** · closed 2026-09-27, `2026-0927-0037-probe-driven-live-tests` · raised `2026-0915-1637-prompt-editor-paste-line-cap`
  — Driven in a live cats pane through `catctl probe` (catway's browser
  socket: keys, paste and clicks, with the screen captured in ANSI so the
  drawn caret shows). With 300 pasted lines the caret stayed in view after
  typing at the end, enter, three PageUps (it rode the top row), a click on
  a middle row (typing landed there), and a shift+↓ sweep of 35 rows past
  the bottom (the view followed). Wheel over the prompt does nothing, since
  the form has no wheel handling; that is not new. The one finding is speed,
  raised as N-071.
- **N-069** · closed 2026-09-27, `2026-0927-0032-drop-settings-side-effect-v0.42.1` · raised `2026-0926-2228-headless-install-offer`
  — Released v0.42.1: both version files bumped, `chore(release): v0.42.1`
  (`a2bae17`) tagged `v0.42.1` and pushed with `56c5c4d`, so a seeded cats
  install now builds the fix that leaves the backlog offer unspent.
- **N-067** · closed 2026-09-26, `2026-0926-2211-two-line-footers-and-gofmt-n067` · raised `2026-0926-2057-card-width-tint-and-brighter-greys`
  — `gofmt -w hangup.go` added the blank `//` line before the
  `- SIGHUP asks the program to quit` bullet. `gofmt -l .` is now empty.
- **N-068** · closed 2026-09-26, `2026-0926-2141-prompt-click-linear-n068` · raised `2026-0926-2129-caret-offset-rebuild-n063`
  — A click in the prompt is linear in its lines. `promptLines` (`ui.go`)
  builds the display-line table on a probe grown one row at a time
  (`InsertString` changes the row and never repositions). It reads each
  line's start with `SetCursorColumn` + `LineInfo`, which look only at the
  caret's own row. `placePromptCursor` places the caret with
  `setPromptCaretOffset` while the view is `d-y0+1` lines tall. That lands the
  scroll on y0, and then the real height goes back. The old stepper stays as
  a backstop. Timings: 2,000 lines went from ~1.3s to ~5ms, and 9,999 lines
  now take ~21ms. Along the way it fixed a wrong click the old walk made: on
  a row with no spaces, exactly a multiple of the width long, the walk's
  table stopped short. That dropped the row's trailing empty line and every
  row below, so clicks under it landed on the wrong line and the view jumped.
  Tests in `promptlimit_test.go`: `TestPromptLinesMatchesTheWalk`,
  `TestPromptClickMatchesTheWalk` (the old code kept as oracles),
  `TestPromptClickIsLinearInRows`,
  `TestPromptClickReachesPastAnExactlyFilledRow`.
- **N-063** · closed 2026-09-26, `2026-0926-2129-caret-offset-rebuild-n063` · raised `2026-0926-1928-indent-trim-fold-search-line-cap-v0.41.0`
  — `setPromptCaretOffset` (`spellpanel.go`) no longer walks the caret. It
  rebuilds the value: `SetValue(suffix)`, `MoveToBegin`,
  `InsertString(prefix)`, and the library's insert leaves the caret on the
  offset. Then `SetHeight(Height())` runs the one `repositionView`. The line
  count never changes, so the 10,000-line cap cannot truncate the re-insert.
  A caret to the end of 9,999 lines went from ~30s to ~10ms (1,000 lines:
  ~0.35s → ~1.6ms), and enter on a 20k-rune line is ~1.2ms. The view now
  also scrolls to a caret set deep in a wrapped row, which the walk's final
  `SetCursorColumn` left unrepositioned. Tests in `promptlimit_test.go`:
  `TestPromptCaretOffsetIsLinearInRows`,
  `TestPromptCaretOffsetKeepsTheValueAtTheCap`,
  `TestPromptCaretOffsetScrollsLikeTheWalk` (the old walk kept as oracle).
  The click path has the same cost and is raised as N-068.
- **N-065** · closed 2026-09-26, `2026-0926-2123-drop-picker-context-fill-and-triple-click-n065` · raised `2026-0926-2033-prompt-editor-double-click-word`
  — A triple-click selects the logical line (the whole wrapped paragraph,
  newline left out), and a drag after a double- or triple-click extends by
  whole words or lines, keeping the pressed span and flipping its anchor as
  the pointer crosses it (`promptClickCount`, `promptGrain`,
  `extendPromptSelByGrain` in `promptsel.go`). The count cycles 1 → 2 → 3 → 1,
  and the third press may drift within the first press's word. Tests:
  `TestPromptTripleClick*`, `TestPromptDoubleClickDragExtendsByWords`. README
  updated.
- **N-045** · closed 2026-09-26, `2026-0926-2015-hangup-sighup-race-n045` · raised `2026-0924-2029-notes-send-to-gonotes`
  — A bubbletea kill path race, not ours to fix upstream (still in v2.0.10).
  SIGHUP cancelled the program's context, and bubbletea's
  `shutdown(kill=true)` cancels the cancelreader but skips `waitForReadLoop`,
  then Closes its cancel pipe while the woken reader goroutine is still in
  `kqueueCancelReader.wait` calling `Fd` on it (cancelreader v0.2.2,
  `cancelreader_bsd.go:109` vs `:141`). SIGHUP now sets a flag and calls
  `p.Quit()`, the graceful path, which waits for the read loop first
  (`terminalWatch.start`, `hangup.go`). EOF/EIO keeps the kill, since its read
  loop has already ended. The report was captured with `GORACE=log_path=…`,
  not by teeing the pty. It reproduced only with `-cpu` > 1 on a loaded
  machine: 8 of 60 runs before the fix, 0 of 60 after.
- **N-025** · closed 2026-09-26, `2026-0926-1928-indent-trim-fold-search-line-cap-v0.41.0` · raised `2026-0915-1637-prompt-editor-paste-line-cap`
  — Edits past the 10,000-line limit are refused whole with a note, and
  never trimmed (`promptcap.go`). The limit had more roads than the paste:
  every SetValue edit (the column mode, enter, an inserted prompt) cut the
  prompt's own tail. Guards: `pasteFitsPrompt` (bracketed paste and the Cmd+V
  read, one caret or all; a replaced selection's breaks count as room),
  `newlinesFitPrompt` (enter, one caret or every caret), `insertSnippet`, and
  `beginEditRef`, which will not open a stored prompt already past the limit.
  `promptMaxLines` mirrors the library's unexported `maxLines`, pinned by
  `TestPromptMaxLinesMatchesTheLibrary`. README updated.
- **N-061** · closed 2026-09-26, `2026-0926-1928-indent-trim-fold-search-line-cap-v0.41.0` · raised `2026-0926-1520-next-card-and-target-fold`
  — The filter now searches the folded agents, and nothing unfolds. The
  folded panes are built into the picker, marked `folded`, as `queryOnly`
  rows, a new `listItem` flag: `fuzzyList.filter` lists them only while the
  query is non-empty. The More row is `browseOnly`, so it steps aside while
  a query is typed. `counts` totals what the current mode can list. Clearing
  the query folds them away again. The batch composer's "draft aims at a
  folded pane" check ignores folded rows. README updated. Test:
  `TestTargetFilterSearchesFoldedAgents`.
- **N-011** · closed 2026-09-26, `2026-0926-1928-indent-trim-fold-search-line-cap-v0.41.0` · raised `2026-0912-2234-carried-indent-and-release`
  — Answered yes: the upper line is trimmed. `promptCarriedIndent`'s second
  result is now `bare`, meaning only spaces stand left of the caret. A blank
  indented row and a caret inside an indent are both that one case, so enter
  moves those spaces down instead of copying them: `"  |  x"` becomes `""` /
  `"    x"`. The column mode does the same at a caret alone on its row. It
  cuts the row's head and keeps the text after it (`newlineAtCarets`).
  Tests: `TestPromptEnterInsideTheIndentLeavesNoTrailingSpaces`,
  `TestCaretsEnterInsideTheIndentLeavesNoTrailingSpaces`.
- **N-047** · closed 2026-09-26, `2026-0926-1840-dimmer-greys-and-next-list-backlog-record` · raised `2026-0925-1104-nextlist-context-menu`
  — A Next List row whose item has an open or frozen copy in the target
  backlog wears a green ⤓ after its value mark (`nextBacklogMark`). The page
  holds the set of such IDs (`nextPage.inBacklog`), filled by
  `nextBacklogIDs`, which does one pass over the store and reads each
  citation back with `nextCitedID`, the inverse of `nextItemCite`. The set is
  taken when the page opens, on `ctrl+r`, and from `rebuildList` whenever the
  page is up, so an Add or a send's record redraws the mark. The column is
  reserved on every row. A copy whose citation was rewritten is still not
  recognised; that limit is stated in the README. Tests:
  `TestNextListMarksItemsInTheBacklog`, `TestNextCitedIDReadsBackTheCitation`.
- **N-040** · closed 2026-09-26, `2026-0926-1840-dimmer-greys-and-next-list-backlog-record` · raised `2026-0924-1924-nextlist-send-value-levels-v0.36.0`
  — Answered yes: a Next List send leaves a done copy in the backlog.
  `recordNextSend` (`nextlist.go`) runs from `finishNextDrop` only on a
  successful drop. It marks an open copy of the item done if the backlog
  already holds one (`nextBacklogCopy`), and otherwise adds the item (value
  carried) and marks it done. A failed send, or an esc out of the picker,
  writes nothing, and having no backlog at all is not an error. The heading
  reads `N-014 dropped → … · recorded done in the project backlog`.
  `dropResultMsg` carries the whole `nextItem` in place of `nextID`.
  Tests: `TestNextListSendDispatches`, `TestNextListSendMarksAnOpenCopyDone`.
- **N-005** · closed 2026-09-26, `2026-0926-1840-dimmer-greys-and-next-list-backlog-record` · raised `2026-0912-2110-multi-caret-enter-paste-tab-indent`
  — `TestCaretsTakeTheLocalPasteboard` (`promptcarets_test.go`) drives the
  Cmd+V chord's local pasteboard road with the column mode on, under both
  `super+v` and `meta+v`, with `stubClipboard` in place of the pasteboard.
  It checks that one line per caret spreads (a trailing newline is dropped
  first), that a count mismatch pastes the whole text at every caret, and
  that an empty pasteboard is refused in words without ending the mode. It
  also checks that a local read never falls through to the OSC 52 request.
- **N-059** · closed 2026-09-25 · raised `2026-0925-1739-batches-menu-and-loop-default`
  — Released v0.40.0: both version files bumped, `chore(release): v0.40.0`
  tagged `v0.40.0` and pushed with the code. It carries the Batches page's
  right-click menu (the minor), loop as the default Deliver, the one-hour
  resume window (N-057), N-020, N-024, N-028, N-035 and the column-mode
  footer (N-007).
- **N-007** · closed 2026-09-25 · raised `2026-0912-2110-multi-caret-enter-paste-tab-indent`
  — The column-mode footer is 117 cells (was 128), so a 120-cell pane shows
  all of it. Two segments lost the word that restated the lead ("typing goes
  on every line"): `enter breaks each` → `enter breaks`, `←/→ moves them` →
  `←/→ move`. `ctrl+a/e line ends` stays word-for-word with the editor's
  footer. `TestCaretsFooterFitsA120CellPane` pins every segment at 120 and
  the line at ≤118, so a new key for the mode has to replace a segment.
- **N-035** · closed 2026-09-25, `2026-0925-1836-gofmt-and-autosave-view-row` · raised `2026-0924-1231-prompt-editor-autosave`
  — The list's View panel (`ctrl+l`) has a third row, **Autosave**. It is a
  stepper over off, 15s, 30s, 45s, 1m, 90s, 2m and 5m that wraps at both
  ends: `→`/space/click step longer, `←` shorter. A change is written to
  settings.json at once (`setViewAutosave`, which sets only that field, so
  ctrl+d's save never overwrites a hand edit), and the next form arms with
  it. Opening the panel re-reads the file, so a hand edit shows there and
  takes effect without a restart.
- **N-052** · closed 2026-09-25, `2026-0925-1836-gofmt-and-autosave-view-row` · raised `2026-0925-1315-multi-drop-batches-phase1`
  — `gofmt -l .` is empty. `ui.go` was only the form-stage field block's
  alignment. `promptcode.go` could not take a plain `gofmt -w`: its doc
  comment had ``` ``a ` b`` ``` in running prose, and gofmt reads a double
  backtick there as a quote and rewrites it to `“a ` b“`. The prose now
  points at the same example in the indented block below it, which gofmt
  leaves alone.
- **N-055** · closed 2026-09-25, `2026-0925-1821-composer-footer-and-view-labels` · raised `2026-0925-1344-batch-scheduling-phase2`
  — Once `batchBarTier` drops the hints (under 89 columns, not the 110 the
  item guessed), `batchFooterSegs` leads with the button chords as a legend
  for the row: `▶ alt+enter · ◷ ctrl+s · ☰ ctrl+k · ✕ esc`. The focused
  region's keys follow in the width left. The legend is 41 cells where the
  worded form was 60, so `space pick` still fits at 60 columns. Wide panes
  are unchanged.
- **N-037** · closed 2026-09-25, `2026-0925-1821-composer-footer-and-view-labels` · raised `2026-0924-1802-code-highlight-and-next-list-seed`
  — The `viewContent` comment now says what lipgloss v2 does (a style closed
  at each break and reopened on the next line). It also no longer calls
  this the list badges' hazard, which is style nesting, not wrapping. The
  appended lines are styled now: `⚙ session:` and `📎 n attached:` are dim
  labels, and `(missing — will not be sent)` is in the error hue, pinned
  across a wrap by `TestViewMarksWhatItAppends`.
- **N-028** · closed 2026-09-25, `2026-0925-1808-title-undo` · raised `2026-0915-1836-prompt-editor-undo-v0.32.0`
  — The title has its own undo/redo history (`titleUndo`), a second
  `promptUndo` fed by the same commit point (`recordUndo`), as the item said
  it should be: a second stack, not a share of the prompt's. `undoForm` /
  `redoForm` send the chords to the focused field's history. It coalesces by
  word as the prompt does. `ctrl+u` / `ctrl+k` are each a step of their own.
  The annotation bar and the flag's note keep none, and say where undo works.
- **N-024** · closed 2026-09-25, `2026-0925-1802-long-line-caret-hop` · raised `2026-0915-1637-prompt-editor-paste-line-cap`
  — The premise was off: `SetValue` was cheap. The time went to
  `setPromptCaretOffset`, which walked to the caret's row one *display* line
  at a time. Each step re-hashed the whole row in the library's wrap memo, so
  the cost was quadratic in a long row's length. It now hops a logical row
  per step (`CursorEnd`, then `CursorDown`), keeping the display-line walk as
  a backstop. Enter on a 20k-rune line went from ~140ms to ~1.5ms. Undo/redo,
  indent, line moves and the column mode use the same walk and got faster
  too.
- **N-020** · closed 2026-09-25, `2026-0925-1757-scheduled-drop-agent-gate` · raised `2026-0913-1932-existing-pane-session-settings`
  — A scheduled existing-pane drop now checks, when it fires, that the pane
  still runs an agent and not just that it still exists
  (`scheduledPaneAgent`, `drop.go`). It uses the same `isDropAgent` rule the
  picker applies. A pane whose agent has exited is marked Missed with
  "the scheduled pane's agent has exited — send manually". The live agent
  label replaces the one saved with the schedule, so `/model` and `/effort`
  are gated on what runs at fire time. Scheduled batches get the same check.
  `paneSetupCommands` now also withholds `/clear` when no agent is detected,
  as a backstop for any caller that builds a target by hand.
- **N-057** · closed 2026-09-25, `2026-0925-1749-loop-resume-window` · raised `2026-0925-1409-batch-loop-phase3`
  — A resume window: a loop whose heartbeat is over an hour old
  (`loopResumeWindow`) is stopped with the reason instead of resumed
  (`loopLapsed`, `expireLoop` in `adoptLoops`), in a manager outside cats too.
  The driving manager's own beat lapsing (a laptop asleep with it open) ends
  it the same way on its first tick back, so which manager wakes first never
  changes the outcome; a pane.list answer in flight across the sleep is not
  judged. The paused record view says until when it can still be picked up.
  ⧉ Duplicate goes on.
- **N-054** · closed 2026-09-25, `2026-0925-1739-batches-menu-and-loop-default` · raised `2026-0925-1344-batch-scheduling-phase2`
  — The Batches page's right-click menu (`batchmenu.go`, on `menuBox`): the
  page's row actions on the batch pointed at — ✎ Edit… (a plan) / ☰ Open
  record, ⧉ Duplicate…, ✕ Unschedule / ■ Stop (a running loop), ✖ Delete
  record… with the page's two presses (the second reads ✖ Confirm delete).
  ＋ New and ← Back stay on the bar. The menu carries the batch's ID and
  re-reads the rows before a press, because a running batch's progress
  re-sorts them under an open menu. Its refusals are the chords' own words
  (`unscheduleWhy`, `deleteWhy`, now shared).
- **N-051** · closed 2026-09-25, `2026-0925-1739-batches-menu-and-loop-default` · raised `2026-0925-1315-multi-drop-batches-phase1`
  — Found done: `dc7cce5 chore(release): v0.39.0` and tag `v0.39.0` are on
  origin. It shipped batches phases 1–3 and the hover card's done stamp.
- **N-014** · closed 2026-09-25, `2026-0925-1448-hover-card-done-stamp` · raised `2026-0913-1813-done-stamp-v0.31.0`
  — Decided yes. The compact form on the row was not enough, because it is
  the row's last mark and the first thing a narrow pane cuts off (a titleless
  prompt's name alone runs to 60 cells). The card now leads its fields with
  `Done    2026-09-13 18:13 CDT`, the prompt view's full stamp. There is no
  row when there is no stamp, and a stamped title-only done todo now earns a
  card. The format moved into `formatDoneStamp` (`schedule.go`), which the
  view, the card and the bundle share.
- **N-050** · closed 2026-09-25, `2026-0925-1409-batch-loop-phase3` · raised `2026-0925-1315-multi-drop-batches-phase1`
  — Batches phase 3, the loop (`batchloop.go`). One prompt at a time, the next
  when the pane goes working → idle (judged per poll by the pure
  `loopRunner.judge`; blocked counts as working). Same session or fresh each;
  the between command (3s with no *working* = instant; after the last too);
  pause, max wait, on fail stop or skip. `Next` written before each send; the
  record carries its driver (pid + heartbeat) and a manager reopened mid-loop
  takes it over by swap and resumes. ■ Stop on the page. The dropping guard is
  held only while typing. `performDropAt` returns the pane and branch, which
  `BatchRun` now records. The plan's "Phase 3 as built" lists the departures.

- **N-049** · closed 2026-09-25, `2026-0925-1344-batch-scheduling-phase2` · raised `2026-0925-1315-multi-drop-batches-phase1`
  — Batches phase 2, scheduling. The composer's When row (empty = now,
  otherwise `parseScheduleTime`, with the time it comes to shown beside it)
  and ◷ Schedule (`ctrl+s`), the one that doesn't apply greyed and refusing in
  words. `fireDueBatches` on the schedule tick, after `fireDueSchedules`:
  grace, *missed* with a reason, claim by compare-and-swap (`swapBatch`), the
  backlogs re-read at fire time, a running-pane target re-checked. Enter on a
  scheduled, missed or unscheduled batch edits it in the composer, saved back
  under the same swap; ✕ Unschedule (`ctrl+u`) keeps it as a plan. List rows
  wear `⧉ HH:MM` while their prompt sits in a scheduled batch. The plan's
  "Phase 2 as built" section lists where it departs from the design.
- **N-042** · closed 2026-09-24 · raised `2026-0924-1939-nextlist-hover-card`
  — Released v0.37.0 (tag `v0.37.0`). It ships the notes drop target, redo,
  the Next List hover card, the switch-confirm fix, the footer's trimmed
  tail, and the bundle's done stamp.
- **N-030** · closed 2026-09-24, `2026-0924-2029-notes-send-to-gonotes` · raised `2026-0922-0943-info-annotation`
  — An info prompt's Send (shift+enter, the form's ✉ Send, the menu row that
  now reads ✉ Send to notes) files it in the notes plugin rather than
  refusing. `notes.go` finds the pane by `plugin_type == "notes_mgr"` in
  `pane.list`, preferring this workspace, and pastes a `<!-- cats-note v1 -->`
  envelope (JSON-quoted YAML frontmatter, then the prompt) with Submit off,
  then focuses the pane. The result rides `dropResultMsg{toNotes}`, so it is
  marked done like a drop. With no notes pane open, the refusal names both ways
  out. The intake contract was settled with the user: a paste into the pane
  rather than an inbox dir or a CLI, because the pane's process already owns
  the store. gonotes `08eb409` is the receiver (`tui/intake.go`), which opens
  an unsaved form. Schedule still refuses info prompts. Shipped in v0.37.0.
- **N-013** · closed 2026-09-24, `2026-0924-2019-bundle-done-stamp` · raised `2026-0913-1813-done-stamp-v0.31.0`
  — `bundleTodoNote` (`bundle.go`) now writes `done 2026-09-24 14:05 CDT`,
  the prompt view's full stamp with the zone, and plain `done` when there is
  no stamp. It also fixes a bug found along the way: since `5e14beb` every
  prompt without a priority rendered as "none priority", because the note
  tested `priorityLabel`'s output rather than the level. Shipped in v0.37.0.
- **N-029** · closed 2026-09-24, `2026-0924-2013-form-footer-tail` · raised `2026-0915-1836-prompt-editor-undo-v0.32.0`
  — The form footer's tail is cut to what nothing else teaches: `ctrl+l
  spelling · right-click menu · alt+↑/↓ move line · cmd+d dup line`. The
  prompt library, undo and redo left it, because their right-click menu rows
  print their chords. `cmd+d` is named only under `kbEnhanced`. The full line
  went from 244 cells to 207 (`TestFormFooterTailFitsAWidePane`). Shipped in
  v0.37.0.
- **N-018** · closed 2026-09-24, `2026-0924-2007-redo-and-switch-confirm` · raised `2026-0913-1932-existing-pane-session-settings`
  — `/model` mid-conversation does ask. Claude Code 2.1.282 raises *Switch
  model?* / *Change effort level?* when the cache is warm and the switch
  changes something, and the next Enter answers it, so a Clear-off drop's
  prompt was lost. `applyPaneSetup` (`panesetup.go`) now watches for the
  dialog after each command and presses Yes. The status line says so, and a
  PreModelSwitch hook's ask stops the drop instead (`c68084d`). Shipped in
  v0.37.0.
- **N-019** · closed 2026-09-24, `2026-0924-2007-redo-and-switch-confirm` · raised `2026-0913-1932-existing-pane-session-settings`
  — Premise corrected: in Claude Code 2.1.282, `/effort xhigh` on a model
  without xhigh no longer errors. It is accepted, and the request runs at high
  (`max` likewise). A model-aware check was declined, because the capability
  table is Claude Code's, partly served at runtime, and a copy would go
  stale. The README's session options section says what happens.
- **N-027** · closed 2026-09-24, `2026-0924-2007-redo-and-switch-confirm` · raised `2026-0915-1836-prompt-editor-undo-v0.32.0`
  — Redo. `promptUndo.redo` (`promptundo.go`): undo moves the state it
  leaves onto it, `redoPrompt` moves it back, and the next change to the text
  clears it (a caret motion does not). The chords are `shift+cmd+z`,
  `ctrl+shift+z` and `ctrl+y`, and ↷ Redo sits under ↶ Undo on the context menu
  (`af86f25`). Shipped in v0.37.0.
- **N-036** · closed 2026-09-24, `2026-0924-1924-nextlist-send-value-levels-v0.36.0` · raised `2026-0924-1802-code-highlight-and-next-list-seed`
  — Release the code highlighting. Shipped in v0.36.0 (tag `v0.36.0`),
  together with the Next List send and the value levels.
- **N-032** · closed 2026-09-24 · raised `2026-0922-1601-ced-not-a-drop-target`
  — Release the ced fix. Shipped as v0.33.1 (`99b6e01`, tagged).
- **N-031** · closed 2026-09-24 · raised `2026-0922-1601-ced-not-a-drop-target`
  — Editor flag on the wire (`Editor bool` on `PaneMeta`) so cats-todo can
  follow the user's `editor.agents`. Overtaken by cats' `plugin_type`, read
  since v0.33.1 (`636999a`): `isDropAgent` (`context.go`) trusts it, and
  `editorAgents` survives only as a fallback for a cats older than
  `plugin_type`.
- **N-010** · closed 2026-09-24 · raised `2026-0912-2125-tab-stops-and-skill-fixes`
  — Cut v0.30.3. Tag `v0.30.3` exists.
- **N-004** · closed 2026-09-24 · raised `2026-0912-2110-multi-caret-enter-paste-tab-indent`
  — Settle the versioning rule (minor for a feature, patch for a fix or a
  refinement). Done in `2026-0912-2125-tab-stops-and-skill-fixes`: the dev
  skill now states the practice, with precedents.
- **N-003** · closed 2026-09-24 · raised `2026-0912-2110-multi-caret-enter-paste-tab-indent`
  — The dev skill said `.claude/` is gitignored, but `.claude/skills/` is
  tracked. Corrected in `2026-0912-2125-tab-stops-and-skill-fixes`.
- **N-002** · closed 2026-09-24 · raised `2026-0904-1933-resyncing-the-socket-envelope`
  — `internal/integration` (the `CATS_PANE_ID` sliver) not yet examined
  against cats. Checked while seeding: its one constant, `CatsPaneIDEnvVar =
  "CATS_PANE_ID"`, matches cats' `internal/integration/integration.go`.
- **N-001** · closed 2026-09-24 · raised `2026-0904-1933-resyncing-the-socket-envelope`
  — Fold the `SocketNone` fix into the next release's notes rather than
  cutting a release for it. Overtaken: every release since, from v0.30.0 on,
  includes it.
