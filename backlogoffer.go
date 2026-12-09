// backlogoffer.go — the launch-time offer to create a project backlog.
//
// The root walk (walkProjectRoot) stops at the first repo root it meets, so a
// repo with no .cats-todo of its own no longer borrows an unrelated one from
// further up the tree. That leaves a state the manager has to say out loud: this
// project has no backlog yet. Rather than conjure .cats-todo/ on the first save
// — the file is meant to be committed (see init.go), so it should appear on
// request, not as a side effect — the manager opens on a confirm:
//
//	launch ─▶ project root has .cats-todo? ── yes ─▶ list (as before)
//	                     │
//	                     no
//	                     ▼
//	        root in settings.json's backlogOfferOff? ── yes ─▶ declined quietly:
//	                     │                                     header tag, status line
//	                     no
//	                     ▼
//	          "No backlog in <name>" confirm
//	             │ y / enter          │ n / esc               │ d
//	             ▼                    ▼                       ▼
//	   create .cats-todo/todos.json   project store made      as n, and the root
//	   list shows it (empty)          unavailable: global     joins backlogOfferOff
//	                                  only (or "no backlog
//	                                  here" on --project)
//
// n is per launch: the question is cheap to answer, and a remembered "no" is one
// more piece of state deciding which backlog is on screen — the confusion the
// repo boundary exists to remove. d is for the repo where the question is no
// longer cheap because it comes every launch (one that only ever uses the global
// backlog). It is remembered per repo root, and it is never hidden: while it
// holds, the header carries a "backlog offer off" tag and the View panel
// (ctrl+l) has a row naming the repo, which is also where it is turned back on.
// Creating the backlog (`cats-todo init`) clears it.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// offerCreateBacklog opens the manager on the create-backlog confirm when the
// launch is scoped to a project whose root has no .cats-todo yet. It is applied
// by runTodoUI after newModel rather than inside it, so every test model built
// on a temp path that does not exist yet still opens on the list.
//
// A --global launch never asks: it has no project store to create. Neither does
// a launch with no project at all (the filesystem root), whose store is
// already unavailable.
//
// A root whose offer was turned off (d, or the View panel) is declined without
// asking — the same unavailable project store n leaves — and the status line
// says so on the way in, since this is the one launch-time decision the
// manager makes on the user's behalf.
func (m model) offerCreateBacklog() model {
	if m.ctx.Scope == launchGlobalOnly || !m.project.available() {
		return m
	}
	root := backlogRoot(m.project)
	if !projectBacklogMissing(root) {
		return m
	}
	m.offerRoot = root
	if loadSettings().offerIsOff(root) {
		m.offerOff = true
		m.declineProjectBacklog()
		m.setStatus(fmt.Sprintf("no backlog in %s — not asking here (ctrl+l turns the offer back on, `cats-todo init` creates one)",
			firstNonEmpty(baseName(root), "this project")), false)
		return m
	}
	m.confirmKind = confirmCreateBacklog
	m.stage = stageConfirm
	return m
}

// createProjectBacklog answers the offer with yes: write an empty todos.json,
// which creates .cats-todo/ on the way (store.save makes the directory). A
// failure — a read-only checkout, say — is reported and leaves the store as it
// was, so the backlog is still offered implicitly by the first save, which will
// then fail with the same words in the status line.
func (m *model) createProjectBacklog() {
	if m.project.todos == nil {
		// nil would marshal as `null`; an empty backlog is `[]`, the shape
		// init writes and every reader expects.
		m.project.todos = []Todo{}
	}
	if err := m.project.save(); err != nil {
		m.setStatus("could not create the backlog: "+err.Error(), true)
		return
	}
	// The offer no longer applies: the header tag and the View panel's row go
	// with it. Nothing to clear in settings.json — a root whose offer was off
	// is never asked, so a y here means it was on.
	m.offerRoot, m.offerOff = "", false
	m.setStatus(fmt.Sprintf("created %s — commit it with `git add %s` when you are ready",
		shortenHome(m.project.path), projectConfigDirName), false)
}

