# Drops say what model and effort they run on (v0.49.0)

Session: `7fd6a9fd-7f15-4208-923e-dfd15547d28e`

## Ask

1. When work is handed to an agent, tell the user the target model and effort:
   the values the handoff sets, or else what the destination session is
   configured with. This was saved as a project memory and added to the
   global CLAUDE.md (`~/.claude/CLAUDE.md` is a symlink into the rosync repo,
   so the edit landed there) under **Agent Delegation**.
2. The main ask: cats-todo's **Drop into…** picker should say this on its
   rows. The screenshot showed a cleared claude pane (`[cleared]
   ~/projs/go/ced`) with no model at all, and new-session rows that said
   nothing about model or effort.
3. Then the same on the batch **Drop now** dialog, followed by a release and
   `/sess-wrap`.

## Findings

- Running-pane rows already showed cats' `agent_model` (`claude-opus-5 ·
  high · 43k/1M`) whenever cats could read the agent's history. A cleared
  session has no assistant turn yet, so cats has nothing to read, and the
  row simply had no model in it.
- New-session rows said nothing. When the prompt sets no flags, Claude Code
  takes its model and effort from these, highest first:
  - `--model` / `--effort`
  - `$ANTHROPIC_MODEL` / `$CLAUDE_CODE_EFFORT_LEVEL`
  - settings `env` blocks naming those variables
  - the settings `model` / `effortLevel` keys, across managed → local →
    project → user

  `effortLevel` and the env var name were confirmed by running `strings` on
  the 2.1.332 binary.
- Without a `/model` pick, a same-session loop's later prompts run on
  whatever the earlier prompts left the session on. So the dialog has to
  carry each prompt's value forward to the next.

## Changes

- `runson.go` (new). A `runsOn` value (model + effort `runsOnPart`s, each
  with raw value, words and source) with:
  - `String()`: one source at the end when both halves share it, and a
    single sentence when both are unreported.
  - `pick()`: the drop's `/model` session-only pick, through
    `paneSessionPick`. It keeps the replaced value as `this drop, now X`.
  - `carried(n)`: for the next step in the same session, `this drop`
    becomes `set by prompt n`.

  Supporting functions:
  - `claudeDefaults` reads the settings ladder. A worktree skips the local
    layer, because `settings.local.json` is gitignored and the fresh checkout
    lacks it. `claudeManagedSettingsPath` is a var so tests can override it.
  - `newSessionRunsOn[Value]` puts the drop's own flags first, then
    `claudeDefaults`. A non-claude agent gets the note "not read here".
  - `splitAgentModel` and `liveRunsOn` split cats' string into model,
    effort and the context fill. `paneRunsOn` builds the picker-row
    segment.
- `ui.go` `buildTargetsFor`: each new-session and worktree row leads with
  the segment. A running pane's row puts `runs …` in place of the raw
  `agent_model` and keeps the fill after it.
- `batchconfirm.go`:
  - `flowStep` returns the detail line and the step's `runsOn`.
    `batchFlowSummary` chains these: a new session resolves fresh, the
    first step into a pane uses its live values plus the pick, and a
    same-session later step uses `prev.carried(i)` plus the pick.
  - `flowLiveAgentModel` reads the target pane's `agent_model` once, through
    `findPane`. `flowCombinedStep` gets the same lead.
  - New helpers: `flowNewSessionRunsOn` and `joinSegs`.
- Tests:
  - `runson_test.go`: the precedence ladder, the worktree skip,
    env-over-settings, non-claude agents, and the pane cases.
  - `droptargets_test.go`: two tests updated to the new row text.
  - `batchconfirm_test.go`: loop carry-forward, all at once from user
    settings, and a live-pane target.
- README: the picker section explains the segment and how it is resolved.
  The Drop now section gets the new lines and the carry-forward rule.
- The dev skill's file map now lists `runson.go`.

## Release

- `d8b0bbc feat(drop): the picker and the batch dialog say what model and
  effort a drop runs on`
- `840910b chore(release): v0.49.0`, tagged `v0.49.0` (annotated) and pushed
  with `main`.

`go vet` and `go test ./...` pass. Nothing has been seen live in cats yet
(N-099).

## Next

Closed: None. Declined: None. Raised: N-099.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
