# Tests run against a throwaway config directory (N-088)

Session: `b184e400-ad37-47b3-8df6-1f9f68894dad`

## Ask

Do N-088 from `ai_docs/todo/next-list.md`: the shared test fixtures read the
real `~/.config/cats-todo/settings.json`. Point them at a temp
`CATS_TODO_CONFIG_DIR`, or build the model from `defaultSettings()`.

## Findings

- The premise held. `newTestModel` (and so `withForm`, `withTodo` and the
  rest) goes through `newModel` → `loadSettings` → `configBaseDir`, with no
  override in place. Only `newModelInTemp` set `CATS_TODO_CONFIG_DIR`.
- Reproduced first: a settings file with `spellcheck`/`softWrap` off,
  `listSoftWrap`/`orderByPriority` on and `showFrozen` off, supplied through
  `CATS_TODO_CONFIG_DIR`, failed 21 tests. They covered form clicks and
  selection, every hover-card test, the list window and row clicks, and the
  list-wrap chip.
- Settings are not the only thing that resolves through `configBaseDir`. The
  spell panel's global word list, the prompt library and `init` do too. A
  test that toggled a preference on a `newTestModel` would also have
  *written* the real file through `saveSettings`.

## Changes

- `testmain_test.go` (new): a package `TestMain` that creates a temp dir,
  sets `CATS_TODO_CONFIG_DIR` to it for the whole process, runs the suite and
  removes the dir. If the dir cannot be made it refuses (exit 1) rather than
  falling back to the real one. This was chosen over a
  `defaultSettings()`-built fixture because it covers writes, the other
  `configBaseDir` readers, the pty subprocesses (they inherit the env) and
  fixtures not yet written. Per-test `t.Setenv` (`newModelInTemp`,
  `TestConfigBaseDir`) still overrides it, and `t.Setenv` restores this
  value when the test ends.

## Verification

- `go vet .` and `go test ./...` are green.
- With the flipped settings file supplied through `CATS_TODO_CONFIG_DIR`, and
  again through `XDG_CONFIG_HOME`, the suite is green and the file is left
  unwritten.
- `gofmt -l .` still lists `listhover.go`. That was already true before this
  change, and the file was left alone.
- No README change: this changes only the test harness.
- No release: nothing a user runs changed.
- The fix and this doc were committed in `c0c5c76`. `/sw` added the
  session id and pushed.

## Next

Closed: N-088. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
