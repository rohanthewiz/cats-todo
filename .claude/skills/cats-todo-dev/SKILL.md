---
name: cats-todo-dev
description: "Working on the cats-todo codebase itself (this repo): architecture and file map, the contracts that must stay in lockstep with cats (control-socket vocabulary, palette, ready probes), the todos.json compatibility rule, key-chord ownership, how tests drive the Bubble Tea model, the README-as-spec and session-doc habits, commit style, and the two-file version bump for a release. Use for any feature, fix, refactor, or release in cats-todo."
---

# cats-todo — developing the tool

cats-todo is a single-`main`-package Go TUI (Bubble Tea **v2**: `charm.land/bubbletea/v2`,
`charm.land/bubbles/v2`, `charm.land/lipgloss/v2` — not the old `github.com/charmbracelet/*`
v1 imports). It is a cats plugin; ported from herdr-todo. For *using* the tool, see the
global `cats-todo-prompt-backlog` skill; this one is for changing it.

```bash
go build -o bin/cats-todo . && ./bin/cats-todo      # build + run in this pane
go test ./...                                        # ~3s; run before every commit
catctl plugin link .                                 # dev mode: cats launches this checkout's bin/
```

Drops need a live cats server (`CATS_CONTROL_SOCKET`); outside cats the manager still
edits backlogs, so most UI work can be exercised in any terminal. `.cats-todo/` is
**gitignored** (dogfood scratch), `bin/` too. `.claude/` is ignored as `.claude/*`
**except `.claude/skills/`**, which is tracked so this skill travels with a clone —
edits to it show up in `git status` and belong in a commit; `settings.local.json`
and the rest stay local.

## File map