// declineProjectBacklog answers the offer with no: the project store becomes
// unavailable for this launch (an empty path, the state the header and the add
// form already render as "global only"), so nothing can create the directory
// behind the user's back by way of a save.
func (m *model) declineProjectBacklog() {
	root := backlogRoot(m.project)
	m.project = &store{scope: scopeProject}
	m.rebuildList()
	if !m.global.available() {
		// A --project launch: nothing left to show.
		m.setStatus("no backlog here — `cats-todo init` creates one, or relaunch with --global", true)
		return
	}
	m.setStatus(fmt.Sprintf("no backlog in %s — showing the global backlog only (`cats-todo init` creates one)",
		baseName(root)), false)
}

// declineProjectBacklogForGood answers the offer with d: decline as n does,
// and remember the root in settings.json so later launches do not ask. A
// failed write still declines — the user said no, and that much holds for this
// launch — but the status says the memory of it did not stick, rather than
// letting the next launch's question look like the key was ignored.
func (m *model) declineProjectBacklogForGood() {
	root := m.offerRoot
	m.declineProjectBacklog()
	if err := saveOfferOff(root, true); err != nil {
		m.setStatus("declined for this launch, but not remembered: "+err.Error(), true)
		return
	}
	m.offerOff = true
	m.setStatus(fmt.Sprintf("won't ask again in %s — the View panel (ctrl+l) turns the offer back on",
		firstNonEmpty(baseName(root), "this project")), false)
}

// offerOffNote is the header's " · backlog offer off" tag, drawn while this
// launch's root is on the remembered list. It is what keeps the remembered
// "no" from being hidden state: a repo showing the global backlog says why on
// every frame, and ctrl+l (named in the footer) is where it is undone.
func (m model) offerOffNote() string {
	if m.offerRoot == "" || !m.offerOff {
		return ""
	}
	return " · backlog offer off"
}

// viewCreateBacklog draws the offer. It names the full path it would create, so
// the answer is about a place, not a guess, and says why the walk stopped where
// it did when that was a repo root — the user who had a backlog further up the
// tree needs to hear that it is deliberately no longer used.
func (m model) viewCreateBacklog() string {
	root := backlogRoot(m.project)
	var b strings.Builder
	b.WriteString(titleStyle.Render("No backlog in " + firstNonEmpty(baseName(root), "this project")))
	b.WriteString("\n\n")
	b.WriteString(m.wrapToPane(nameStyle, "  "+shortenHome(root)+" has no "+projectConfigDirName+" directory."))
	b.WriteString("\n")
	if isRepoRoot(root) {
		b.WriteString(m.wrapToPane(descStyle, "  The search for a backlog stops at the repo root, so one further up the tree is not used here."))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.wrapToPane(nameStyle, "  Create "+shortenHome(m.project.path)+"?"))
	b.WriteString("\n\n")
	decline := "continue with the global backlog"
	if !m.global.available() {
		decline = "continue without a backlog"
	}
	// The third answer names the repo it is remembered for, so it reads as the
	// per-repo choice it is rather than a global "never ask". Laid out by
	// footerRows, which wraps to a second line before conceding a segment:
	// nothing on this screen is hit-tested, and an answer that silently fell
	// off a narrow pane would be a key the user is never told about.
	rows := m.footerRows([]string{"y create", "n / esc " + decline,
		"d don't ask again in " + firstNonEmpty(baseName(root), "this project")})
	for i, row := range rows {
		rows[i] = footerStyle.Render(row)
	}
	b.WriteString(strings.Join(rows, "\n"))
	return b.String()
}

// isRepoRoot reports whether dir is a checkout's root (.git as a directory, or
// the file a linked worktree or submodule has) — the same test the root walk
// stops on.
func isRepoRoot(dir string) bool {
	if dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}
