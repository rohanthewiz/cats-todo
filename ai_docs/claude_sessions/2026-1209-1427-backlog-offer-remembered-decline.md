# The create-backlog offer can remember a "no" per repo (N-081)

Session: `dc1ff5f5-bd71-4c6f-9097-de4e98ed0879`

## Ask

Do N-081 from `ai_docs/todo/next-list.md`. The manager's create-backlog offer
is asked on every launch in a project that has none, because a "no" was
deliberately not remembered. Remember a decline per repo root, but visibly
(named in the header or the View panel).

## Design

- **`n` keeps its meaning; `d` is new.** The original reason for not
  remembering (a hidden answer deciding which backlog is on screen) still
  holds for the common case, so `n`/`esc` stays a per-launch answer. The
  remembered decline is a separate, explicit key: `d don't ask again in
  <repo>`. The footer names the repo so the key reads as per-repo, not a
  global "never ask".
- **Per repo root, in settings.json.** `backlogOfferOff` is a list of
  cleaned root paths, rather than a flag, because the nuisance is a fact
  about one repo. A fresh clone elsewhere that wants a backlog is still asked.
  Writes are load-modify-write (`saveOfferOff`), like every other
  preference write, and a change that changes nothing writes nothing.
- **Never hidden.** A remembered "no" shows in three places:
  - the launch status line says the offer was skipped and how to undo it;
  - the header carries `· backlog offer off`, in the same conceding tail as
    the marked and hidden tags, ahead of them since it qualifies the scope
    note;
  - the View panel (`ctrl+l`) gains a **Backlog offer** row naming the repo.
- **The panel row is conditional.** It is drawn only when the launch found a
  root without a backlog (`m.offerRoot`), since a switch for a question that
  is never asked has nothing behind it. It is the last row
  (`viewRowOffer`), so the others keep their indices and click rows. The
  cursor, click test and draw loop count to `viewOptsRows()`. Turning it
  back on does not re-open the dialog, because no other row in the panel has
  a side effect like that. It takes effect at the next launch. A failed
  write is undone, rather than kept for the run as the list's switches are,
  because the file is this row's whole effect.
- **Cleanup.** `cats-todo init` clears the entry once the backlog exists, so a
  backlog deleted later is asked about afresh. `y` on the offer needs no
  cleanup, since a root whose offer is off is never asked.

## Changes

- `settings.go`: `offerOff` / `BacklogOfferOff`, `offerIsOff`,
  `setOfferOff`, `saveOfferOff`.
- `backlogoffer.go`: the flow diagram redrawn with the remembered branch and
  `d`. `offerCreateBacklog` declines quietly for a remembered root.
  `declineProjectBacklogForGood` handles `d` and says so if the write fails.
  `offerOffNote` is the header tag. The offer's footer goes through
  `footerRows` so `d` wraps rather than falling off a narrow pane.
- `ui.go`: `offerRoot`/`offerOff` model fields, the `d` case in
  `updateConfirm`, the header tag in `headerLayout`, the View panel row
  (`viewRowOffer`, `viewOptsRows`, `toggleBacklogOffer`, `offerRowNote`),
  and "every row is remembered" in the panel footer. A `--project` launch
  that declined no longer says on its empty list that the pane "is not in a
  project".
- `init.go`: `initProject` clears the root's entry after creating the
  backlog.
- `README.md`: the offer section (the third answer and where it shows) and
  the View panel section (the conditional fourth row).
- Tests (`backlogoffer_test.go`): `n` is not remembered; `d` on a both-scope
  and a `--project` launch, then a relaunch; the panel row by click and by
  keyboard; the row hidden after `y`, with the cursor wrapping before it;
  `init` clearing the entry; the settings round-trip with cleaned-path
  matching. `TestViewOptsRowsMatchWhatIsDrawn` now checks both shapes of
  the panel.

## Verification

- `go build ./...`, `go vet .` and `go test ./...` are green.
- An ad hoc rendering (a throwaway test, removed afterwards) checked the
  offer at 60 columns (`d` wraps to a second footer line), the header at 120
  (`global only · backlog offer off`), the status line and the View panel
  with the fourth row.
- No live run in cats. The behaviour is all model state and settings
  I/O, which the tests drive directly.
- `gofmt -l .` still lists `listhover.go`, which was already true before and
  was not touched.
- No release in this session. When one is cut, this is a new capability,
  so it is a minor bump.

## Next

Closed: N-081. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
