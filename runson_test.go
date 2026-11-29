package main

import (
	"os"
	"path/filepath"
	"testing"
)

// isolateClaudeSettings points every settings layer claudeDefaults reads at
// temp files, and clears the two env vars, so the machine's real Claude Code
// setup cannot leak into a result. It returns the project dir and a writer for
// each layer by its row name.
func isolateClaudeSettings(t *testing.T) (proj string, write func(layer, body string)) {
	t.Helper()
	t.Setenv(envClaudeModel, "")
	t.Setenv(envClaudeEffort, "")
	user := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", user)
	managed := filepath.Join(t.TempDir(), "managed-settings.json")
	old := claudeManagedSettingsPath
	claudeManagedSettingsPath = managed
	t.Cleanup(func() { claudeManagedSettingsPath = old })
	proj = t.TempDir()
	paths := map[string]string{
		"managed": managed,
		"local":   filepath.Join(proj, ".claude", "settings.local.json"),
		"project": filepath.Join(proj, ".claude", "settings.json"),
		"user":    filepath.Join(user, "settings.json"),
	}
	return proj, func(layer, body string) {
		p := paths[layer]
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestNewSessionRunsOnResolvesLikeClaudeCode walks the precedence ladder a new
// claude session resolves its model and effort by, one rung at a time, so the
// row never names a setting the session will override.
func TestNewSessionRunsOnResolvesLikeClaudeCode(t *testing.T) {
	proj, write := isolateClaudeSettings(t)

	if got, want := newSessionRunsOn(nil, "claude", proj, false), "runs default model · default effort"; got != want {
		t.Errorf("nothing set: %q, want %q", got, want)
	}

	write("user", `{"model":"opus"}`)
	if got, want := newSessionRunsOn(nil, "claude", proj, false), "runs opus (user settings) · default effort"; got != want {
		t.Errorf("user model: %q, want %q", got, want)
	}

	write("project", `{"model":"sonnet","effortLevel":"medium"}`)
	if got, want := newSessionRunsOn(nil, "claude", proj, false), "runs sonnet · medium effort (project settings)"; got != want {
		t.Errorf("project over user: %q, want %q", got, want)
	}

	// Local beats project — but not on a worktree, whose fresh checkout has
	// no (gitignored) settings.local.json.
	write("local", `{"effortLevel":"low"}`)
	if got, want := newSessionRunsOn(nil, "claude", proj, false), "runs sonnet (project settings) · low effort (local settings)"; got != want {
		t.Errorf("local over project: %q, want %q", got, want)
	}
	if got, want := newSessionRunsOn(nil, "claude", proj, true), "runs sonnet · medium effort (project settings)"; got != want {
		t.Errorf("worktree skips local: %q, want %q", got, want)
	}

	write("managed", `{"model":"haiku"}`)
	if got, want := newSessionRunsOn(nil, "claude", proj, false), "runs haiku (managed settings) · low effort (local settings)"; got != want {
		t.Errorf("managed over all: %q, want %q", got, want)
	}

	// A settings env block outranks every settings key; the process env
	// outranks the env blocks.
	write("user", `{"model":"opus","env":{"ANTHROPIC_MODEL":"claude-opus-5-5"}}`)
	if got, want := newSessionRunsOn(nil, "claude", proj, false),
		"runs claude-opus-5-5 ($ANTHROPIC_MODEL in user settings) · low effort (local settings)"; got != want {
		t.Errorf("settings env: %q, want %q", got, want)
	}
	t.Setenv(envClaudeEffort, "max")
	if got, want := newSessionRunsOn(nil, "claude", proj, false),
		"runs claude-opus-5-5 ($ANTHROPIC_MODEL in user settings) · max effort ($CLAUDE_CODE_EFFORT_LEVEL)"; got != want {
		t.Errorf("process env: %q, want %q", got, want)
	}

	// The drop's own flags beat everything, each half on its own.
	if got, want := newSessionRunsOn(&SessionOpts{Model: "sonnet"}, "claude", proj, false),
		"runs sonnet (this drop) · max effort ($CLAUDE_CODE_EFFORT_LEVEL)"; got != want {
		t.Errorf("drop model: %q, want %q", got, want)
	}
	if got, want := newSessionRunsOn(&SessionOpts{Model: "sonnet", Effort: "high"}, "claude", proj, false),
		"runs sonnet · high effort (this drop)"; got != want {
		t.Errorf("drop both: %q, want %q", got, want)
	}
}

// TestNewSessionRunsOnOtherAgent: a non-claude agent gets no flags and keeps
// its settings where this does not read, so the row says so rather than
// naming claude's settings for it.
func TestNewSessionRunsOnOtherAgent(t *testing.T) {
	proj, write := isolateClaudeSettings(t)
	write("user", `{"model":"opus"}`)
	got := newSessionRunsOn(&SessionOpts{Model: "sonnet"}, "copilot", proj, false)
	if want := "runs copilot's own model and effort (not read here)"; got != want {
		t.Errorf("copilot row: %q, want %q", got, want)
	}
}

// TestPaneRunsOn covers a running pane: the live values from cats'
// agent_model, the drop's /model pick over them (with the live value kept in
// the source when it changes), and the sentence for a session cats has
// nothing to read for.
func TestPaneRunsOn(t *testing.T) {
	cases := []struct {
		name        string
		opts        *SessionOpts
		agent, live string
		want, rest  string
	}{
		{"live only", nil, "claude", "claude-opus-5 · high · 43k/1M",
			"runs claude-opus-5 · high effort (session now)", "43k/1M"},
		{"live without effort", nil, "claude", "claude-opus-5 · 43k/1M",
			"runs claude-opus-5 (session now) · effort not reported", "43k/1M"},
		{"cleared session", nil, "claude", "",
			"model and effort not reported for this session", ""},
		{"drop switches both", &SessionOpts{Model: "sonnet", Effort: "low"}, "claude", "claude-opus-5 · high · 43k/1M",
			"runs sonnet (this drop, now claude-opus-5) · low effort (this drop, now high)", "43k/1M"},
		{"drop sets effort only", &SessionOpts{Effort: "high"}, "claude", "claude-opus-5 · high",
			"runs claude-opus-5 (session now) · high effort (this drop)", ""},
		{"drop sets both on a cleared session", &SessionOpts{Model: "sonnet", Effort: "high"}, "claude", "",
			"runs sonnet · high effort (this drop)", ""},
		// The /model pick is claude's, so a copilot pane keeps what it runs.
		{"other agent ignores the drop", &SessionOpts{Model: "sonnet"}, "copilot", "gpt-5 · medium",
			"runs gpt-5 · medium effort (session now)", ""},
	}
	for _, c := range cases {
		got, rest := paneRunsOn(c.opts, c.agent, c.live)
		if got != c.want || rest != c.rest {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", c.name, got, rest, c.want, c.rest)
		}
	}
}
