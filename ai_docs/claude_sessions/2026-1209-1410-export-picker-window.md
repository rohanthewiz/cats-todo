# The export picker gets a scroll window and the wheel (N-093)

Session: `e23ddaf8-3362-47af-bce8-b7a91965929e`

## Ask

Do N-093 from `ai_docs/todo/next-list.md`: give the Export-to-project picker
(`exportList`, `stageExport`) a scroll window sized from the pane, then route
the mouse wheel to it the way `wheel.go` does for the other windowed lists.

## Findings

- The export picker was the last list with no window. It drew every
  destination and let the pane cut off the rest. There was no ▾ count, the
  arrow keys could move the highlight out of sight, and the wheel had nothing
  to move.
- Part of the item's premise was out of date. It named "the folder browser's
  long directories" as the likely overflow, but the folder browser that the
  Browse… rows open is a separate stage (`stageFiles`). It is already windowed
  by `filePicker.resize` and already takes the wheel through `wheelFiles`. The
  real overflow is the picker's own rows: cats workspaces, cdx recents, the
  other backlog, and every cats-todo peer the beacon finds (plus the
  remembered ones).
- The import picker (N-094) had the same problem, solved in the same frame
  (`exportRowsRow` = `importRowsRow`), so the fix copies its shape.
- Two screens return to the picker by setting `m.stage = stageExport`
  directly: `closeFiles` (filepick.go) and esc on the host prompt (peer.go).
  A resize while either is up does not reach the picker's list, so both
  needed a re-fit on the way back.

## Changes

- `export.go`:
  - `exportChromeBelow` (`1 + footerRowCap`, the drop picker's budget)
  - `sizeExportWindow`: pane height less `exportRowsRow`,
    `exportChromeBelow` and `separatorLines` (the picker has up to four
    two-line headings). An unknown height leaves the list unwindowed.
  - `backToExport`: sets the stage and re-fits the window.
  - Called from `startExportSubject`, and from `applyPeers` (before
    `selectRef`, since the beacon's answer adds rows under the window).
- `ui.go`: `applySizes` re-fits on `stageExport`, and the
  `tea.MouseWheelMsg` case routes `stageExport` to `wheelExport`.
- `filepick.go` (`closeFiles`) and `peer.go` (esc on the host prompt) return
  through `backToExport`.
- `wheel.go`: `wheelExport` (`fuzzyList.scrollBy`). The package comment no
  longer calls export the unwindowed exception.
- `wheel_test.go`: `tallExportPicker` (peers through `applyPeers`), and these
  tests:
  - `TestExportPickerIsWindowed`: frame height, ▾ count, the highlight stays
    drawn, `rowAtLine` on the scrolled window.
  - `TestExportPickerResizes`
  - `TestExportWindowRefitsOnTheWayBack`: the host prompt and the folder
    browser.
  - `TestBeginExportUnwindowedWithoutAHeight`
  - `TestWheelScrollsTheExportPicker`
- README: the export picker joins the wheel paragraph's list, the "one list
  with no window" sentence is gone, and a new paragraph in *Exporting a prompt
  to another project* explains the window and its re-fits.
- `cats-todo-dev` skill: the `wheel.go` file-map row names `sizeExportWindow`
  and where it is called.

## Verification

- `go vet .` and `go test ./...` are green.
- `gofmt -l .` lists `listhover.go`. That file was already unformatted before
  this session's changes (checked with them stashed) and was left alone.
- No live check in a cats pane (`catctl probe` with `wheel:` against a busy
  picker). The tests drive the model directly, the same as N-094's.
- No release this session. When one goes out, this is a patch bump: a fix to
  an existing screen.

## Next

Closed: N-093. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
