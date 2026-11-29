// runson.go — the model and effort a drop will run on, said on each drop
// picker row before the choice is made.
//
// A prompt can carry a model and an effort of its own (SessionOpts), but most
// do not, and then what the work runs on is decided somewhere else: a new
// claude session takes it from Claude Code's settings and environment, a
// running pane keeps whatever it is already on. Neither is visible from the
// picker, so the row says it, together with where the answer came from:
//
//	new claude session    runs sonnet · high effort (this drop)
//	                      runs opus (user settings) · default effort
//	running claude pane   runs sonnet (this drop, now claude-opus-5) · high effort (session now)
//	                      model and effort not reported for this session
//	new copilot session   runs copilot's own model and effort (not read here)
//
// Every value is resolved the way the destination itself will resolve it,
// highest first, so the row never names a setting the agent will override:
//
//	new claude session    --model / --effort            (the drop's own, see launchArgs)
//	                      $ANTHROPIC_MODEL / $CLAUDE_CODE_EFFORT_LEVEL
//	                      settings "env" blocks naming those two
//	                      settings "model" / "effortLevel": managed → local → project → user
//	                      neither → "default model" / "default effort"
//	running claude pane   the /model session-only pick  (paneSessionPick)
//	                      the live session, from cats' agent_model
//	                      neither → "not reported"
//
// The new-session side is a reading of files, so it can be wrong in one known
// way: cats launches the tab, and the environment the new claude inherits is
// cats', not this process's. Both come from the same login, so they agree in
// practice; the row says "$ANTHROPIC_MODEL" rather than "env" so that, when
// they don't, it is obvious which knob to check. Claude Code's built-in
// default depends on the account's plan and is not readable from here, so it
// is named as "default" rather than guessed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Where a value came from, as the row says it. Kept as constants because the
// tests and runsOn.carried compare them.
const (
	srcDrop       = "this drop"
	srcSessionNow = "session now"
	srcEnvModel   = "$ANTHROPIC_MODEL"
	srcEnvEffort  = "$CLAUDE_CODE_EFFORT_LEVEL"
)

// The two environment variables Claude Code reads its model and effort from,
// above every settings file and below the command-line flags.
const (
	envClaudeModel  = "ANTHROPIC_MODEL"
	envClaudeEffort = "CLAUDE_CODE_EFFORT_LEVEL"
)

// claudeManagedSettingsPath is macOS's enterprise-managed settings file, the
// highest of Claude Code's settings layers. A var so tests can point it at a
// temp file rather than depend on what the machine running them has installed.
var claudeManagedSettingsPath = "/Library/Application Support/ClaudeCode/managed-settings.json"

// runsOnPart is one half of the "runs …" segment: the raw value ("sonnet",
// "high"; "" when unset or unknown), the value as words, and the source it came
// from ("" when the words already say it, as "default effort" does).
type runsOnPart struct {
	val  string
	text string
	src  string
}

func (p runsOnPart) withSrc() string {
	if p.src == "" {
		return p.text
	}
	return p.text + " (" + p.src + ")"
}

// The words for a value nothing could report. Named so runsOn.String can tell
// a fully unreported pair from a half-known one.
const (
	modelUnreported  = "model not reported"
	effortUnreported = "effort not reported"
)

// runsOn is the model and effort a step will run on, kept as values rather
// than as the finished line so a later step can start from it: a batch loop's
// second prompt runs on whatever the first one left the session on, plus its
// own /model pick (see carried and pick).
//
// note, when set, replaces the line outright: it is how an agent whose
// settings are not read here ("copilot's own model and effort") travels
// through the same code without pretending to have values.
type runsOn struct {
	model, effort runsOnPart
	note          string
}

// String joins the two halves. When both came from the same place the source
// is said once at the end — "runs sonnet · high effort (this drop)" — since
// the common case is a prompt that sets both, or a pane that reports both, and
// saying the source twice would push the directory off the row. A pair that
// is entirely unreported is one plain sentence rather than two "not reported"
// halves.
func (r runsOn) String() string {
	if r.note != "" {
		return r.note
	}
	if r.model.text == modelUnreported && r.effort.text == effortUnreported {
		return "model and effort not reported for this session"
	}
	if r.model.src == r.effort.src {
		s := "runs " + r.model.text + " · " + r.effort.text
		if r.model.src != "" {
			s += " (" + r.model.src + ")"
		}
		return s
	}
	return "runs " + r.model.withSrc() + " · " + r.effort.withSrc()
}

