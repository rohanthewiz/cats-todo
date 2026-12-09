package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// offerModel is a manager launched in a fresh repo with no .cats-todo: the
// project store points at the path the offer would create, the global store at
// a temp file of its own.
func offerModel(t *testing.T, scope launchScope) (model, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(configDirEnvVar, filepath.Join(dir, "config"))
	repo := filepath.Join(dir, "repo")
	mkdir(t, filepath.Join(repo, ".git"))
	project := &store{scope: scopeProject, path: projectTodosPath(repo)}
	globalPath := filepath.Join(dir, "global", "todos.json")
	if scope == launchProjectOnly {
		globalPath = ""
	}
	global := &store{scope: scopeGlobal, path: globalPath}
	ctx := RunContext{WorkDir: repo, ProjectRoot: repo, Scope: scope}
	return newModel(ctx, project, global, nil).offerCreateBacklog(), repo
}

// TestOfferCreateBacklogOpensOnMissingBacklog: a project root with no
// .cats-todo opens on the confirm, naming the path it would create and why the
// walk stopped at the repo root.
func TestOfferCreateBacklogOpensOnMissingBacklog(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	if m.stage != stageConfirm || m.confirmKind != confirmCreateBacklog {
		t.Fatalf("stage = %v kind = %v, want the create-backlog confirm", m.stage, m.confirmKind)
	}
	m.width = 200
	view := m.viewConfirm()
	if !strings.Contains(view, shortenHome(projectTodosPath(repo))) {
		t.Errorf("confirm does not name the file it would create:\n%s", view)
	}
	if !strings.Contains(view, "repo root") {
		t.Errorf("confirm does not explain the repo-root boundary:\n%s", view)
	}
}

// TestOfferCreateBacklogSkipped: an existing backlog, a --global launch and a
// launch with no project at all never ask.
func TestOfferCreateBacklogSkipped(t *testing.T) {
	t.Run("existing backlog", func(t *testing.T) {
		t.Setenv(configDirEnvVar, filepath.Join(t.TempDir(), "config"))
		repo := t.TempDir()
		mkdir(t, filepath.Join(repo, ".git"))
		mkdir(t, filepath.Join(repo, projectConfigDirName))
		project := &store{scope: scopeProject, path: projectTodosPath(repo)}
		m := newModel(RunContext{WorkDir: repo, ProjectRoot: repo}, project, &store{scope: scopeGlobal}, nil)
		if got := m.offerCreateBacklog(); got.stage != stageList {
			t.Errorf("stage = %v, want the list when .cats-todo exists", got.stage)
		}
	})
	t.Run("global-only launch", func(t *testing.T) {
		m, _ := offerModel(t, launchGlobalOnly)
		if m.stage != stageList {
			t.Errorf("stage = %v, want the list on a --global launch", m.stage)
		}
	})
	t.Run("no project", func(t *testing.T) {
		m := newModel(RunContext{}, &store{scope: scopeProject}, &store{scope: scopeGlobal}, nil)
		if got := m.offerCreateBacklog(); got.stage != stageList {
			t.Errorf("stage = %v, want the list with no project store", got.stage)
		}
	})
}

// TestOfferCreateBacklogYes: y writes an empty `[]` backlog (not `null`) and
// lands on the list with the project backlog in use.
func TestOfferCreateBacklogYes(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = next.(model)
	if m.stage != stageList {
		t.Fatalf("stage = %v, want the list after accepting", m.stage)
	}
	data, err := os.ReadFile(projectTodosPath(repo))
	if err != nil {
		t.Fatalf("backlog not created: %v", err)
	}
	if strings.TrimSpace(string(data)) != "[]" {
		t.Errorf("new backlog = %q, want an empty array", data)
	}
	if !m.project.available() {
		t.Error("project store unavailable after creating it")
	}
}

// TestOfferCreateBacklogNo: n/esc creates nothing and leaves the launch on the
// global backlog alone — and a later save cannot create .cats-todo behind the
// user's back, because the project store has no path any more.
func TestOfferCreateBacklogNo(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: 'n', Text: "n"}, {Code: tea.KeyEscape}} {
		m, repo := offerModel(t, launchBoth)
		next, _ := m.updateConfirm(key)
		m = next.(model)
		if m.stage != stageList {
			t.Fatalf("%s: stage = %v, want the list after declining", key, m.stage)
		}
		if m.project.available() {
			t.Errorf("%s: project store still available after declining", key)
		}
		if _, err := os.Stat(filepath.Join(repo, projectConfigDirName)); !os.IsNotExist(err) {
			t.Errorf("%s: .cats-todo exists after declining (err=%v)", key, err)
		}
		if got := m.scopeNote(-1); got != "global only" {
			t.Errorf("%s: scopeNote = %q, want \"global only\"", key, got)
		}
	}
}