| File | Owns |
|---|---|
| `main.go` | argv dispatch (`add`, `init`, `__complete`, `-p/-g`, `version`, `help`); the `version` const |
| `ui.go` | the Bubble Tea model: `uiStage` (list, form, confirm, view, drop picker, images, schedule, export, session/view/spelling panels…), `Update` per-stage `update*` funcs, `View`, footers, button rows, `paneTitle()` (the mux scrapes `todo (N)` from it for the paw badge) |
| `store.go` | `Todo`, `store` (load/save/add/move/setDone/setFrozen…), root resolution (`findProjectRoot`, `projectTodosPath`, `globalTodosPath`) |
| `fuzzylist.go` | reusable fuzzy-filtered list used by the todo list *and* the drop picker; grouping, headings, priority lens |
| `drop.go` / `client.go` / `launch.go` | performing a drop (`performDropAt` also reports the pane and worktree branch it landed in — `dropLanding`); `deliverPrompt` picks typed or pasted, `pastePrompt` is the paste road (with `pasteAsk`); cats control-socket client (`pane.list`, `tab.create`, `pane.wait_for_output`, `pane.send_input`, `pane.send_keys` — `sendKeys` turns an old server's "not supported" into `errNoSendKeys`), `waitForAgentReady`, `claudeReadyProbes` |
| `typing.go` | typed delivery (N-072 (a)): `typesKeys` (the rule — prose into a claude pane; not `/…`, a leading `!` (bash mode), control chars, other agents), `typeBatches` (≤ `typeChunk` 64 keys per call, newlines as shift+Enter, CRLF folded, tabs as 4 spaces), `guardLoneKey` (a one-rune message gets a leading space so Claude Code's one-key survey questions don't take it as an answer — N-096), `typeText` (paced `typeGap` 10ms, then Enter), `deliverLine` (a loop's between command: typed, or pasted bare) |
| `panesetup.go` | `applyPaneSetup`: submits the pane setup commands to an existing pane — `/clear` only, since a typed `/model X`/`/effort X` saves the user's default (N-070) — and keeps the watch for Claude Code's mid-conversation *Switch model?* / *Change effort level?* confirm (a PreModelSwitch hook's ask stops the drop instead); `paneDriver` (send_input, send_keys, wait_for_output, capture) |
| `modelpick.go` | the model/effort road for a running claude pane (N-079): `pickSessionOnly` opens the bare `/model`, reads the picker off `capture` after every key (`parsePicker`: ❯ focus, ✔ current, `↓`/`… +N` more, the effort word, the footer), reads every row (`Home`, then past each window) and finds the target (`pickerLabelFor`/`pickerRowFor`: alias = family's first row, `claude-x-5-5` = *X 5.5*), walks effort one press at a time, presses the session-only key (`sessionOnlyKey`: `s`, or what `keybindings.json` moved it to — refuses when unsure), then reads the result below the `/model` echo (`readOutcome`). Never Enter while the picker is up; every refusal is Esc first. Gated by `paneSetsModelEffort` (session.go, on); `paneSessionPick` says what it sets |
| `runson.go` | the drop picker's "runs <model> · <effort> (source)" segment: `newSessionRunsOn` (drop flags, then `claudeDefaults` — `$ANTHROPIC_MODEL`/`$CLAUDE_CODE_EFFORT_LEVEL`, settings `env` blocks, `model`/`effortLevel` across managed → local → project → user; a worktree skips local), `paneRunsOn` (`paneSessionPick` over cats' `agent_model`, split by `splitAgentModel`; the context fill kept after) |
| `worktree.go` | "on a new worktree" drops (`todo/<slug>-<4hex>` branches via cats) |
| `session.go` | `SessionOpts`, normalizers (`normalizeModel/Effort/Permission/Finish/Review`, `foldOption`), launch flags, prompt wrapping |
| `annotations.go` | the `annots` set, the `annotSlot` table (priority, low-hanging fruit, value, info, the ⚑ flag and its note), `trimAnnotColumns` |
| `value.go` | the value level (low — the default, `""` — / medium / high): `valueLevel`/`setValueLevel` (high stays on the old `highValue` key, medium on `value`, low writes nothing), `normalizeValue`, `valueMarkFor` (🔷 ◆, and ◇ for the controls only — shared with the Next List) |
| `annotbar.go` | the form's segmented annotation bar between title and prompt: Quick-win checkbox │ Value radios │ Priority radios │ Info, Flag; eight width tiers down to a bare 23-cell one |
| `priority.go` | `normalizePriority`, labels, rank; none = `""` (levels: none/high/critical) |
| `schedule.go` | parse `15:30` / `in 2h` / `tomorrow 9:00`; `Schedule` ⇄ dropTarget |
| `cli.go` | `add` flags (incl. `expandSessLoad`, `optString`, `stringList`) |
| `init.go` | `init [-f] [--post-install]` with the show-then-ask overwrite guard |
| `complete.go` | `__complete` protocol for `catctl completion` |
| `notes.go` | an info prompt's Send → the notes plugin: `pickNotesPane` (pane.list, `plugin_type == "notes_mgr"`, own workspace first), `notesEnvelope` (the `<!-- cats-note v1 -->` + JSON-quoted frontmatter contract; receiver is gonotes `tui/intake.go`), `startNotesSend` → a `dropResultMsg{toNotes}` so success marks done like a drop |
| `export.go` | Export-to-project picker: cats workspaces (pane.list ⋈ workspace.list), other backlog, cdx recents, folder browser |
| `images.go` / `clipboard.go` | attachments copied into `images/<id>/`; macOS pasteboard |
| `filepick.go` | `@` file picker in the editor (borrowed from cdx, file-level) |
| `promptsel.go` | text selection inside the textarea; double-click → word, triple → line (`promptClickCount` counts presses on the caret offset, `promptWordSpan`), and a drag after either extends by that unit (`promptGrain`, `extendPromptSelByGrain`) |
| `promptmenu.go` | the editor's right-click context menu — rows, hit-testing, the lipgloss-compositor overlay |
| `promptsplit.go` | ✂ Split into prompts (`alt+x` — `ctrl+x` is cut): the markdown-list parser (`bulletBlock`) and one backlog prompt per bullet |
| `promptsort.go` | ⇅ Sort lines: items when it is a list (markers stay, bodies move), plain lines otherwise |
| `promptcarets.go` | ⌶ Caret on every line: the column mode, its goal column, and its caret paints |
| `promptmove.go` | `alt+↑/↓` moving the caret's line or the swept block |
| `promptundo.go` | ↶ Undo (`cmd+z`/`ctrl+z`) and ↷ Redo (`shift+cmd+z`/`ctrl+y`): the per-session history and its redo stack (cleared by the next real edit), its coalescing rule, and the commit point `Update` calls (`route` is the old `Update` body); the title keeps a second history of the same type (`titleUndo`), and `undoForm`/`redoForm` pick by focus |
| `autosave.go` | the form's timed autosave (45s default, `autosaveSeconds` in settings.json): throttle timer (generation-guarded tick), `formSig` change detection, the add→edit switch, and cancel's revert |
| `nextlist.go` | the Next List page (`stageNextList`): parses `ai_docs/todo/next-list.md` (Open + Validate + Roadmap, `nextListedSections`/`nextListed`; the heading counts Validate as `to validate`), one-run-of-text rows cut to the pane, ✚ New prompt → prefilled add form (`beginAddWith`), ✉ Send → the drop picker with an unsaved prompt (`sendFromNext`, `finishNextDrop`), ↻ Refresh |
| `nextedit.go` | the Next List's one write path: `moveNextItemText` splices an item by ID between sections of the file as it is now (among Open, Validate and Roadmap verbatim, in ID order — `nextDest` iota indexes `nextSectionOrder`, so the two stay in file order; Closed on top / Non-goals in ID order as `· closed\|declined <date> · raised` records with a `— note` body, the item's text when there is no note; a missing section created in place — Validate directly below Open), `moveNextItemFile` re-reads and writes via temp + rename |
| `nextmove.go` | the page's side of those moves: `ctrl+t` ✓ Close as done…, ◎ Move to Validate / ⇡ Move to Open (menu only, `validateNextItem`), `ctrl+f` ⇣ Move to Roadmap / ⇡ Move to Open, `ctrl+x` ⊘ Mark as non-goal… — the two one-press rows are toggles against Open, so every listed section reaches every other; `nextNotePad` (the ⚑ pad's shape: modal, menu-anchored or centred) asks for the record's words; `moveNext` writes, closes an open backlog copy on Close, re-reads and moves the highlight to the `neighbour` |
| `nextmenu.go` | the Next List's right-click menu (`nextMenu`, on `menuBox`): it makes a backlog prompt from the item — draft form (± ⚙ Session / ◫ Images panel), ✉ Send unsaved, ◷ Schedule (add or reuse, then the list's scheduler), ⤓ Add in one press with a mark (`nextMenuAddMark`), value carried from the file; `nextBacklogCopy` (an open prompt starting with `nextItemCite`) greys the Add rows; ⧉ Copy ID / as prompt |
| `nexthover.go` | the Next List's hover card (none while ☑ Soft wrap is on — the text is already drawn): `nextHoverMotion`, `nextCardLines` (ID · section, ≤5 text lines, value · raised — 7 rows max); shares the list card's state (`m.hover`/`hoverPend`, whose `stage` keeps a dwell on its own page) |
| `batch.go` | a batch (several prompts dropped as one unit): `Batch`/`BatchItem`/`BatchRun`, `batchStore` (`batches.json` beside `todos.json`, store's reload-then-write discipline), `overlaySession` (batch options win per field), `overriddenFields` (the ✱), `combinedPrompt`; the states (scheduled / missed / unscheduled are plans, `editable`; running / done are history), `swapBatch`/`takeBatch` (every change to a plan is a compare-and-swap on state + `At` — the claim rule), `batchWatch` (stat-keyed read cache for the tick and the list's ⧉ marks), `pendingRefs` |
| `batchcompose.go` | the composer stage (`stageBatchCompose`): Pick pane (backlog / Next List tabs, `fuzzyList.checkboxes`), Batch pane (order, drag, A→Z once), settings (name, deliver — all at once / one prompt / loop, the loop's five rows shown only for a loop via `setRows`, target via the picker's `pickForBatch`, ⚙ via `sessForBatch`, When — empty = now, else `parseScheduleTime`), `batchGeom` (the one layout both the view and the pointer read), `dropBatch` / `scheduleBatch` (the When row greys whichever does not apply), `bc.edit` (the record being edited; `saveEdit` swaps against it and moves it between files when its scope changes) |
| `batchhover.go` | the composer's Pick pane hover card: `batchHoverRow` (the Pick pane's rows minus the checkbox cells — no card on `[ ]`/`[x]`), `batchHoverMotion`/`batchHoverDwell` (hoverMotion's twin; armed with `stage: stageBatchCompose`), `batchCardFor` (backlog card for a prompt, `nextItemCard` for an item); the stage asks for all motion |
| `batchconfirm.go` | the dialog ▶ Drop now opens (`askDropBatch`): the batch's whole flow in sentences, built by `batchFlowSummary` from the delivery's own functions (`overlaySession`, `launchArgs`, `paneSetupCommands`, `postamble`, `loopFinishText`) so it cannot describe a flow that won't run; modal on the composer's stage (`bc.confirm`), composited over its frame; confirm goes through `dropBatch`, which re-checks everything |
| `batchrun.go` | delivering a batch: one ordinary `performDrop` per step, chained through `batchStepMsg` under the `m.dropping` guard; the record is written before the first step and after each. `startBatch` is shared by the composer (`launchBatch`) and `fireDueBatches` (the tick, after `fireDueSchedules`: grace, missed, claim via `swapBatch`, backlogs re-read, a batch open in the composer skipped; a fired batch's steps go through `performScheduledDrop` for the pane re-check) |
| `batchloop.go` | the loop delivery: `LoopOpts` / `LoopProgress` (next, phase, watched pane, owner pid + heartbeat), the `loopRunner` per batch in `m.loops`; the tick's `pane.list` poll (`loopPollMsg`) judged by the pure `loopRunner.judge` (working → idle; blocked = working; never-started 45s, no agent 10s, pane gone, max wait fail); sends (`loopSentMsg`) take `m.dropping` only while typing; Next written before each send; every record write is a `swapBatch` (`loopWrite`, a lost one stands the runner down); `adoptLoops` takes over loops whose owner is dead or stale, within `loopResumeWindow` (an hour) of the last heartbeat — past it `expireLoop` stops them, and a runner whose own beat lapsed (sleep) stops too; `stopLoop`; same-session finish lifted into one message (`loopFinishText`) |
| `batches.go` | the Batches page (`stageBatches`: ＋ New, ⧉ Duplicate, ✕ Unschedule — ■ Stop on a running loop, ✖ Delete on a second press; running, then scheduled soonest first, then newest first) and one batch's record (`stageBatchView`, with the loop's options, where it stands, `Why`, and each run's pane/branch/`Stalled`); enter on a plan opens `composerFromBatch(b, true)` instead; `beginBatches` is the list's `ctrl+k` |
| `batchmenu.go` | the Batches page's right-click menu (`batchesMenu`, on `menuBox`): ✎ Edit… / ☰ Open record, ⧉ Duplicate…, ✕ Unschedule / ■ Stop, ✖ Delete record… (two presses: arms, then ✖ Confirm delete); carries the batch **ID**, and `focusBatch` re-reads the rows and re-highlights it before running the chord's own function, since the rows re-sort under an open menu; refusals are the chords' (`unscheduleWhy`, `deleteWhy`) |
| `promptcode.go` | code in a prompt: `promptCodeSpans` (inline backtick spans + ``` fences, one span per line), the editor's code paints on the selection/spell overlay, the view's pre-wrap styling |
| `softwrap.go` | ☑ Soft wrap (`alt+z`, flush right on the editor's toolbar and the Next List's bar — `rightAlignLast`/`writeChipsAt`): the editor's unwrapped mode is the textarea widened to `noWrapWidth` (2048) and cropped to the box (`cropPromptLine`, escape-preserving — `ansi.Cut` drops the style), `promptXOff` kept on the caret by `followPromptCaret` (Update's last step), clicks shifted by `promptTextX`; the Next List's wrap is `listItem.more` continuation lines + `fuzzyList.maxLines` (a line-counted window); prefs `softWrap` (default on) / `nextListSoftWrap` |
| `listwrap.go` | the prompt list's ☑ Soft wrap (`alt+z`, chip flush right on the list bar — `actionWrap`): `wrapListItem` turns a built row into title + the whole prompt as `more` lines (`moreDesc`: drawn in the desc grey), `listWrapPrompt` keeps line breaks and indent, `listNameCol` measures the room, cut to `listWrapLines()` so a row never outgrows the line window (`sizeListWindow` switches to `maxLines`); a resize re-wraps (`applySizes`); no hover card while on; the chip is `yieldsFirst` (`listSoftWrapAction`): at `tierLeanHints` it is ☑ alone so the actions keep their chords at 120, and the footer names `alt+z` (`barTeachesWrap`); pref `listSoftWrap` (default off) |
| `wheel.go` | the mouse wheel on every windowed list (backlog, Next List, Batches page, composer — Pick pane or Batch pane by pointer X, `scrollBatchPane` for the latter's own `top` — `@` files, snippets, the drop picker, the spelling panel, the import picker, the export picker): `tea.MouseWheelMsg` → `fuzzyList.scrollBy` (moves `top` a row, drags the cursor only if it fell off; no `ensureVisible` after, whose heading rule would undo a step), clamped by `maxTop`; swallowed under a menu, a note pad, the drop dialog or a drag. The drop picker's window is fitted by `sizeTargetWindow` (ui.go) inside `buildTargetsFor`, so every road into the picker is covered, and again by `applySizes`. The spelling panel's line window is fitted by `sizeSpellWindow` (spellpanel.go) on open and in `applySizes`. The import picker's by `sizeImportWindow` (import.go) in `beginImport`, `applyPeers`, `applySizes` and `backToImport` (the return from the file browser / host prompt). The export picker's by `sizeExportWindow` (export.go) in `startExportSubject`, `applyPeers`, `applySizes` and `backToExport` (the return from the folder browser / host prompt) |
| `promptlines.go` | the sweep → whole-rows arithmetic those four share |
| `spell.go` / `spellpanel.go` / `internal/spell` | spell check + panel; `internal/spell` is the prose tokenizer (`Check`) over `github.com/rohanthewiz/spell` (SCOWL + `extra.txt`, Suggest, user files — shared with ced; fix word lists / ranking there, then bump) |
| `settings.go` | `~/.config/cats-todo/settings.json` (`spellcheck`, `orderByPriority`, `showFrozen`, `autosaveSeconds`) |
| `styles.go` | the palette (see lockstep below) and lipgloss styles |
| `context.go` | where we're running from (`RunContext`, `CATS_PANE_ID`, cwd) |
| `internal/ctlproto`, `internal/integration` | client-side copies of cats' socket envelope / env contract (the vocabulary is imported: `cats/wire`) |

## Contracts that must not drift

1. **`todos.json` compatibility.** Every field added to `Todo` (or `SessionOpts`) is
   `omitempty` with a zero value meaning "default", so an untouched backlog stays
   byte-identical and an older binary ignores the key. `done` and `frozen` are
   mutually exclusive (open / frozen / done = the three list groups). Array order is
   the user's order — never sort the file; sort only as a lens in the list.
   Annotations (`priority`, `fruit`) are one set, edited and saved together
   (`annots`, `store.setAnnots`); a new mark is a field on `Todo`, a field on
   `annots`, a line in its three methods and an entry in `annotSlots`. The row
   reads badge → annotations → name, and the annotations are **packed**: only the
   marks a row wears, in slot order, one space apart, so an unmarked row spends
   nothing. No reserved widths, so every slot's glyph must be distinct.
2. **Two-place version bump.** `const version` in `main.go` **and** `version =` in
   `cats-plugin.toml` must match (the title chip shows it). **A release is all four
   steps:** bump both, commit `chore(release): vX.Y.Z`, create an annotated tag
   `vX.Y.Z` on that commit (subject `vX.Y.Z — <one-line summary>`, as v0.29.0 has), and
   push the code **and** the tag (`git push origin main vX.Y.Z`). A bump commit
   without its tag and push is not a release; some older ones (e.g. v0.30.2) skipped
   the tag, and that is not the rule. Bump the **minor** when the release brings a new
   capability (a mark, a panel, a mode, a drop target). Bump the **patch** for a fix,
   or for a small refinement of something already shipped — even when the commit is
   typed `feat`: a changed or added chord, a menu row swapped, an existing mode
   learning a key. Precedents: v0.17.1 (typing replaces a selection), v0.24.1
   (`shift+enter` saves), v0.30.1 (⚙ Session… replaces View), v0.30.2 (enter, paste
   and tab in the column mode), v0.31.1 (an existing-pane drop applies the todo's
   model/effort — new code, but a fix: settings a user configured were expected to
   apply, so honouring them is correcting a surprise, not adding a feature). When a
   release mixes both, the new capability wins.
3. **Lockstep with cats** (`~/projs/go/cats`):
   - The §7 vocabulary is **imported, not copied**: `github.com/rohanthewiz/cats/wire`
     is a public stdlib-only leaf package, and `go.mod` pins the revision of the
     contract this build speaks. Keeping up with a protocol change is
     `go get github.com/rohanthewiz/cats@<rev> && go mod tidy`; the compiler then
     names anything that moved. Never redeclare a wire type locally.
   - `internal/ctlproto/{client,proto}.go` and `internal/integration` are still
     mirrors, because they live under cats' `internal/` — when they change there,
     copy the change over rather than inventing local names. The re-sync is a
     literal `cp` of cats' two files, then re-apply the comment retargeting the
     package doc describes (`app.Cmd*`/`app.ReadResult`/`app.CommandNames` →
     `wire.…`; `app.Dispatcher` → "the server's dispatcher", since that one is
     not in `wire`). Code identical, prose local. cats' `server.go` and
     `stream.go` do **not** come over — they need cats' `internal/app`. Last
     synced 2026-09-04 against cats `3da85b2`.
   - `styles.go` palette = cats' built-in green theme (now `internal/theme/builtin.go`
     in cats; the comments/README still say `internal/config defaultColors`). Only the
     grey ramp (`colMuted/Dim/Faint`) is ours. `colTodo` (#f0dfa0) is cats' `todo` hue;
     amber `colWarn` is reserved for fuzzy-match highlights.
   - `claudeReadyProbes` (`client.go`) track Claude Code's banner/footer strings. A
     stale list silently costs every new-session drop the full 12s timeout — when
     drops go slow, capture a startup and re-check this first. Keep probes
     version-agnostic (`"Claude Code v"`), with real spaces.
   - `typeChunk`/`typeGap` (`typing.go`) track Claude Code's paste guess: one
     burst of ~1000 typed chars became `[Pasted text #N]` (700 did not;
     2.1.318). If typed drops start showing up as pasted, re-measure with
     `catctl type`/`keys` against a dev catway and shrink the chunk.
   - `switchConfirmPattern`/`switchHookMarker` (`panesetup.go`) track the
     strings of Claude Code's switch confirm (checked against 2.1.282, and
     live through the picker on 2.1.318). A stale pattern fails quietly the
     old way: the dialog eats the prompt of a Clear-off drop that sets a model
     or an effort. Re-check them against the binary (`strings` on
     `~/.local/share/claude/versions/<v>`, search `Switch model?`) when
     Claude Code changes the dialog.
   - `modelpick.go` tracks the `/model` picker as 2.1.318 draws it: the
     `Select model` header, `❯ N.  Label ✔` rows, `… +N models`, `<Level>
     effort`, the footer's `use this session only`, the result `Set model to …
     for this session only` / `… and saved as your default` under the
     `❯ /model` echo, and the Fable consent title `Switch to Fable?`. A stale
     one fails safe — the drive refuses with Esc and the drop says why — but
     every drop that sets a model then fails. Re-check against a capture of a
     live picker (`catctl capture`) and the binary (`modelPicker:thisSessionOnly`).
4. **Refuse in words.** Anything the UI won't do (drag while filtered or in priority
   order, drop/schedule a frozen prompt, send an empty prompt, export into the same
   backlog) says why in the status line — never silently no-op.
5. **Mouse reporting only on screens with something to click** (list, pickers,
   form buttons); the prompt view leaves terminal text selection alone.
6. **Button rows shrink, never wrap or drop a chip** (chords → words → gaps → bare
   glyphs); the footer then names every chord the chips stopped teaching.
7. **Nothing binary over the wire** — attachments are delivered as absolute paths
   appended to the prompt; missing files are omitted, not sent.
8. **CLI and TUI share normalizers** so a value refused in one is refused with the
   same words in the other (`session.go`, `priority.go`). `--priority` is long-only.

## Key-chord ownership (check before binding anything)

- **List:** `enter` edit · `shift/alt+enter` drop · `ctrl+a` add · `ctrl+e` edit ·
  `ctrl+v` view · `ctrl+t` done · `ctrl+f` freeze · `ctrl+s` schedule · `ctrl+o` export ·
  `ctrl+x` delete · `ctrl+↑/↓` move · `ctrl+d` fold closed · `ctrl+l` View panel ·
  `ctrl+space` (alias `ctrl+b`) select · `ctrl+k` batches (a composer holding the
  selection when there is one) ·
  `ctrl+w` clear done · `ctrl+r` import · `alt+z` ☑ Soft wrap · `ctrl+g` Next List page (there `ctrl+r` is
  refresh, `enter` drafts a prompt, `shift/alt+enter` sends the item to the drop
  picker unsaved — `nextDrop`/`dropSubject`, esc back to the page; `ctrl+t` close as
  done, `ctrl+f` Open ⇄ Roadmap, `ctrl+x` non-goal (`nextmove.go`, the only writes to
  the file); right-click an item for its menu (◎ Move to Validate is menu-only);
  `ctrl+k` a batch composer on the page's items; `alt+z` ☑ Soft wrap) · `tab` button row · `esc`/`ctrl+c` quit.
- **Batch composer:** `tab` walks pick → batch → settings → buttons · `space`/`enter`
  tick (Pick pane; the filter holds no spaces) · `ctrl+a` all visible · `ctrl+g`
  backlog ⇄ Next List · `alt+↑/↓` move, `x`/`delete` remove, `s` A→Z (Batch pane) ·
  `ctrl+r` ⚙ panel · `shift/alt+enter` drop now (opens the flow dialog: `enter`/`y`/the chord again confirm, `esc`/`n` back, `←/→` button, `↑/↓` scroll) · `ctrl+s` schedule (and `enter`
  on the When row) · `ctrl+t` "after the last too" on the loop's Between row ·
  `ctrl+k` Batches page · `esc`
  (a second press when picks would be lost). **Batches page:** `enter` record (or
  the composer, on a batch not yet sent) · `ctrl+a` new · `ctrl+d` duplicate ·
  `ctrl+u` unschedule (stop, on a running loop) · `ctrl+x` twice delete ·
  right-click a batch for its menu (`batchmenu.go`).
- **Form:** `ctrl+s` save (also `cmd+s` as `super+s`/`meta+s`, which only a terminal
  that reports Cmd — cats does — can send; and `enter` from the title field) ·
  `enter`/`shift+enter`/`alt+enter`/`ctrl+j` newline in the prompt · `ctrl+o` (and
  `ctrl+i`) images · `ctrl+r` ⚙ panel — session options only (moved off `ctrl+e`, which is
  the caret's end-of-line) · `ctrl+l` Spelling · `ctrl+g` toggle project/global scope (add mode,
  both backlogs available) · `tab` walks title → prompt → annotation bar (the
  segmented Quick-win/Priority menu between title and prompt, `annotbar.go`;
  on it `←/→` move, `space`/`enter` press) — **but in the prompt `tab`/`shift+tab`
  indent/outdent** (`promptindent.go`: four spaces at the caret, or every swept
  line; a click leaves the prompt, `shift+tab` from the title wraps to the bar) ·
  `enter` in the prompt carries the line's indent (no tab stops), answered at the
  bottom of `updateForm` rather than by the textarea; `backspace` as the very
  next key takes it back (`promptCarry`, a one-key snapshot) ·
  `@` file picker ·
  `ctrl+x` (also `cmd+x`) cut a selection · `alt+x` split a swept list into prompts ·
  `alt+z` ☑ Soft wrap (also on the Next List page) · `alt+↑/↓` move the caret's line (or
  the swept block) · `shift+alt+↑/↓` extend the selection by a line ·
  `cmd+z` (`super+z`/`meta+z`) or `ctrl+z` undo (the title's own history
  when the title has the keys) · `shift+cmd+z`
  (`shift+super+z`/`shift+meta+z`/`super+Z`), `ctrl+shift+z` or `ctrl+y` redo
  (`promptundo.go`) ·
  **right-click** the context menu (`promptmenu.go`: ✂ Split · ⇅ Sort · ⌶ Caret
  on every line · ✓ Spelling — the spell ask no longer has a direct road ·
  ≡ Insert a prompt · ↶ Undo · ↷ Redo, last because the top row is what a
  bare enter presses) ·
  **Send** is click-only by design.
- Two modal states live on the form stage rather than on a stage of their own,
  and both are answered at the very top of `updateForm`: the context menu (owns
  every key while up) and the column mode (owns typing, enter, tab/shift+tab,
  paste, the deletes and the horizontal motions; hands back everything else,
  which ends it). Both are
  cleared by `backToList`, and the menu by a resize.
- Anything that reads the selection must be handled **above** `updateForm`'s
  `clearPromptSel()` — `ctrl+c`, `ctrl+x`, `alt+x`, `alt+↑/↓`, `tab`/`shift+tab`. Each keeps a case in the
  switch below too, which is reached only when there is nothing to read and is
  where it explains itself.
- `shift+enter` needs the kitty keyboard protocol; `alt+enter` is the universal alias
  (`m.modEnter()` picks which to advertise). `ctrl+c` in the form copies a selection
  before it means quit. `promptSelectionKey` strips shift off a motion to get the
  plain key the textarea moves on — and strips alt too, but only from `↑`/`↓`,
  since there alt is the line move while horizontally it is the word motion
  `shift+alt+←/→` depends on.
- The form's caret footer is **full**: seven standing segments come to exactly 118
  cells, which is what keeps the tab segment (`tab switch field` off the prompt,
  the shorter `tab indents` on it) in a 120-cell pane (and
  `ctrl+l spelling` at 160 — both are pinned by tests). A new segment has to be
  contextual, or go at the tail past `ctrl+l spelling`. The tail is kept to
  what nothing else teaches (`ctrl+l spelling · right-click menu · alt+↑/↓ move
  line · cmd+d dup line`, the last only when `kbEnhanced`; the full line is 207
  cells, pinned by `TestFormFooterTailFitsAWidePane`). A chord that a menu row
  already prints belongs on the menu, not in the footer's tail.

## Tests

- `*_test.go` beside each file; UI tests drive the model directly with
  `tea.KeyPressMsg{Code: …, Mod: …}` / `tea.WindowSizeMsg` through `m.Update` or the
  stage's `updateList/updateForm/updateConfirm/updateView…`. Helpers:
  `newTestModel()` (ui_test.go, no stores on disk), `newModelInTemp(t)` (model_test.go,
  real temp stores), `tempStore(t)` (store_test.go), `pressList`, `enterKey(mod)`.
- `TestMain` (testmain_test.go) points `CATS_TODO_CONFIG_DIR` at an empty temp dir
  for the whole run, so every fixture starts from `defaultSettings()`, and no test
  reads or writes the real `settings.json`, word list or prompt library (N-088). A
  test that needs its own config dir uses `t.Setenv(configDirEnvVar, …)`.
- Feature = code + tests + README section + (usually) a session doc. Regression tests
  carry a comment saying what broke and why (see `TestWindowSizeMsgNeverPanics`).
- `go test ./...` must be green before a commit; the repo's allowlist already permits
  `go build/test/list`.

### Live tests without a person: `catctl probe`

The "live-test in cats" items can mostly be driven headlessly. `catctl probe`
attaches to catway's **browser** socket, not the control socket, and sends the same
`key` / `paste` / `mouse` messages the cats page sends. Set it up like this:

- **Find this session's catway.** Other checkouts run catways of their own, so look
  for the child of `Cats.app/Contents/MacOS/catapp`: `lsof -nP -a -p <pid>
  -iTCP -sTCP:LISTEN` (it was `127.0.0.1:8422`).
- **Isolate.** Make a scratch git repo and a workspace for it
  (`catctl workspace.create --params '{"name":…,"path":…}'`). Launch the manager
  with `tab.create` and the argv `["/usr/bin/env","CATS_TODO_CONFIG_DIR=<scratch>",
  "<repo>/bin/cats-todo"]`, so neither the real backlogs nor settings.json are
  touched. Close the workspace afterwards.
- **Drive.** `catctl probe --url ws://127.0.0.1:8422/ws --workspace <id> --cols 120
  --rows 40 --script '…'`. The ops: `key:KeyA:c` (mods `c s a m`, and `m` is Cmd),
  `type:`, `paste:` (`\n` for newlines), `mouse:PANE:X:Y[:BTN]` (2 = right),
  `wheel:`, and `dump:PANE`. Row 0 is the line *after* the dump's `--- pane` header.
  `capture:PANE:visible:ansi` shows the drawn caret and highlights as SGR 7
  (reverse video).
- **Wait before capturing.** A burst of keys can take a while to redraw. Capture
  a few hundred ms later, or the screen shows an earlier state.
- **Mouse.** The probe has no hover or motion op. For pointer motion (hover
  cards), open cats' own page in Chrome at `http://127.0.0.1:8422/?ws=<id>`,
  a separate window on that workspace that leaves the desktop view alone, and
  use the Claude-in-Chrome hover. Chrome's pointer lands lower than its
  screenshot says, and more so further down (about one row at the top, three
  by row 20), so aim by what gets highlighted. That page draws in Chrome's
  light theme, so it can't judge colours.
- **Drops move the view.** A drop into a running pane ends in `agent.focus`.
  Bring the manager back with `catctl agent.focus --params
  '{"pane":<manager>}'` before the next probe script.
- **A dev catway for wire changes.** A new cats verb is not in Cats.app's
  server, and restarting that one is not yours to do. Build cats' `catway`,
  `cathost` and `catctl` with `-tags ghostty` into a scratch dir and run them on
  their own port, sockets, `--config`, `--state-dir` and `-persist=false`.
  Unix socket paths cap at 104 bytes, so put the sockets in a short directory.
  Stop them by PID afterwards.
- **Never send `/model X` or `/effort X` to a live claude pane in a test.**
  Since Claude Code 2.1.283 each one is saved as the user's default in
  `~/.claude/settings.json` (N-070). The bare picker's `s` (*use this
  session only*) is the road that saves nothing, and the one drops take
  (`pickSessionOnly`, N-079); Enter in a picker saves too. Checksum
  `~/.claude/settings.json` before a live run and check it after.
  A scratch project's `.claude/settings.json` is the place for a test
  hook (a PreModelSwitch `ask`), and Claude Code reloads it live — every
  pane in that directory gets it, so remove it when done.

## Docs and commit habits

- **README.md is the spec**, written as prose that explains the *why* of each
  behaviour. Update the relevant section (or add one) with every user-visible change;
  the key tables above were derived from it. `cats-plugin.toml` is the reference
  manifest for cats plugins — keep its comments accurate.
- Code comments follow the same voice: design rationale, not narration; logic-heavy
  sections get the longer comment. Match the existing headers (`// file.go — what it
  owns`).
- Plans in `ai_docs/plans/`, session write-ups in `ai_docs/claude_sessions/` via
  `/sess-save` (`/sess-wrap` = save + commit + push); load prior context with
  `/sess-load [n]` or `/sess-use <pattern>`.
- Commits: conventional, lower-case, descriptive clause — `feat(form): …`,
  `feat(list): …`, `feat(drop): …`, `fix(ui): …`, `docs(session): …`, `docs(readme): …`,
  `chore(release): vX.Y.Z`.