// pick lays a drop's /model session-only pick over what the pane runs on now.
// paneSessionPick decides what is picked, so this can never promise a switch
// the drive won't make (nothing, for any agent but claude). When the pick
// replaces a known value that differs, that value is kept in the source
// ("this drop, now claude-opus-5"): the switch is the news, and on the picker
// the row's searchable text keeps the model the pane is on, so typing "opus"
// still finds it.
func (r runsOn) pick(o *SessionOpts, agent string) runsOn {
	setModel, setEffort := o.paneSessionPick(agent)
	if r.note != "" && (setModel != "" || setEffort != "") {
		// A note stands for "not read here"; a pick on top of it would be a
		// claude pick on a non-claude pane, which paneSessionPick already
		// rules out. Kept as a guard so a future caller cannot mix the two.
		return r
	}
	over := func(cur runsOnPart, set, text string) runsOnPart {
		src := srcDrop
		if cur.val != "" && cur.val != set {
			src += ", now " + cur.val
		}
		return runsOnPart{set, text, src}
	}
	if setModel != "" {
		r.model = over(r.model, setModel, setModel)
	}
	if setEffort != "" {
		r.effort = over(r.effort, setEffort, runsOnEffort(setEffort))
	}
	return r
}

// carried is r seen from the next step of the same session: what "this drop"
// set is now what prompt n (1-based) set, since "this drop" on the next line
// would mean the next prompt. Every other source (settings, env, the live
// session) still says where the value came from, so it is left alone.
func (r runsOn) carried(n int) runsOn {
	relabel := func(p runsOnPart) runsOnPart {
		if strings.HasPrefix(p.src, srcDrop) {
			p.src = fmt.Sprintf("set by prompt %d", n)
		}
		return p
	}
	r.model, r.effort = relabel(r.model), relabel(r.effort)
	return r
}

// runsOnEffort is effortWords with the unset case spelled out: "" → "default
// effort", since on the row an empty value means Claude Code picks.
func runsOnEffort(level string) string {
	if level == "" {
		return "default effort"
	}
	return effortWords(level)
}

// --- New sessions -------------------------------------------------------------

// claudeSettingsLayer is one settings file and the name the row gives it.
type claudeSettingsLayer struct {
	path, name string
}

// claudeSettingsLayers lists the settings files a claude started in dir reads,
// highest precedence first. For a worktree drop the local layer is left out:
// settings.local.json is gitignored by Claude Code's own convention, so the
// fresh checkout the session starts in does not have it, even though the
// project's working tree does.
func claudeSettingsLayers(dir string, worktree bool) []claudeSettingsLayer {
	layers := []claudeSettingsLayer{{claudeManagedSettingsPath, "managed settings"}}
	if dir != "" {
		if !worktree {
			layers = append(layers, claudeSettingsLayer{filepath.Join(dir, ".claude", "settings.local.json"), "local settings"})
		}
		layers = append(layers, claudeSettingsLayer{filepath.Join(dir, ".claude", "settings.json"), "project settings"})
	}
	layers = append(layers, claudeSettingsLayer{filepath.Join(claudeConfigDir(), "settings.json"), "user settings"})
	return layers
}

// claudeConfigDir is where Claude Code keeps its user settings: under
// CLAUDE_CONFIG_DIR when set, else ~/.claude (the same rule
// claudeKeybindingsPath follows).
func claudeConfigDir() string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

// claudeSettingsFile is the slice of a settings file this reads. Unknown keys
// are ignored and a missing or unparsable file counts as empty: the picker is
// describing, not validating, and Claude Code reports a broken file itself.
type claudeSettingsFile struct {
	Model       string            `json:"model"`
	EffortLevel string            `json:"effortLevel"`
	Env         map[string]string `json:"env"`
}

func readClaudeSettings(path string) claudeSettingsFile {
	var f claudeSettingsFile
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	return f
}