// TestOfferCreateBacklogNoOnProjectOnly: declining on a --project launch leaves
// no backlog at all, and the add form refuses rather than swallowing a prompt.
func TestOfferCreateBacklogNoOnProjectOnly(t *testing.T) {
	m, _ := offerModel(t, launchProjectOnly)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'n', Text: "n"})
	m = next.(model)
	if got := m.scopeNote(-1); got != "no backlog here" {
		t.Errorf("scopeNote = %q, want \"no backlog here\"", got)
	}
	next, _ = m.beginAdd()
	if next.(model).stage == stageForm {
		t.Error("add form opened with no writable backlog")
	}
}

// relaunchOffer launches the manager again on the repo offerModel made, in the
// same config dir (offerModel's t.Setenv is still in force), so a remembered
// answer is read the way a real second launch reads it.
func relaunchOffer(repo string, scope launchScope) model {
	project := &store{scope: scopeProject, path: projectTodosPath(repo)}
	globalPath := filepath.Join(filepath.Dir(repo), "global", "todos.json")
	if scope == launchProjectOnly {
		globalPath = ""
	}
	global := &store{scope: scopeGlobal, path: globalPath}
	ctx := RunContext{WorkDir: repo, ProjectRoot: repo, Scope: scope}
	return newModel(ctx, project, global, nil).offerCreateBacklog()
}

// TestOfferCreateBacklogNoIsNotRemembered: n stays a per-launch answer — the
// next launch asks again and settings.json holds no record of it (N-081 kept
// n as it was; only d remembers).
func TestOfferCreateBacklogNoIsNotRemembered(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'n', Text: "n"})
	m = next.(model)
	if m.offerOff || m.offerOffNote() != "" {
		t.Errorf("n marked the offer off (offerOff=%v, note=%q)", m.offerOff, m.offerOffNote())
	}
	if loadSettings().offerIsOff(repo) {
		t.Error("n wrote the root into settings.json")
	}
	if again := relaunchOffer(repo, launchBoth); again.stage != stageConfirm {
		t.Errorf("relaunch after n: stage = %v, want the offer again", again.stage)
	}
}

// TestOfferCreateBacklogDontAskAgain: d declines exactly as n does (nothing
// created, global only), remembers the root, and says so in the header; the
// next launch in that repo skips the question but still names the decision.
func TestOfferCreateBacklogDontAskAgain(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	m.width = 200
	if view := m.viewConfirm(); !strings.Contains(view, "d don't ask again in repo") {
		t.Errorf("offer does not teach d:\n%s", view)
	}
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'd', Text: "d"})
	m = next.(model)
	if m.stage != stageList {
		t.Fatalf("stage = %v, want the list after d", m.stage)
	}
	if m.project.available() {
		t.Error("project store still available after d")
	}
	if _, err := os.Stat(filepath.Join(repo, projectConfigDirName)); !os.IsNotExist(err) {
		t.Errorf(".cats-todo exists after d (err=%v)", err)
	}
	if !loadSettings().offerIsOff(repo) {
		t.Fatal("d did not remember the root in settings.json")
	}
	if note := m.headerLayout().note; !strings.Contains(note, "backlog offer off") {
		t.Errorf("header note = %q, want the offer-off tag", note)
	}

	again := relaunchOffer(repo, launchBoth)
	if again.stage != stageList {
		t.Fatalf("relaunch after d: stage = %v, want the list without asking", again.stage)
	}
	if again.project.available() {
		t.Error("relaunch after d: project store available — a save could create .cats-todo")
	}
	if !again.offerOff || again.offerRoot != filepath.Clean(repo) {
		t.Errorf("relaunch after d: offerRoot=%q offerOff=%v", again.offerRoot, again.offerOff)
	}
	if !strings.Contains(again.status, "not asking here") {
		t.Errorf("relaunch after d: status = %q, want it to say the offer was skipped", again.status)
	}
	again.width = 200
	if note := again.headerLayout().note; !strings.Contains(note, "backlog offer off") {
		t.Errorf("relaunch header note = %q, want the offer-off tag", note)
	}
}

// TestOfferCreateBacklogDontAskAgainOnProjectOnly: on a --project launch the
// remembered decline leaves no backlog, and the empty list says why in terms
// of the repo rather than claiming the pane is not in a project.
func TestOfferCreateBacklogDontAskAgainOnProjectOnly(t *testing.T) {
	m, repo := offerModel(t, launchProjectOnly)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'd', Text: "d"})
	_ = next
	again := relaunchOffer(repo, launchProjectOnly)
	again.width = 200
	if again.stage != stageList {
		t.Fatalf("stage = %v, want the list without asking", again.stage)
	}
	view := again.viewList()
	if strings.Contains(view, "not in a project") {
		t.Errorf("empty list claims the pane is not in a project:\n%s", view)
	}
	if !strings.Contains(view, "declined") {
		t.Errorf("empty list does not say the offer was declined:\n%s", view)
	}
}

// TestOfferViewPanelRow: the View panel carries a backlog offer row only when
// the launch has a root without a backlog, and flipping it writes and clears
// the remembered root — after which the next launch asks again.
func TestOfferViewPanelRow(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'd', Text: "d"})
	m = next.(model)
	m.width = 200

	mm, _ := m.beginViewOpts()
	m = mm.(model)
	if m.viewOptsRows() != viewRowCount {
		t.Fatalf("viewOptsRows = %d, want the offer row drawn", m.viewOptsRows())
	}
	view := m.viewViewOpts()
	if !strings.Contains(view, "not asking to create a backlog in repo") {
		t.Errorf("offer row does not name the repo it is off for:\n%s", view)
	}
	// The click lands on the row's line, exactly like the other switches.
	mm, _ = m.clickViewOpts(tea.MouseClickMsg{Y: viewOptsRowsRow + viewRowOffer})
	m = mm.(model)
	if m.offerOff || loadSettings().offerIsOff(repo) {
		t.Fatalf("turning the offer on left it off (model=%v, file=%v)", m.offerOff, loadSettings().offerIsOff(repo))
	}
	if note := m.headerLayout().note; strings.Contains(note, "backlog offer off") {
		t.Errorf("header still tags the offer off: %q", note)
	}
	if again := relaunchOffer(repo, launchBoth); again.stage != stageConfirm {
		t.Errorf("relaunch after turning the offer on: stage = %v, want the offer", again.stage)
	}

	// And back off through the keyboard: the cursor reaches the row (it is
	// last) and space flips it.
	m.viewOptsCursor = 0
	for range viewRowOffer {
		mm, _ = m.updateViewOpts(tea.KeyPressMsg{Code: tea.KeyDown})
		m = mm.(model)
	}
	if m.viewOptsCursor != viewRowOffer {
		t.Fatalf("cursor = %d, want the offer row", m.viewOptsCursor)
	}
	mm, _ = m.updateViewOpts(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	m = mm.(model)
	if !m.offerOff || !loadSettings().offerIsOff(repo) {
		t.Error("space on the offer row did not turn it off")
	}
}

// TestOfferViewPanelRowHiddenWithABacklog: a launch whose project has a
// backlog (or that accepted the offer) has no offer row, and the cursor wraps
// at the last drawn row rather than landing on a hidden one.
func TestOfferViewPanelRowHiddenWithABacklog(t *testing.T) {
	m, _ := offerModel(t, launchBoth)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = next.(model)
	mm, _ := m.beginViewOpts()
	m = mm.(model)
	if m.viewOptsRows() != viewRowOffer {
		t.Fatalf("viewOptsRows = %d, want the offer row hidden after y", m.viewOptsRows())
	}
	m.viewOptsCursor = viewRowOffer - 1
	mm, _ = m.updateViewOpts(tea.KeyPressMsg{Code: tea.KeyDown})
	if got := mm.(model).viewOptsCursor; got != 0 {
		t.Errorf("cursor = %d after down from the last row, want it wrapped to 0", got)
	}
}

// TestInitClearsOfferOff: creating the backlog with `cats-todo init` forgets a
// remembered "don't ask", so a backlog removed later is asked about afresh.
func TestInitClearsOfferOff(t *testing.T) {
	m, repo := offerModel(t, launchBoth)
	next, _ := m.updateConfirm(tea.KeyPressMsg{Code: 'd', Text: "d"})
	_ = next
	env, _ := initTestEnv("", false)
	if err := initProject(repo, env); err != nil {
		t.Fatal(err)
	}
	if loadSettings().offerIsOff(repo) {
		t.Error("init left the root in backlogOfferOff")
	}
}

// TestSettingsOfferOff: the list round-trips through settings.json, matches
// on cleaned paths (a hand-edited trailing slash still counts), and a change
// that changes nothing reports so.
func TestSettingsOfferOff(t *testing.T) {
	t.Setenv(configDirEnvVar, t.TempDir())
	if err := saveOfferOff("/work/app/", true); err != nil {
		t.Fatal(err)
	}
	s := loadSettings()
	if !s.offerIsOff("/work/app") || s.offerIsOff("/work/other") || s.offerIsOff("") {
		t.Errorf("offerIsOff wrong after save: %v", s.offerOff)
	}
	if s.setOfferOff("/work/app", true) {
		t.Error("setOfferOff reported a change for a root already off")
	}
	if !s.setOfferOff("/work/app", false) || len(s.offerOff) != 0 {
		t.Errorf("setOfferOff(false) did not remove the root: %v", s.offerOff)
	}
	// An untouched settings file says nothing about the list.
	t.Setenv(configDirEnvVar, t.TempDir())
	if err := defaultSettings().save(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(settingsPath())
	if strings.Contains(string(data), "backlogOfferOff") {
		t.Errorf("default settings wrote the key:\n%s", data)
	}
}