// claudeDefaults resolves what a new claude session launched in dir runs on
// when the drop passes no flag: the env vars, then settings "env" blocks naming
// them, then the settings keys, layer by layer (see the file comment). The
// files are re-read on every call; the picker is built once per open, and a
// /model "saved as your default" in some other pane should show up on the
// next open rather than after a restart.
func claudeDefaults(dir string, worktree bool) (model, effort runsOnPart) {
	layers := claudeSettingsLayers(dir, worktree)
	files := make([]claudeSettingsFile, len(layers))
	for i, l := range layers {
		files[i] = readClaudeSettings(l.path)
	}

	model = runsOnPart{text: "default model"}
	effort = runsOnPart{text: "default effort"}
	// val stays "" on both defaults: there is no value to compare a later
	// pick against, so it reads "this drop" rather than "now default".

	// pick walks the four rungs for one value and stops at the first that has it.
	pick := func(envName, envSrc string, key func(claudeSettingsFile) string, words func(string) string) (runsOnPart, bool) {
		if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
			return runsOnPart{v, words(v), envSrc}, true
		}
		for i := range files {
			if v := strings.TrimSpace(files[i].Env[envName]); v != "" {
				return runsOnPart{v, words(v), envSrc + " in " + layers[i].name}, true
			}
		}
		for i := range files {
			if v := strings.TrimSpace(key(files[i])); v != "" {
				return runsOnPart{v, words(v), layers[i].name}, true
			}
		}
		return runsOnPart{}, false
	}
	if p, ok := pick(envClaudeModel, srcEnvModel, func(f claudeSettingsFile) string { return f.Model },
		func(s string) string { return s }); ok {
		model = p
	}
	if p, ok := pick(envClaudeEffort, srcEnvEffort, func(f claudeSettingsFile) string { return f.EffortLevel },
		runsOnEffort); ok {
		effort = p
	}
	return model, effort
}

// newSessionRunsOnValue is what a "＋ New … session" will run on. The drop's
// own model and effort win, since they go on the argv (launchArgs); whatever
// it leaves unset falls through to claudeDefaults. A non-claude agent gets no
// flags and keeps its settings somewhere this does not read, so it says that
// rather than inventing a value — the picker's flagNote and the batch dialog
// already say the prompt's own options won't be passed.
func newSessionRunsOnValue(o *SessionOpts, command, dir string, worktree bool) runsOn {
	if !isClaudeCommand(command) {
		return runsOn{note: "runs " + firstNonEmpty(baseName(command), "the agent") + "'s own model and effort (not read here)"}
	}
	model, effort := claudeDefaults(dir, worktree)
	if o != nil && o.Model != "" {
		model = runsOnPart{o.Model, o.Model, srcDrop}
	}
	if o != nil && o.Effort != "" {
		effort = runsOnPart{o.Effort, runsOnEffort(o.Effort), srcDrop}
	}
	return runsOn{model: model, effort: effort}
}

// newSessionRunsOn is newSessionRunsOnValue as the picker row's words.
func newSessionRunsOn(o *SessionOpts, command, dir string, worktree bool) string {
	return newSessionRunsOnValue(o, command, dir, worktree).String()
}

// --- Running panes ------------------------------------------------------------

// splitAgentModel takes cats' agent_model string apart: "claude-opus-5 · high ·
// 43k/1M" → model, effort, and the rest (the context fill), which the row keeps
// on its own after the segment. The effort is optional in that string — cats
// adds it only when the history names one — so the second field counts as the
// effort only when it is not the fill, which is the one with a slash.
func splitAgentModel(s string) (model, effort, rest string) {
	parts := strings.Split(s, " · ")
	model = strings.TrimSpace(parts[0])
	parts = parts[1:]
	if len(parts) > 0 && !strings.Contains(parts[0], "/") {
		effort = strings.TrimSpace(parts[0])
		parts = parts[1:]
	}
	return model, effort, strings.Join(parts, " · ")
}

// liveRunsOn is what a running pane is on now, from cats' agent_model, and
// what of that string is left over (the context fill). A cleared or brand-new
// session has no assistant turn in its history yet, so cats has nothing to
// read and both halves are "not reported".
func liveRunsOn(agentModel string) (runsOn, string) {
	liveModel, liveEffort, rest := splitAgentModel(agentModel)
	r := runsOn{
		model:  runsOnPart{text: modelUnreported},
		effort: runsOnPart{text: effortUnreported},
	}
	if liveModel != "" {
		r.model = runsOnPart{liveModel, liveModel, srcSessionNow}
	}
	if liveEffort != "" {
		r.effort = runsOnPart{liveEffort, runsOnEffort(liveEffort), srcSessionNow}
	}
	return r, rest
}

// paneRunsOn is the segment for a running pane's row — the live values with
// the drop's /model pick over them — and the context fill for the row to keep
// after it.
func paneRunsOn(o *SessionOpts, agent, agentModel string) (segment, rest string) {
	live, rest := liveRunsOn(agentModel)
	return live.pick(o, agent).String(), rest
}
