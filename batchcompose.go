// batchcompose.go — the batch composer: pick prompts, order them, set the
// batch up, drop it.
//
// Two panes side by side, the batch's settings under the right one, and a
// button row:
//
//	CatsTodo v0.39.0 - New batch
//
//	 Backlog │ Next List  ctrl+g        │ Batch · 3 prompts
//	╎🔍 filter                  ╎ 3/12   │ ⠿  1. Fix flaky drop test        ▲ ⚙
//	 [-] all · 3 of 12 picked            │ ⠿  2. Rename fuzzyList headings
//	                                    │ ⠿  3. N-014 Tidy promptsel…      ✚
//	 Project                            │
//	❯[x] Fix flaky drop test              │ order: manual · s sorts A→Z
//	 [x] Rename fuzzyList headings        │
//	 [ ] ▲ Add worktree cleanup command   │ Name     nightly cleanup
//	 [ ] Draft blog notes · info          │ Deliver  ( ) all at once  ( ) one prompt  (•) loop, in order
//	                                    │ …        (the loop's five rows while Deliver says loop)
//	                                    │ Target   ＋ New Claude Code session on a new worktree
//	                                    │ Session  ⚙ sonnet · high
//	                                    │ When     tomorrow 9:00  → Sat 09:00
//
//	  ▶ Drop now shift+enter  ◷ Schedule ctrl+s  ⇅ A→Z  ☰ Batches ctrl+k  ✕ Cancel esc
//	  <note line>
//	  <footer: the keys of whichever region holds the focus>
//
// Below composerSplitMin columns the two panes do not fit side by side without
// cutting every title to a stub, so they take turns instead: a "Pick · Batch"
// switcher on the line under the title, and tab (or a click on it) moves
// between them. The regions and their keys are the same in both layouts; only
// how many are on screen at once changes.
//
// Side by side, the │ rule between the panes is a splitter: press anywhere on
// it (its three cells, any body row) and drag, and the Pick pane takes the
// columns left of the pointer. Neither pane can be squeezed past its minimum
// (batchPickMinW, batchPaneMinW). Where it is let go is saved as a fraction of
// the width (settings.json's batchSplit), so the next composer, at any width,
// opens split the same way.
//
// A checkbox is membership. There is no "add →" step between the panes: the
// right pane is simply the checked rows, in the order they were checked, so
// the only way for the two to disagree would be a bug. Order is then the right
// pane's business — dragged, alt+↑/↓, or sorted once by title. The sort is an
// action, not a lens: the order it leaves is an ordinary order that can be
// dragged afterwards, because a batch's order is what gets delivered and has to
// be something the user can see and edit, not a view over something else.
//
// Next List items can be picked beside backlog prompts. They become backlog
// prompts only when the batch is dropped or scheduled (nextItemAsPrompt), so a
// composer abandoned with esc has written nothing anywhere.
//
// ▶ Drop now asks before it sends: a dialog spells the whole flow out in
// sentences, and only its confirm drops (batchconfirm.go).
//
// When is the one row that decides which button applies. Empty means now, and
// ▶ Drop now is live; a time (anything parseScheduleTime reads) means later,
// and ◷ Schedule is. The other is greyed and says why when pressed, rather
// than one silently winning: a batch dropped now when the row said 3am, or
// scheduled when the row was forgotten, is exactly the surprise a greyed chip
// is there to prevent.
//
// The same composer edits a batch that has not gone yet — scheduled, missed,
// or unscheduled (Batch.editable) — opened from the Batches page. It is then
// holding bc.edit, the record as it was read, and saving is a swap against
// that record (swapBatch): if another pane fired, edited or deleted the batch
// meanwhile, the save says so instead of writing over it.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// composerSplitMin is the narrowest pane the two panes share side by side. At
// 100 each gets about 48 columns, which holds a title of useful length; below
// it they take turns (see the file comment).
const composerSplitMin = 100

// The Pick pane's two sources.
const (
	batchSrcBacklog = iota
	batchSrcNext
)

// The composer's regions, in tab order: where the keys go.
const (
	batchFocusPick = iota
	batchFocusBatch
	batchFocusSettings
	batchFocusButtons
	batchFocusCount
)

// The settings rows under the Batch pane. These are the rows' identities;
// which are drawn, and in what order, is setRows' business, since the loop's
// five rows are there only while Deliver says loop.
const (
	batchSetName = iota
	batchSetDeliver
	batchSetTarget
	batchSetSession
	batchSetWhen
	batchSetLoop    // same session / fresh each
	batchSetBetween // the between command, and "after the last too"
	batchSetPause
	batchSetMaxWait
	batchSetOnFail
	batchSetCount
)

// batchSetLabels are the settings rows' labels, by identity.
var batchSetLabels = [batchSetCount]string{"Name", "Deliver", "Target", "Session", "When",
	"Loop", "Between", "Pause", "Max wait", "On fail"}

// setRows is the settings rows drawn, top to bottom. The loop's rows sit right
// under Deliver because they are the rest of the answer to it: "loop" alone
// says nothing about how each prompt is followed.
func (bc batchComposer) setRows() []int {
	rows := []int{batchSetName, batchSetDeliver}
	if bc.deliver == deliverLoop {
		rows = append(rows, batchSetLoop, batchSetBetween, batchSetPause, batchSetMaxWait, batchSetOnFail)
	}
	return append(rows, batchSetTarget, batchSetSession, batchSetWhen)
}

// setField is the text box on the settings row that holds the keys, or nil on
// a row without one.
func (bc *batchComposer) setField() *textinput.Model {
	if bc.focus != batchFocusSettings {
		return nil
	}
	switch bc.setRow {
	case batchSetName:
		return &bc.name
	case batchSetWhen:
		return &bc.when
	case batchSetBetween:
		return &bc.between
	case batchSetPause:
		return &bc.pause
	case batchSetMaxWait:
		return &bc.maxWait
	}
	return nil
}

// moveSetRow moves the settings highlight by delta through the rows drawn.
func (bc *batchComposer) moveSetRow(delta int) {
	rows := bc.setRows()
	i := max(slices.Index(rows, bc.setRow), 0)
	bc.setRow = rows[max(min(i+delta, len(rows)-1), 0)]
}

// The button row, in order (see batchActions).
const (
	batchBtnDrop = iota
	batchBtnSchedule
	batchBtnSort
	batchBtnBatches
	batchBtnCancel
)

// batchDeliverModes is the Deliver row's ring, in the order its radios are
// drawn.
var batchDeliverModes = []string{deliverEach, deliverCombined, deliverLoop}

// deliverRadios are the Deliver row's radio labels, in batchDeliverModes'
// order: shorter than deliverLabel, since three have to share the row beside
// their label.
func deliverRadios() []string {
	return []string{"all at once", "one prompt", "loop, in order"}
}

// The loop rows' radios, in drawn order: the Loop row's two sessions and the
// On fail row's two answers.
var (
	loopSessionRadios = []string{"same session", "fresh each"}
	loopFailRadios    = []string{"stop", "skip and go on"}
)

// The loop's text boxes, drawn at a fixed width so what follows them on the
// row (the checkbox, the "→ 30s" note) stands in one column and a click on it
// can be measured.
const (
	loopBetweenBoxW = 24
	loopShortBoxW   = 12
)

// radioRow draws a row of radios, the chosen one at the value style, and
// reports where each starts (for the pointer), in cells from the row's start.
func radioRow(labels []string, chosen int, val lipgloss.Style) (string, []int) {
	var b strings.Builder
	var starts []int
	x := 0
	for i, l := range labels {
		if i > 0 {
			b.WriteString("  ")
			x += 2
		}
		radio, st := "( ) ", descStyle
		if i == chosen {
			radio, st = "(•) ", val
		}
		starts = append(starts, x)
		b.WriteString(st.Render(radio + l))
		x += lipgloss.Width(radio + l)
	}
	return b.String(), starts
}

// radioAt is the radio a click at col lands on: the last one starting at or
// before it.
func radioAt(starts []int, col int) int {
	i := 0
	for j, st := range starts {
		if col >= st {
			i = j
		}
	}
	return i
}

// batchCand is one prompt the composer can pick: a backlog prompt (ref set) or
// a Next List item (next.ID set). The Pick pane's rows and the Batch pane's
// rows are both made of these, so a pick carries everything the right pane
// draws without going back to a store on every frame.
type batchCand struct {
	ref     todoRef
	next    nextItem
	title   string
	session *SessionOpts
	marks   []annotMark
	// why is set on a row that is listed but cannot be picked, and says why —
	// the refusal is on the row before the press, and in words after it.
	why string
}

// key is the pick's identity across rebuilds: the Pick pane is rebuilt on
// every toggle and every source switch, and membership has to survive both.
func (c batchCand) key() string {
	if c.next.ID != "" {
		return "n:" + c.next.ID
	}
	return fmt.Sprintf("b:%d:%s", c.ref.scope, c.ref.id)
}

// batchComposer is the open composer. Its zero value is "not open"; everything
// in it lives and dies with the visit, except the draft settings a trip to the
// target picker or the session panel leaves and comes back to.
type batchComposer struct {
	// from is the screen esc goes back to.
	from   uiStage
	source int
	pick   fuzzyList
	cands  []batchCand // the current source's rows; a listItem's ref indexes this
	// The Next List is read once per visit, the first time its tab is shown.
	nextItems  []nextItem
	nextErr    string
	nextLoaded bool

	picked []batchCand // the batch, in delivery order
	cursor int         // the Batch pane's highlighted row
	top    int         // the first Batch row drawn, when they outrun the pane

	focus  int
	setRow int
	btn    int

	name    textinput.Model
	when    textinput.Model
	deliver string
	// The loop's options (see LoopOpts), edited on the rows setRows shows
	// only for a loop. Kept when Deliver moves off loop and back, so a look
	// at the other modes costs nothing typed here.
	fresh       bool
	between     textinput.Model
	betweenLast bool
	pause       textinput.Model
	maxWait     textinput.Model
	onFailSkip  bool
	target      dropTarget
	session     SessionOpts
	// sorted says the order is the A→Z sort's, so the order line can say so.
	// Any move clears it: the order is the user's again.
	sorted bool

	note    string
	noteErr bool

	// A drag in the Batch pane: the pick in the hand, and whether it moved.
	dragging  bool
	dragKey   string
	dragMoved bool
	// splitDrag is a drag of the splitter between the panes; the share it
	// sets lives on the model (m.batchSplit), since it outlives the draft.
	splitDrag bool
	// splitClickAt is when the last press on the splitter landed, so the next
	// one can tell whether it is the second of a double-click, which puts the
	// split back to its default (splitPressCount). Zero when there is no press
	// to pair with: none yet, the last one moved the rule, or it was itself
	// the second of a pair.
	splitClickAt time.Time

	// edit is the record being edited, exactly as it was read, or the zero
	// Batch for a new one. Saving swaps against it (see the file comment),
	// and the tick leaves it alone while it is open (fireDueBatches).
	edit Batch

	// confirm is the dialog ▶ Drop now opens: the batch's whole flow in
	// sentences, asked before anything is sent (batchconfirm.go). Modal
	// while open; the draft behind it is untouched.
	confirm batchDropConfirm
}

// defaultBatchTarget is the target a new batch starts on: a new Claude Code
// session, the picker's own first row, so a batch is droppable without a trip
// to the picker.
func defaultBatchTarget() dropTarget {
	return dropTarget{kind: targetNewSession, command: "claude", label: newSessionAgents[0].label}
}

// beginBatchCompose opens the composer with preset already picked, on source.
func (m model) beginBatchCompose(from uiStage, source int, preset []batchCand) (tea.Model, tea.Cmd) {
	ti := newTextInput()
	ti.Prompt = ""
	ti.Placeholder = "optional"
	ti.CharLimit = 80
	wi := newTextInput()
	wi.Prompt = ""
	wi.Placeholder = "now — or 15:30 · in 2h · tomorrow 9:00"
	wi.CharLimit = 40
	box := func(placeholder string, limit int) textinput.Model {
		t := newTextInput()
		t.Prompt = ""
		t.Placeholder = placeholder
		t.CharLimit = limit
		return t
	}
	bc := batchComposer{
		from:    from,
		source:  source,
		name:    ti,
		when:    wi,
		between: box("none — e.g. /compact", 200),
		pause:   box("none — e.g. 30s", 12),
		maxWait: box("no limit — e.g. 2h", 12),
		// A new batch starts as a loop in the same session: the one mode
		// that is safe for any target and any count (all at once refuses a
		// running pane with more than one prompt) and that never sets two
		// prompts working on the tree at once. Only the composer's starting
		// radio changes. deliverEach stays the stored zero value, so records
		// already in batches.json keep meaning what they meant, and
		// ⧉ Duplicate/edit copy b.Deliver over this.
		deliver: deliverLoop,
		target:  defaultBatchTarget(),
		picked:  preset,
	}
	bc.pick = newFuzzyList("filter", nil)
	bc.pick.checkboxes = true
	m.batch = bc
	m.clearHover()
	m.stage = stageBatchCompose
	m.rebuildBatchPick()
	m.sizeBatchCompose()
	return m, m.setBatchFocus(batchFocusPick)
}

// leaveBatchCompose goes back to the screen the composer was opened from. The
// draft goes with it: a composer is a gesture, not a document.
func (m *model) leaveBatchCompose() {
	from := m.batch.from
	m.batch = batchComposer{}
	m.pickForBatch, m.sessForBatch = false, false
	switch from {
	case stageNextList:
		m.stage = stageNextList
		m.next.resize(m.width, m.height)
	case stageBatches:
		m.openBatchesPage()
	default:
		m.backToList()
	}
}

// batchSay sets the composer's note line.
func (m *model) batchSay(s string, isErr bool) {
	m.batch.note, m.batch.noteErr = s, isErr
}

// --- The Pick pane ------------------------------------------------------------

// isPicked reports whether key is in the batch.
func (bc batchComposer) isPicked(key string) bool {
	return slices.ContainsFunc(bc.picked, func(c batchCand) bool { return c.key() == key })
}

// rebuildBatchPick rebuilds the Pick pane's rows for the current source,
// keeping the query and the highlight.
//
// Only open prompts are listed. Done and frozen ones are closed work — a done
// backlog can be hundreds of rows — and listing them to refuse them would bury
// the rows that can be picked. An info prompt is open but is a note, not work,
// so it is listed dimmed with the reason, since it is exactly the row someone
// would expect to find and wonder about.
func (m *model) rebuildBatchPick() {
	bc := &m.batch
	var items []listItem
	bc.cands = bc.cands[:0]
	add := func(c batchCand, it listItem) {
		it.ref = len(bc.cands)
		it.selectable = true
		it.marked = bc.isPicked(c.key())
		if c.why != "" {
			it.dim = true
			it.tag = c.why
		}
		bc.cands = append(bc.cands, c)
		items = append(items, it)
	}
	// The name is cut to the pane here, like the Next List page's rows: a row
	// that wrapped would push every row under it a line below where the
	// pointer's hit-test believes it is.
	room := func(extra int) int {
		w := m.batchGeom().pickW
		if w <= 0 {
			return 60
		}
		// The checkbox column: the box and the space after it.
		box := lipgloss.Width(checkOff) + 1
		return max(w-indentWidth-box-extra-2, 8)
	}

	switch bc.source {
	case batchSrcBacklog:
		stores := []*store{m.project, m.global}
		open := func(s *store) int {
			n := 0
			for _, t := range s.todos {
				if !t.closed() {
					n++
				}
			}
			return n
		}
		headed := open(m.project) > 0 && open(m.global) > 0
		for _, s := range stores {
			if headed && open(s) > 0 {
				items = append(items, listItem{name: s.scope.String()})
			}
			for _, t := range s.todos {
				if t.closed() {
					continue
				}
				c := batchCand{
					ref:     todoRef{scope: s.scope, id: t.ID},
					title:   firstNonEmpty(t.Title, firstLine(t.Prompt, 60)),
					session: t.Session,
					marks:   annotMarksFor(t),
				}
				tag := ""
				switch {
				case t.Info:
					c.why = "info — a note, not work"
				case t.Schedule != nil && !t.Schedule.Missed:
					// Pickable, but the double booking is said before the
					// batch is saved: this prompt will also fire on its own.
					tag = "◷ " + formatScheduleTime(t.Schedule.At, time.Now())
				}
				marksW := 0
				for _, mk := range c.marks {
					marksW += lipgloss.Width(mk.text) + 1
				}
				tagW := 0
				if tag != "" || c.why != "" {
					tagW = lipgloss.Width(firstNonEmpty(c.why, tag)) + 3
				}
				it := listItem{
					name:   truncate(c.title, room(marksW+tagW)),
					annots: c.marks,
					search: t.Prompt,
				}
				if tag != "" {
					it.tag = tag
				}
				add(c, it)
			}
		}
	case batchSrcNext:
		if !bc.nextLoaded {
			bc.nextItems, _, bc.nextErr = loadNextList(m.nextListRoot())
			bc.nextLoaded = true
		}
		section := ""
		for _, ni := range bc.nextItems {
			if ni.Section != section {
				section = ni.Section
				items = append(items, listItem{name: section})
			}
			flat := collapseLines(ni.Text)
			c := batchCand{next: ni, title: nextItemTitle(ni)}
			add(c, listItem{
				name:       truncate(flat, room(lipgloss.Width(ni.ID)+1+nextValueMarkWidth+1)),
				badge:      ni.ID,
				badgeStyle: nextValueStyle(ni.Value),
				annots:     []annotMark{nextValueMark(ni.Value)},
				search:     strings.Join([]string{ni.ID, ni.Value, ni.Section, flat}, " "),
			})
		}
	}
	bc.pick.setItems(items)
}

// pickEmptyMsg is what the Pick pane says when it has no rows.
func (m model) pickEmptyMsg() string {
	if m.batch.source == batchSrcNext && m.batch.nextErr != "" {
		return m.batch.nextErr
	}
	if strings.TrimSpace(m.batch.pick.input.Value()) != "" {
		return "nothing matched"
	}
	return "no open prompts to pick"
}

// toggleBatchCand checks or unchecks candidate i. Checking appends: the batch's
// order starts as the order things were picked in, which is usually the order
// they came to mind.
func (m *model) toggleBatchCand(i int) {
	bc := &m.batch
	if i < 0 || i >= len(bc.cands) {
		return
	}
	c := bc.cands[i]
	if c.why != "" {
		m.batchSay("can't pick that one: "+c.why, false)
		return
	}
	key := c.key()
	if j := slices.IndexFunc(bc.picked, func(p batchCand) bool { return p.key() == key }); j >= 0 {
		bc.picked = slices.Delete(bc.picked, j, j+1)
		bc.cursor = min(bc.cursor, max(len(bc.picked)-1, 0))
		m.batchSay("", false)
	} else {
		bc.picked = append(bc.picked, c)
		bc.sorted = false
		m.batchSay("", false)
	}
	m.rebuildBatchPick()
}

// toggleBatchAll is [ ] all: every visible pickable row in, or — when they are
// all in already — every visible row out. "Visible" is the filter's answer, so
// filtering first and then pressing it picks exactly what matched.
func (m *model) toggleBatchAll() {
	bc := &m.batch
	var vis []int
	for _, s := range bc.pick.filtered {
		if s.item.selectable && bc.cands[s.item.ref].why == "" {
			vis = append(vis, s.item.ref)
		}
	}
	if len(vis) == 0 {
		m.batchSay("nothing here to pick", false)
		return
	}
	all := true
	for _, i := range vis {
		if !bc.isPicked(bc.cands[i].key()) {
			all = false
			break
		}
	}
	for _, i := range vis {
		c := bc.cands[i]
		in := bc.isPicked(c.key())
		switch {
		case all && in:
			key := c.key()
			bc.picked = slices.DeleteFunc(bc.picked, func(p batchCand) bool { return p.key() == key })
		case !all && !in:
			bc.picked = append(bc.picked, c)
			bc.sorted = false
		}
	}
	bc.cursor = min(bc.cursor, max(len(bc.picked)-1, 0))
	m.rebuildBatchPick()
	m.batchSay("", false)
}

// pickCounts is the all-row's arithmetic: picked among the visible rows, and
// how many visible rows can be picked.
func (bc batchComposer) pickCounts() (picked, pickable int) {
	for _, s := range bc.pick.filtered {
		if !s.item.selectable || bc.cands[s.item.ref].why != "" {
			continue
		}
		pickable++
		if s.item.marked {
			picked++
		}
	}
	return picked, pickable
}

// switchBatchSource flips the Pick pane between the backlog and the Next List.
// The query is cleared: a filter typed for one source is words about the other.
func (m *model) switchBatchSource(src int) {
	if m.batch.source == src {
		return
	}
	m.batch.source = src
	m.batch.pick.input.SetValue("")
	m.batch.pick.cursor, m.batch.pick.top = 0, 0
	m.rebuildBatchPick()
	m.sizeBatchCompose()
}

// --- The Batch pane -----------------------------------------------------------

// moveBatchPick moves the highlighted pick by delta, keeping the highlight on
// it.
func (m *model) moveBatchPick(delta int) {
	bc := &m.batch
	j := bc.cursor + delta
	if bc.cursor < 0 || bc.cursor >= len(bc.picked) || j < 0 || j >= len(bc.picked) {
		return
	}
	bc.picked[bc.cursor], bc.picked[j] = bc.picked[j], bc.picked[bc.cursor]
	bc.cursor = j
	bc.sorted = false
	m.ensureBatchVisible()
}

// removeBatchPick takes the highlighted pick out of the batch (and so unchecks
// it on the left).
func (m *model) removeBatchPick() {
	bc := &m.batch
	if bc.cursor < 0 || bc.cursor >= len(bc.picked) {
		m.batchSay("nothing to remove", false)
		return
	}
	title := bc.picked[bc.cursor].title
	bc.picked = slices.Delete(bc.picked, bc.cursor, bc.cursor+1)
	bc.cursor = min(bc.cursor, max(len(bc.picked)-1, 0))
	m.rebuildBatchPick()
	m.ensureBatchVisible()
	m.batchSay("removed “"+truncate(title, 40)+"”", false)
}

// sortBatchPicks sorts the batch by title, once. The highlight stays on the
// pick it was on, wherever the sort put it.
func (m *model) sortBatchPicks() {
	bc := &m.batch
	if len(bc.picked) < 2 {
		m.batchSay("nothing to sort", false)
		return
	}
	var keep string
	if bc.cursor >= 0 && bc.cursor < len(bc.picked) {
		keep = bc.picked[bc.cursor].key()
	}
	slices.SortStableFunc(bc.picked, func(a, b batchCand) int {
		return strings.Compare(strings.ToLower(a.title), strings.ToLower(b.title))
	})
	bc.cursor = max(slices.IndexFunc(bc.picked, func(c batchCand) bool { return c.key() == keep }), 0)
	bc.sorted = true
	m.ensureBatchVisible()
	m.batchSay("sorted A→Z — drag or alt+↑/↓ to adjust", false)
}

// ensureBatchVisible scrolls the Batch pane so its highlight is drawn.
func (m *model) ensureBatchVisible() {
	bc := &m.batch
	n := m.batchGeom().batchRows
	if n <= 0 {
		return
	}
	if bc.cursor < bc.top {
		bc.top = bc.cursor
	}
	if bc.cursor >= bc.top+n {
		bc.top = bc.cursor - n + 1
	}
	bc.top = max(min(bc.top, len(bc.picked)-n), 0)
}

// --- Settings -----------------------------------------------------------------

// cycleBatchDeliver steps the Deliver radio.
func (m *model) cycleBatchDeliver(delta int) {
	m.batch.deliver = cycleValue(batchDeliverModes, m.batch.deliver, delta)
}

// beginBatchTarget opens the ordinary target picker in batch flavour: enter
// records the row on the draft instead of dropping (see chooseTarget).
func (m model) beginBatchTarget() (tea.Model, tea.Cmd) {
	if m.client == nil {
		m.batchSay("cats control socket unavailable — the batch can't be dropped from here", true)
		return m, nil
	}
	m.pickForBatch = true
	m.targets, m.targetList = m.buildTargets()
	// Land on the row the draft already has, so enter keeps the choice. A
	// draft aimed at a pane in another project finds its row folded away, so
	// the picker opens unfolded for it: the choice already made is the one
	// row it must never hide. A folded row is in m.targets (the search can
	// reach it) but not listed at rest, so it does not count as found.
	same := func(t dropTarget) bool {
		return t.kind == m.batch.target.kind && t.command == m.batch.target.command &&
			t.worktree == m.batch.target.worktree && t.pane == m.batch.target.pane
	}
	if m.batch.target.kind == targetExistingPane && !slices.ContainsFunc(m.targets, func(t dropTarget) bool { return same(t) && !t.folded }) {
		m.targets, m.targetList = m.buildTargetsFor(true)
	}
	for i, t := range m.targets {
		if same(t) {
			m.targetList.selectRef(i)
			break
		}
	}
	m.stage = stageTarget
	return m, textinput.Blink
}

// chooseBatchTarget is the picker's enter in batch flavour.
func (m model) chooseBatchTarget(t dropTarget) (tea.Model, tea.Cmd) {
	m.pickForBatch = false
	m.batch.target = t
	m.stage = stageBatchCompose
	m.sizeBatchCompose()
	m.batchSay("target: "+t.label, false)
	return m, m.setBatchFocus(m.batch.focus)
}

// beginBatchSession opens the ⚙ panel on the batch's own options. The panel
// edits m.formSession, so it is seeded with a clone and read back on the way
// out (see closeSession), the way the list-opened panel works.
func (m model) beginBatchSession() (tea.Model, tea.Cmd) {
	m.formSession = m.batch.session.clone()
	m.sessForBatch = true
	m.batch.name.Blur()
	m.batch.pick.input.Blur()
	return m.beginSession()
}

// closeBatchSession is the panel's way back to the composer.
func (m model) closeBatchSession() (tea.Model, tea.Cmd) {
	m.batch.session = m.formSession.clone()
	m.formSession = SessionOpts{}
	m.sessForBatch = false
	m.stage = stageBatchCompose
	m.sizeBatchCompose()
	return m, m.setBatchFocus(m.batch.focus)
}

// batchSessionNote is the settings block's aside about options: which picks
// the batch's options override (✱), or — for a combined drop, which has one
// session and so one setup — which picks bring options that will not apply.
func (m model) batchSessionNote() string {
	bc := m.batch
	n := 0
	for _, c := range bc.picked {
		if m.batchPickStar(c) {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	if bc.deliver == deliverCombined {
		return fmt.Sprintf("✱ %d with options of their own — one combined prompt uses only the batch's", n)
	}
	if bc.deliver == deliverLoop && !bc.fresh {
		return fmt.Sprintf("✱ %d whose own options the batch overrides · the finish is sent once, after the last", n)
	}
	return fmt.Sprintf("✱ %d whose own options the batch overrides", n)
}

// batchPickStar says whether a pick wears ✱: its own options are overridden by
// the batch's, or (combined) will not apply at all.
func (m model) batchPickStar(c batchCand) bool {
	if !c.session.configured() {
		return false
	}
	if m.batch.deliver == deliverCombined {
		return true
	}
	return len(overriddenFields(c.session, &m.batch.session)) > 0
}

// --- Dropping -------------------------------------------------------------------

// batchCommonWhy is what stops the batch going at all, now or later, or "".
func (m model) batchCommonWhy() string {
	bc := m.batch
	switch {
	case len(bc.picked) == 0:
		return "pick at least one prompt first — space on a row on the left"
	case m.client == nil:
		return "cats control socket unavailable — can't drop into a session"
	case !m.project.available() && !m.global.available():
		return noBacklogWhy
	case bc.deliver == deliverEach && bc.target.kind == targetExistingPane && len(bc.picked) > 1:
		// A running pane is one conversation. Handing it several prompts at
		// once is not "a session each", and typing them in one after another
		// without waiting would garble them — so say which ways there are.
		return "all at once gives each prompt its own session — pick a new-session target, or deliver as one prompt or a loop"
	case bc.deliver == deliverLoop && bc.fresh && bc.target.kind == targetExistingPane:
		return "a fresh session each needs a new-session target — pick one, or loop in the same session"
	case bc.deliver == deliverLoop:
		if _, err := normalizeLoopOpts(bc.loopOpts()); err != nil {
			return err.Error()
		}
	}
	return ""
}

// loopOpts is the loop rows as typed.
func (bc batchComposer) loopOpts() LoopOpts {
	o := LoopOpts{
		Fresh:       bc.fresh,
		Between:     bc.between.Value(),
		BetweenLast: bc.betweenLast,
		Pause:       bc.pause.Value(),
		MaxWait:     bc.maxWait.Value(),
	}
	if bc.onFailSkip {
		o.OnFail = loopOnFailSkip
	}
	return o
}

// setLoopOpts fills the loop rows from a record's options.
func (bc *batchComposer) setLoopOpts(o LoopOpts) {
	bc.fresh, bc.betweenLast = o.Fresh, o.BetweenLast
	bc.between.SetValue(o.Between)
	bc.pause.SetValue(o.Pause)
	bc.maxWait.SetValue(o.MaxWait)
	bc.onFailSkip = o.OnFail == loopOnFailSkip
}

// batchWhenText is the When row as typed; empty means now.
func (bc batchComposer) batchWhenText() string {
	return strings.TrimSpace(bc.when.Value())
}

// batchDropWhy is why the batch cannot be dropped now as it stands, or "".
func (m model) batchDropWhy() string {
	if why := m.batchCommonWhy(); why != "" {
		return why
	}
	if w := m.batch.batchWhenText(); w != "" {
		return "the When row says “" + w + "” — ◷ Schedule (ctrl+s) sends it then; clear the row to drop now"
	}
	if m.dropping {
		return "a drop is still in progress…"
	}
	return ""
}

// batchScheduleWhy is why the batch cannot be scheduled as it stands, or "" —
// and, when it can, the fire time the When row names. A drop in flight is no
// reason to refuse: scheduling writes a record and sends nothing.
func (m model) batchScheduleWhy(now time.Time) (time.Time, string) {
	if why := m.batchCommonWhy(); why != "" {
		return time.Time{}, why
	}
	w := m.batch.batchWhenText()
	if w == "" {
		return time.Time{}, "type a time on the When row first — 15:30 · in 2h · tomorrow 9:00"
	}
	at, err := parseScheduleTime(w, now)
	if err != nil {
		return time.Time{}, err.Error()
	}
	return at, ""
}

// buildBatch turns the composer into a record: picked Next List items become
// backlog prompts (the one write it makes outside batches.json, so it comes
// after every check that could refuse), and the record gets its file. An edit
// keeps the record's identity — its ID and when it was made — so the page's
// row is the same batch before and after.
func (m *model) buildBatch() (Batch, error) {
	bc := m.batch
	b := Batch{
		ID:      newID(),
		Name:    strings.TrimSpace(bc.name.Value()),
		Created: time.Now(),
		Deliver: bc.deliver,
		Target:  batchTargetFrom(bc.target, m.ctx.projectDir()),
		Session: sessionPtr(bc.session),
	}
	if bc.edit.ID != "" {
		b.ID, b.Created = bc.edit.ID, bc.edit.Created
	}
	if bc.deliver == deliverLoop {
		// Already checked by batchCommonWhy, which every caller runs first;
		// normalised here for what is stored (trimmed, the checkbox off
		// with no command to run).
		o, err := normalizeLoopOpts(bc.loopOpts())
		if err != nil {
			return Batch{}, err
		}
		b.Loop = &o
	}
	anyProject := false
	for _, c := range bc.picked {
		ref := c.ref
		if c.next.ID != "" {
			var err error
			if ref, err = m.nextItemAsPrompt(c.next); err != nil {
				return Batch{}, errors.New(c.next.ID + ": " + err.Error())
			}
		}
		if ref.scope == scopeProject {
			anyProject = true
		}
		b.Items = append(b.Items, BatchItem{Scope: batchScopeName(ref.scope), ID: ref.id, Title: c.title})
	}
	// The record lives with the project whenever it touches the project: that
	// is where someone looking for what happened to these prompts will be.
	// It is also the only file a project prompt can be named from — the
	// global file is read by managers in every project, and "project" there
	// would mean whichever one happened to read it.
	b.scope = scopeGlobal
	if (anyProject || !m.global.available()) && m.project.available() {
		b.scope = scopeProject
	}
	return b, nil
}

// errBatchChanged is a lost swap on an edit: the record is no longer the one
// the composer opened.
var errBatchChanged = errors.New("this batch changed in another pane since it was opened (it may have fired) — ctrl+k to see it as it is now")

// saveEdit writes next over the record the composer is editing, under the
// claim rule: only while the record is still the one that was opened. A
// record that has to move file (the edit added a project prompt to a global
// batch, or took the last one out of a project batch) is taken out of the old
// file the same way and written into the new one.
func (m *model) saveEdit(next Batch) error {
	orig := m.batch.edit
	old := m.batchStoreForScope(orig.scope)
	var won bool
	var err error
	if orig.scope == next.scope {
		won, err = old.swapBatch(orig, next)
	} else if won, err = old.takeBatch(orig); err == nil && won {
		err = m.batchStoreForScope(next.scope).put(next)
	}
	switch {
	case err != nil:
		return fmt.Errorf("could not save the batch: %w", err)
	case !won:
		return errBatchChanged
	}
	return nil
}

// clearSpentMarks drops the list selection that became this batch. It has done
// its job; left standing it would make the next ctrl+k (or ctrl+o) act on
// prompts that are now done or spoken for.
func (m *model) clearSpentMarks() {
	if m.batch.from == stageList && m.markCount() > 0 {
		m.clearMarks()
		m.rebuildList()
	}
}

// dropBatch is ▶ Drop now once its dialog is confirmed (askDropBatch opens
// it): validate again, build the record, and start the chain (launchBatch).
// An edited batch is claimed first, so a batch that fired in another pane
// while it was open here is not sent a second time.
func (m model) dropBatch() (tea.Model, tea.Cmd) {
	if why := m.batchDropWhy(); why != "" {
		m.batchSay(why, true)
		return m, nil
	}
	if why := m.batchTargetGoneWhy(); why != "" {
		m.batchSay(why, true)
		return m, nil
	}
	b, err := m.buildBatch()
	if err != nil {
		m.batchSay(err.Error(), true)
		return m, nil
	}
	if b.Deliver == deliverLoop {
		// Made a running loop before the claim, so the claim carries its
		// driver: an edited loop is never on disk as running with nobody's
		// name on it, which another manager would take for an orphan.
		b = loopRecord(b, time.Now())
	}
	if m.batch.edit.ID != "" {
		claimed := b
		claimed.State = batchRunning
		if err := m.saveEdit(claimed); err != nil {
			m.batchSay(err.Error(), true)
			return m, nil
		}
	}
	m.clearSpentMarks()
	return m.launchBatch(b)
}

// batchTargetGoneWhy checks a running-pane target against pane.list at the
// moment ▶ Drop now is pressed, and says why it cannot be dropped into, or "".
//
// The target is whatever the composer opened with, and a composer can open on
// a pane that has since closed. ⧉ Duplicate and ✎ Edit copy the old record's
// target, and a live run found one aimed at a pane closed an hour before
// (N-074). Without this check every step failed with `unknown pane 356` and
// left a ✗ record behind. The scheduled fire already checks the same thing
// (scheduledPaneAgent). This is the composer's own drop catching it before
// anything is written, in the same words for the same two cases.
//
// It is here, and not in batchDropWhy, because that one also greys the
// button on every frame, and this costs a round trip to cats. A socket error
// says nothing either way: the drop goes ahead and reports whatever the
// socket then says.
func (m model) batchTargetGoneWhy() string {
	t := m.batch.target
	if t.kind != targetExistingPane || m.client == nil {
		return ""
	}
	panes, err := m.client.paneList()
	if err != nil {
		return ""
	}
	p, ok := findPane(panes, t.pane)
	switch {
	case !ok:
		return "the target pane is gone — enter on the Target row to pick another"
	case !isDropAgent(p):
		return "the target pane's agent has exited — enter on the Target row to pick another"
	}
	return ""
}

// scheduleBatch is ◷ Schedule (ctrl+s): validate the When row, build the
// record, and write it as scheduled. The tick (fireDueBatches) does the rest.
//
// With the When row empty the refusal also moves the keys there, since that is
// the one row the press was asking about.
func (m model) scheduleBatch() (tea.Model, tea.Cmd) {
	now := time.Now()
	at, why := m.batchScheduleWhy(now)
	if why != "" {
		m.batchSay(why, true)
		if m.batchCommonWhy() == "" {
			m.batch.setRow = batchSetWhen
			return m, m.setBatchFocus(batchFocusSettings)
		}
		return m, nil
	}
	b, err := m.buildBatch()
	if err != nil {
		m.batchSay(err.Error(), true)
		return m, nil
	}
	b.State, b.At = batchScheduled, at
	if m.batch.edit.ID != "" {
		err = m.saveEdit(b)
	} else {
		err = m.batchStoreForScope(b.scope).put(b)
		if err != nil {
			err = fmt.Errorf("could not save the batch: %w", err)
		}
	}
	if err != nil {
		m.batchSay(err.Error(), true)
		return m, nil
	}
	m.clearSpentMarks()
	verb := "scheduled"
	if m.batch.edit.ID != "" {
		verb = "rescheduled"
	}
	m.leaveBatchCompose()
	// The list's ⧉ marks read the file this just wrote.
	m.rebuildList()
	m.batchStatus(fmt.Sprintf("batch %s %s for %s — %d prompt%s, ctrl+k to see it",
		b.displayName(), verb, formatScheduleTime(at, now), len(b.Items), plural(len(b.Items))), false)
	return m, nil
}

// nextItemAsPrompt is the backlog prompt a picked Next List item becomes: the
// open copy already in the backlog when there is one (the one ⤓ Add would
// refuse to duplicate), or a new one saved the way ⤓ Add saves it.
func (m *model) nextItemAsPrompt(it nextItem) (todoRef, error) {
	if ref, _, ok := m.nextBacklogCopy(it); ok {
		return ref, nil
	}
	return m.saveNextItem(it, annots{})
}

// --- Keys -----------------------------------------------------------------------

// setBatchFocus moves the keys to region f, and the text cursors with them: the
// Pick pane's query box holds them only while the Pick pane does, and the name
// box only on its own row.
func (m *model) setBatchFocus(f int) tea.Cmd {
	bc := &m.batch
	bc.focus = f
	bc.pick.input.Blur()
	for _, t := range []*textinput.Model{&bc.name, &bc.when, &bc.between, &bc.pause, &bc.maxWait} {
		t.Blur()
	}
	// A row hidden since it was last focused (Deliver moved off loop) is not
	// somewhere the keys can be.
	if !slices.Contains(bc.setRows(), bc.setRow) {
		bc.setRow = batchSetDeliver
	}
	if f == batchFocusPick {
		return bc.pick.input.Focus()
	}
	if t := bc.setField(); t != nil {
		return t.Focus()
	}
	return nil
}

// cycleBatchFocus is tab / shift+tab. The Batch and Settings regions are
// skipped over nothing: an empty batch still has settings worth reaching.
func (m *model) cycleBatchFocus(delta int) tea.Cmd {
	f := (m.batch.focus + delta + batchFocusCount) % batchFocusCount
	cmd := m.setBatchFocus(f)
	// The narrow layout shows one pane at a time, and which one follows the
	// focus; the Pick pane's window is sized for the pane it is in.
	m.sizeBatchCompose()
	return cmd
}

func (m model) updateBatchCompose(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// The hand is on the keyboard: the Pick pane's hover card goes before the
	// key is read, as the list's does (updateList).
	m.clearHover()
	bc := &m.batch
	if bc.dragging {
		// A key ends a drag whose release went missing (the list's rule).
		bc.dragging = false
	}
	if bc.splitDrag {
		// The same rule for the splitter. Where it stands is kept for this
		// run but not saved: a release that went missing is not a decision.
		bc.splitDrag = false
	}
	// The drop dialog owns every key while it is up, as the form's context
	// menu does on its stage.
	if bc.confirm.open {
		return m.updateDropConfirm(msg)
	}
	s := msg.String()
	switch s {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		// The list's esc ladder: out of the button row, then clear a query,
		// and only then leave — and leaving picks behind takes a second press.
		if bc.focus == batchFocusButtons {
			return m, m.setBatchFocus(batchFocusPick)
		}
		if bc.focus == batchFocusPick && strings.TrimSpace(bc.pick.input.Value()) != "" {
			bc.pick.input.SetValue("")
			bc.pick.filter()
			return m, nil
		}
		return m.cancelBatchCompose()
	case "tab":
		return m, m.cycleBatchFocus(1)
	case "shift+tab":
		return m, m.cycleBatchFocus(-1)
	case "shift+enter", "alt+enter":
		// The list's drop chord, meaning the same thing here: send it —
		// once the dialog has said what sending it will do.
		return m.askDropBatch()
	case "ctrl+s":
		// The list's schedule chord.
		return m.scheduleBatch()
	case "ctrl+r":
		// The form's chord for the ⚙ panel.
		return m.beginBatchSession()
	case "ctrl+g":
		// The list's chord for the Next List page, here the Pick pane's
		// flip between the two sources.
		src := batchSrcNext
		if bc.source == batchSrcNext {
			src = batchSrcBacklog
		}
		m.switchBatchSource(src)
		cmd := m.setBatchFocus(batchFocusPick)
		m.sizeBatchCompose()
		return m, cmd
	case "ctrl+k":
		return m.openBatchesFromCompose()
	}

	switch bc.focus {
	case batchFocusPick:
		switch s {
		case "up", "ctrl+p":
			bc.pick.moveUp()
			return m, nil
		case "down", "ctrl+n":
			bc.pick.moveDown()
			return m, nil
		case "space", " ", "enter":
			// Space is the checkbox key, so the filter cannot hold a space;
			// fuzzy matching makes one unnecessary. Enter does the same, since
			// "the thing in front of me" on a checkbox row is the checkbox.
			m.toggleBatchCand(bc.pick.selectedIndex())
			return m, nil
		case "ctrl+a":
			m.toggleBatchAll()
			return m, nil
		}
		m.batchSay("", false)
		return m, bc.pick.editQuery(msg)
	case batchFocusBatch:
		switch s {
		case "up", "ctrl+p":
			bc.cursor = max(bc.cursor-1, 0)
			m.ensureBatchVisible()
		case "down", "ctrl+n":
			bc.cursor = min(bc.cursor+1, max(len(bc.picked)-1, 0))
			m.ensureBatchVisible()
		case "alt+up", "ctrl+up":
			m.moveBatchPick(-1)
		case "alt+down", "ctrl+down":
			m.moveBatchPick(1)
		case "delete", "backspace", "ctrl+x", "x":
			m.removeBatchPick()
		case "s":
			m.sortBatchPicks()
		}
		return m, nil
	case batchFocusSettings:
		switch s {
		case "up", "ctrl+p":
			bc.moveSetRow(-1)
			return m, m.setBatchFocus(batchFocusSettings)
		case "down", "ctrl+n":
			bc.moveSetRow(1)
			return m, m.setBatchFocus(batchFocusSettings)
		}
		switch bc.setRow {
		case batchSetName:
			if s == "enter" {
				bc.moveSetRow(1)
				return m, m.setBatchFocus(batchFocusSettings)
			}
			var cmd tea.Cmd
			bc.name, cmd = bc.name.Update(msg)
			return m, cmd
		case batchSetDeliver:
			switch s {
			case "left":
				m.cycleBatchDeliver(-1)
			case "right", "space", " ", "enter":
				m.cycleBatchDeliver(1)
			}
			// The loop's rows come and go with it, which moves the rows
			// under them, and the Batch pane's height with them.
			m.sizeBatchCompose()
		case batchSetLoop:
			switch s {
			case "left", "right", "space", " ", "enter":
				bc.fresh = !bc.fresh
			}
		case batchSetOnFail:
			switch s {
			case "left", "right", "space", " ", "enter":
				bc.onFailSkip = !bc.onFailSkip
			}
		case batchSetBetween, batchSetPause, batchSetMaxWait:
			switch s {
			case "ctrl+t":
				if bc.setRow == batchSetBetween {
					// The checkbox beside the field. Its own chord,
					// since space and the arrows belong to the text.
					bc.betweenLast = !bc.betweenLast
					return m, nil
				}
			case "enter":
				bc.moveSetRow(1)
				return m, m.setBatchFocus(batchFocusSettings)
			}
			pasted, ok := pasteKey(msg) // ctrl+v, through the pinned reader
			if !ok {
				return m, nil
			}
			var cmd tea.Cmd
			f := bc.setField()
			*f, cmd = f.Update(pasted)
			return m, cmd
		case batchSetTarget:
			if s == "enter" || s == "space" || s == " " {
				return m.beginBatchTarget()
			}
		case batchSetSession:
			if s == "enter" || s == "space" || s == " " {
				return m.beginBatchSession()
			}
		case batchSetWhen:
			// Enter on a time is "then": the row is the question Schedule
			// answers. Empty, it says what the row wants.
			if s == "enter" {
				return m.scheduleBatch()
			}
			var cmd tea.Cmd
			bc.when, cmd = bc.when.Update(msg)
			return m, cmd
		}
		return m, nil
	case batchFocusButtons:
		n := len(m.batchActions())
		switch s {
		case "left":
			bc.btn = (bc.btn + n - 1) % n
		case "right":
			bc.btn = (bc.btn + 1) % n
		case "enter", "space", " ":
			return m.pressBatchButton(bc.btn)
		}
		return m, nil
	}
	return m, nil
}

// pressBatchButton runs button i.
func (m model) pressBatchButton(i int) (tea.Model, tea.Cmd) {
	switch i {
	case batchBtnDrop:
		return m.askDropBatch()
	case batchBtnSchedule:
		return m.scheduleBatch()
	case batchBtnSort:
		m.sortBatchPicks()
	case batchBtnBatches:
		return m.openBatchesFromCompose()
	case batchBtnCancel:
		return m.cancelBatchCompose()
	}
	return m, nil
}

// cancelBatchCompose is esc and ✕ Cancel: leave, but with picks on the table
// only on the second press — the first says what would be lost. A composer
// holding a dozen hand-ordered picks is minutes of choosing, and esc is also
// the key that clears a filter one press earlier; the two are close enough
// together on the hand that one of them should not silently cost the other.
func (m model) cancelBatchCompose() (tea.Model, tea.Cmd) {
	if len(m.batch.picked) > 0 && m.batch.note != m.batchLeaveWarn() {
		m.batchSay(m.batchLeaveWarn(), true)
		return m, nil
	}
	m.leaveBatchCompose()
	return m, nil
}

// openBatchesFromCompose is ☰ Batches: the page, abandoning the draft — said
// in the note first when there is a draft to lose, so a stray press costs one
// more press rather than the picks.
func (m model) openBatchesFromCompose() (tea.Model, tea.Cmd) {
	if len(m.batch.picked) > 0 && m.batch.note != m.batchLeaveWarn() {
		m.batchSay(m.batchLeaveWarn(), true)
		return m, nil
	}
	m.batch = batchComposer{}
	m.openBatchesPage()
	return m, nil
}

// batchLeaveWarn is the one-press guard's words. An edit is not lost by
// leaving — the record stays as it was — but the changes made here are, so it
// says that instead.
func (m model) batchLeaveWarn() string {
	if m.batch.edit.ID != "" {
		return "changes here are not saved until the batch is scheduled or dropped — press again to leave them"
	}
	return "the picks here are not saved until the batch is dropped or scheduled — press again to leave them"
}

// batchActions is the button row.
func (m model) batchActions() []listAction {
	return []listAction{
		{label: "▶ Drop now", hint: m.modEnter(), tint: colAccent},
		{label: "◷ Schedule", hint: "ctrl+s", tint: colInfo},
		// No chord on the chip: s sorts only while the Batch pane has the keys
		// (anywhere else it is a letter for a query or a name), and the
		// footer says so there. A chip teaching "s" would be wrong two times
		// out of three.
		{label: "⇅ A→Z", tint: colCyan},
		{label: "☰ Batches", hint: "ctrl+k", tint: colSky},
		{label: "✕ Cancel", hint: "esc", tint: colStraw},
	}
}

// --- Layout -----------------------------------------------------------------------

// batchGeom is where everything in the composer is drawn, computed once for
// both the view and the pointer so the two cannot disagree about a row.
type batchGeom struct {
	split     bool
	showPick  bool
	showBatch bool
	pickX     int
	pickW     int
	batchX    int
	batchW    int
	paneTabsY int // the narrow layout's Pick · Batch switcher; -1 when split
	srcTabsY  int
	queryY    int
	allY      int
	pickRowsY int
	pickRows  int // lines available to the Pick pane's rows (headings included)
	headY     int
	batchRowY int
	batchRows int
	orderY    int
	setY      int
	barY      int
	noteY     int
	footY     int
}

// batchPaneSep is the rule between the two panes when they share the width.
// It is also the splitter's handle: a press on any of its three cells takes
// hold of it, since one column is a narrow target for a pointer.
const batchPaneSep = " │ "

// The splitter's limits and its starting point.
//
// batchPickMinW keeps the Pick pane wide enough for its query box and a
// checkbox row with a title worth reading. batchPaneMinW is larger because the
// Batch pane's settings rows spend 14 cells on indent and label before any
// value is drawn. At composerSplitMin (100 columns) these still leave the
// splitter a 37-column range to travel.
//
// batchSplitDefault is the share the Pick pane gets when nothing is saved:
// a little under half, because the Batch pane's rows carry marks and its
// settings carry radios, while the Pick pane is a list of titles.
const (
	batchPickMinW     = 24
	batchPaneMinW     = 36
	batchSplitDefault = 0.45
)

// batchPickWidth is the Pick pane's width for a pane w columns wide when the
// two share it, from the saved share (0 = the default), clamped so that
// neither pane is narrower than its minimum.
//
// The clamp is applied here rather than when the share is set, so a share
// dragged in a wide pane stays what was chosen there: a narrower pane only
// borrows the clamped width for as long as it is narrow.
func batchPickWidth(w int, share float64) int {
	avail := w - lipgloss.Width(batchPaneSep)
	if share <= 0 || share >= 1 {
		share = batchSplitDefault
	}
	// Rounded rather than truncated, so the share batchSplitOver stores for a
	// column comes back as that same column (see the comment there).
	pw := int(float64(avail)*share + 0.5)
	return max(min(pw, avail-batchPaneMinW), batchPickMinW)
}

// batchSettingsLines is what the Batch pane spends under its rows: a blank, the
// order line, a blank, the settings rows drawn, and the note line.
func (bc batchComposer) batchSettingsLines() int {
	return 1 + 1 + 1 + len(bc.setRows()) + 1
}

func (m model) batchGeom() batchGeom {
	w, h := m.width, m.height
	if w <= 0 {
		w = 120
	}
	if h <= 0 {
		h = 30
	}
	g := batchGeom{split: w >= composerSplitMin, paneTabsY: -1}
	bodyY := 2
	if g.split {
		g.pickW = batchPickWidth(w, m.batchSplit)
		g.batchX = g.pickW + lipgloss.Width(batchPaneSep)
		g.batchW = w - g.batchX
		g.showPick, g.showBatch = true, true
	} else {
		g.paneTabsY = 2
		bodyY = 3
		g.pickW, g.batchW = w, w
		g.showPick = m.batch.focus == batchFocusPick
		g.showBatch = !g.showPick
	}
	// Under the body: a blank, the button row, the note, the footer — which
	// starts at footY and takes the footerRowCap lines to the bottom.
	g.footY = h - footerRowCap
	g.barY, g.noteY = g.footY-2, g.footY-1
	bodyH := max(g.barY-1-bodyY, 6)

	g.srcTabsY, g.queryY, g.allY, g.pickRowsY = bodyY, bodyY+1, bodyY+2, bodyY+3
	g.pickRows = max(bodyH-3, 1)

	g.headY, g.batchRowY = bodyY, bodyY+1
	g.batchRows = max(bodyH-1-m.batch.batchSettingsLines(), 1)
	g.orderY = g.batchRowY + g.batchRows + 1
	g.setY = g.orderY + 2
	return g
}

// sizeBatchCompose fits the Pick pane's window and query box to the geometry.
func (m *model) sizeBatchCompose() {
	if m.stage != stageBatchCompose && m.stage != stageTarget && m.stage != stageSession {
		return
	}
	g := m.batchGeom()
	m.batch.pick.input.SetWidth(max(min(g.pickW-16, searchFieldWidth), 6))
	m.batch.name.SetWidth(max(min(g.batchW-14, 50), 8))
	m.batch.when.SetWidth(max(min(g.batchW-14, 40), 8))
	// One cell short of the drawn box: the textinput spends a cell on the
	// caret past the last character.
	m.batch.between.SetWidth(loopBetweenBoxW - 1)
	m.batch.pause.SetWidth(loopShortBoxW - 1)
	m.batch.maxWait.SetWidth(loopShortBoxW - 1)
	m.batch.pick.setMaxRows(max(g.pickRows-m.batch.pick.separatorLines(), 1))
	m.ensureBatchVisible()
}

// --- View -------------------------------------------------------------------------

func (m model) viewBatchCompose() string {
	g := m.batchGeom()
	h := g.footY + footerRowCap
	lines := make([]string, h)
	title := "New batch"
	if m.batch.edit.ID != "" {
		title = "Edit batch"
	}
	lines[0] = m.titleLine(title)

	if !g.split {
		lines[g.paneTabsY] = m.batchPaneTabs()
	}
	var left, right []string
	if g.showPick {
		left = m.batchPickLines(g)
	}
	if g.showBatch {
		right = m.batchPaneLines(g)
	}
	// The rule is drawn in the accent while the splitter is held, the one
	// sign it gives that the press took. The stage does hear idle motion now
	// (for the Pick pane's card, batchhover.go), but the rule stays unlit
	// until pressed: a column that lit up whenever the pointer crossed it on
	// its way between the panes would flicker on every sweep.
	sep := descStyle.Render(batchPaneSep)
	if m.batch.splitDrag {
		sep = promptStyle.Render(batchPaneSep)
	}
	top := g.srcTabsY
	for i := top; i < g.barY-1; i++ {
		var l, r string
		if k := i - top; k < len(left) {
			l = left[k]
		}
		if k := i - top; k < len(right) {
			r = right[k]
		}
		switch {
		case g.split:
			lines[i] = fitCells(l, g.pickW) + sep + ansi.Truncate(r, g.batchW, "…")
		case g.showPick:
			lines[i] = ansi.Truncate(l, g.pickW, "…")
		default:
			lines[i] = ansi.Truncate(r, g.batchW, "…")
		}
	}
	lines[g.barY] = m.batchBar()
	if bc := m.batch; bc.note != "" {
		st := okStyle
		if bc.noteErr {
			st = errStyle
		}
		lines[g.noteY] = st.Render(m.fitToPane("  "+bc.note, 0))
	}
	for i, r := range m.footerRows(m.batchFooterSegs()) {
		lines[g.footY+i] = footerStyle.Render(r)
	}
	return strings.Join(lines, "\n")
}

// fitCells pads or cuts a rendered line to exactly w cells, so the rule
// between the panes stands in one column however long the left line was.
func fitCells(s string, w int) string {
	if lipgloss.Width(s) > w {
		s = ansi.Truncate(s, w, "…")
	}
	if pad := w - lipgloss.Width(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// batchPaneTabs is the narrow layout's switcher line.
func (m model) batchPaneTabs() string {
	pick, batch := descStyle, descStyle
	if m.batch.focus == batchFocusPick {
		pick = nameSelStyle
	} else {
		batch = nameSelStyle
	}
	return "  " + pick.Render("Pick") + descStyle.Render("  ·  ") +
		batch.Render(fmt.Sprintf("Batch (%d)", len(m.batch.picked))) + footerStyle.Render("   tab switches")
}

// batchSrcTabs is the Pick pane's source line, and where each tab's cells are
// (for the pointer).
func (m model) batchSrcTabs() (line string, spans [2][2]int) {
	labels := [2]string{"Backlog", "Next List"}
	x := 1
	var b strings.Builder
	b.WriteString(" ")
	for i, l := range labels {
		if i > 0 {
			b.WriteString(descStyle.Render(" │ "))
			x += 3
		}
		st := descStyle
		if m.batch.source == i {
			st = headerNameStyle.Underline(true)
		}
		b.WriteString(st.Render(l))
		spans[i] = [2]int{x, x + lipgloss.Width(l)}
		x += lipgloss.Width(l)
	}
	b.WriteString(footerStyle.Render("  ctrl+g"))
	return b.String(), spans
}

// batchPickLines draws the Pick pane, one string per line from srcTabsY.
func (m model) batchPickLines(g batchGeom) []string {
	bc := m.batch
	tabs, _ := m.batchSrcTabs()
	out := []string{tabs}

	field := searchFieldStyle
	if bc.focus == batchFocusPick {
		field = searchFieldOnStyle
	}
	matched, total := bc.pick.counts()
	out = append(out, field.Render(promptStyle.Render("🔍 ")+bc.pick.input.View())+"  "+
		countStyle.Render(fmt.Sprintf("%d/%d", matched, total)))

	picked, pickable := bc.pickCounts()
	box := checkOff
	switch {
	case pickable > 0 && picked == pickable:
		box = checkOn
	case picked > 0:
		box = checkSome
	}
	out = append(out, "  "+markStyle.Render(box)+descStyle.Render(fmt.Sprintf(" all · %d of %d picked · ctrl+a", picked, pickable)))

	rows := strings.TrimRight(bc.pick.rowsView(m.pickEmptyMsg(), g.pickW), "\n")
	if bc.focus != batchFocusPick {
		// The highlight is where the keys will land when the pane gets them
		// back; drawn at full strength while they are elsewhere it would claim
		// them. So the unfocused pane draws its rows without one.
		l := bc.pick
		l.cursor = -1
		rows = strings.TrimRight(l.rowsView(m.pickEmptyMsg(), g.pickW), "\n")
	}
	out = append(out, strings.Split(rows, "\n")...)
	return out
}

// batchPaneLines draws the Batch pane and its settings, from headY.
func (m model) batchPaneLines(g batchGeom) []string {
	bc := m.batch
	var out []string
	head := "Batch"
	if n := strings.TrimSpace(bc.name.Value()); n != "" {
		head += " · " + n
	}
	out = append(out, headingStyle.Render(head)+descStyle.Render(fmt.Sprintf("  %d prompt%s", len(bc.picked), plural(len(bc.picked)))))

	focused := bc.focus == batchFocusBatch
	for i := 0; i < g.batchRows; i++ {
		k := bc.top + i
		if k >= len(bc.picked) {
			if len(bc.picked) == 0 && i == 0 {
				out = append(out, descStyle.Render("  nothing picked yet — space on a row on the left"))
				continue
			}
			out = append(out, "")
			continue
		}
		out = append(out, m.batchPickRow(k, focused && k == bc.cursor, g.batchW))
	}
	out = append(out, "")
	order := "order: manual · s sorts A→Z · drag or alt+↑/↓ to move"
	if bc.sorted {
		order = "order: A→Z · drag or alt+↑/↓ to adjust"
	}
	out = append(out, descStyle.Render("  "+order), "")

	for _, row := range bc.setRows() {
		out = append(out, m.batchSettingLine(row))
	}
	out = append(out, descStyle.Render("  "+m.batchSessionNote()))
	return out
}

// batchPickRow is one row of the Batch pane.
func (m model) batchPickRow(k int, selected bool, width int) string {
	bc := m.batch
	c := bc.picked[k]
	var r strings.Builder
	switch {
	case selected && bc.dragging:
		r.WriteString(onRow(cursorStyle, true).Render(grabGlyph))
	case selected:
		r.WriteString(onRow(cursorStyle, true).Render(cursorGlyph))
	default:
		r.WriteString(footerStyle.Render("⠿ "))
	}
	r.WriteString(onRow(countStyle, selected).Render(fmt.Sprintf("%2d. ", k+1)))
	var tail strings.Builder
	for _, mk := range c.marks {
		tail.WriteString(" " + mk.text)
	}
	if c.session.configured() {
		tail.WriteString(" ⚙")
	}
	if m.batchPickStar(c) {
		tail.WriteString(" ✱")
	}
	if c.next.ID != "" {
		tail.WriteString(" ✚")
	}
	room := max(width-lipgloss.Width(r.String())-lipgloss.Width(tail.String())-1, 8)
	st := nameStyle
	if selected {
		st = nameSelStyle
	}
	r.WriteString(onRow(st, selected).Render(truncate(c.title, room)))
	r.WriteString(onRow(descStyle, selected).Render(tail.String()))
	row := r.String()
	if pad := width - lipgloss.Width(row); selected && pad > 0 {
		row += onRow(lipgloss.NewStyle(), true).Render(strings.Repeat(" ", pad))
	}
	return row
}

// batchSetLabelWidth is the settings' label column.
const batchSetLabelWidth = 9

// batchSettingLine draws settings row `row`.
func (m model) batchSettingLine(row int) string {
	bc := m.batch
	on := bc.focus == batchFocusSettings && bc.setRow == row
	var b strings.Builder
	if on {
		b.WriteString(cursorStyle.Render(cursorGlyph))
	} else {
		b.WriteString("  ")
	}
	b.WriteString(nameStyle.Render(fmt.Sprintf("%-*s", batchSetLabelWidth, batchSetLabels[row])))
	val := nameStyle
	if on {
		val = nameSelStyle
	}
	switch row {
	case batchSetName:
		if on {
			b.WriteString(bc.name.View())
		} else if n := strings.TrimSpace(bc.name.Value()); n != "" {
			b.WriteString(val.Render(n))
		} else {
			b.WriteString(descStyle.Render("optional — defaults to the first prompt's title"))
		}
	case batchSetDeliver:
		line, _ := radioRow(deliverRadios(), slices.Index(batchDeliverModes, bc.deliver), val)
		b.WriteString(line)
	case batchSetLoop:
		chosen := 0
		if bc.fresh {
			chosen = 1
		}
		line, _ := radioRow(loopSessionRadios, chosen, val)
		b.WriteString(line)
	case batchSetOnFail:
		chosen := 0
		if bc.onFailSkip {
			chosen = 1
		}
		line, _ := radioRow(loopFailRadios, chosen, val)
		b.WriteString(line)
	case batchSetBetween:
		b.WriteString(loopBox(bc.between, on, val, loopBetweenBoxW))
		b.WriteString("  " + markStyle.Render(checkBox(bc.betweenLast)) + descStyle.Render(" after the last too"))
	case batchSetPause:
		b.WriteString(loopBox(bc.pause, on, val, loopShortBoxW))
		b.WriteString(loopDurationNote("pause", bc.pause.Value(), "before each next prompt"))
	case batchSetMaxWait:
		b.WriteString(loopBox(bc.maxWait, on, val, loopShortBoxW))
		b.WriteString(loopDurationNote("max wait", bc.maxWait.Value(), "per prompt, then it counts as failed"))
	case batchSetTarget:
		b.WriteString(val.Render(firstNonEmpty(bc.target.label, targetDesc(bc.target))))
		if on {
			b.WriteString(descStyle.Render("  enter to change"))
		}
	case batchSetSession:
		b.WriteString(val.Render("⚙ " + firstNonEmpty(bc.session.summary(), "each prompt's own")))
		if on {
			b.WriteString(descStyle.Render("  enter or ctrl+r to edit"))
		}
	case batchSetWhen:
		w := bc.batchWhenText()
		switch {
		case on:
			b.WriteString(bc.when.View())
		case w == "":
			b.WriteString(val.Render("now"))
		default:
			b.WriteString(val.Render(w))
		}
		// What the typed time comes to, read as the user types: "tomorrow
		// 9:00" is easy to write and easy to misjudge, and the answer costs a
		// parse.
		if w != "" {
			if at, err := parseScheduleTime(w, time.Now()); err == nil {
				b.WriteString(descStyle.Render("  → " + formatScheduleTime(at, time.Now())))
			} else {
				b.WriteString(errStyle.Render("  can't read that"))
			}
		}
	}
	return b.String()
}

// loopBox draws one of the loop's text boxes at exactly w cells: the live box
// while it holds the keys, otherwise its value (or its placeholder, dimmed).
func loopBox(t textinput.Model, on bool, val lipgloss.Style, w int) string {
	switch v := strings.TrimSpace(t.Value()); {
	case on:
		return fitCells(t.View(), w)
	case v != "":
		return fitCells(val.Render(v), w)
	}
	return fitCells(descStyle.Render(t.Placeholder), w)
}

// loopDurationNote is what follows a pause or max-wait box: what the value is
// for, or — once something unreadable is typed — that it can't be read, the
// When row's live answer applied to a duration.
func loopDurationNote(what, typed, purpose string) string {
	if strings.TrimSpace(typed) == "" {
		return ""
	}
	if _, err := parseLoopDuration(what, typed); err != nil {
		return errStyle.Render("  can't read that — 30s, 5m, 1h30m")
	}
	return descStyle.Render("  " + purpose)
}

// batchBarTier is how much of each chip the button row prints.
func (m model) batchBarTier() chipTier {
	return barTier(m.batchActions(), m.width, indentWidth)
}

// batchChips lays the button row out (actionChips' arithmetic).
func (m model) batchChips() []actionChip {
	tier := m.batchBarTier()
	var chips []actionChip
	x := indentWidth
	for i, a := range m.batchActions() {
		if i > 0 {
			x += chipGap(tier)
		}
		text := a.chipText(tier)
		w := lipgloss.Width(btnStyle.Render(text))
		chips = append(chips, actionChip{text: text, start: x, end: x + w})
		x += w
	}
	return chips
}

// batchBar renders the button row. ▶ Drop now is greyed while the batch
// cannot be dropped — the chip answers "why did nothing happen" before it is
// pressed, and the note answers it after.
func (m model) batchBar() string {
	acts := m.batchActions()
	tier := m.batchBarTier()
	gap := strings.Repeat(" ", chipGap(tier))
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", indentWidth))
	for i, c := range m.batchChips() {
		if i > 0 {
			b.WriteString(gap)
		}
		st, hintFg := btnStyle.Foreground(lipgloss.Color(acts[i].tint)), colDim
		if i == batchBtnDrop && m.batchDropWhy() != "" {
			st, hintFg = btnOffStyle, colFaint
		}
		if _, why := m.batchScheduleWhy(time.Now()); i == batchBtnSchedule && why != "" {
			st, hintFg = btnOffStyle, colFaint
		}
		if m.batch.focus == batchFocusButtons && m.batch.btn == i {
			st, hintFg = btnFocusStyle, ""
		}
		b.WriteString(renderChipDimHint(st, hintFg, acts[i], tier, c.text))
	}
	return b.String()
}

// batchFooterSegs are the footer's keys for the region holding the focus.
func (m model) batchFooterSegs() []string {
	var segs []string
	switch m.batch.focus {
	case batchFocusPick:
		segs = []string{"space pick", "ctrl+a all", "type to filter", "ctrl+g backlog/next list"}
	case batchFocusBatch:
		segs = []string{"↑/↓ choose", "alt+↑/↓ move", "x remove", "s sort A→Z", "drag to reorder"}
	case batchFocusSettings:
		segs = []string{"↑/↓ row", "←/→ change", "enter open", "ctrl+r session"}
		if m.batch.setRow == batchSetBetween {
			segs = []string{"↑/↓ row", "ctrl+t after the last too", "ctrl+r session"}
		}
	case batchFocusButtons:
		segs = []string{"←/→ choose", "enter press"}
	}
	if m.batchBarTier() == tierHints {
		// The chips spell out their own chords here, so the button keys can
		// trail the region's: fitFooter trims from the right, and a pane that
		// cuts them still shows each one on the chip it presses.
		return append(segs, "tab next", m.modEnter()+" drop", "ctrl+s schedule", "esc back")
	}
	// Contract 6: once the bar has shed its hints (below about 90 cells)
	// nothing on screen names these chords any more, so they lead the line —
	// the one place fitFooter never trims — in the bar's own order, and the
	// region's keys take what width is left. The region's keys are the easier
	// loss: most are the pane's ordinary keys (arrows, space, typing), where a
	// button's chord cannot be guessed.
	//
	// The chords are written as the row's legend, glyph beside key, at both
	// narrow tiers. The glyph is on the chip whether or not its label is, so
	// "◷ ctrl+s" reads against "◷ Schedule" as well as against a bare "◷";
	// and the legend is 41 cells where the worded form ("ctrl+s schedule"…)
	// is 60, which in a 60–80 cell pane is the difference between keeping the
	// focused region's first keys and losing every one of them.
	//
	// ⇅ A→Z has no entry, as it has no chord on the chip either: s sorts only
	// while the Batch pane has the keys, and that pane's own segments say so.
	chords := []string{"▶ " + m.modEnter(), "◷ ctrl+s", "☰ ctrl+k", "✕ esc"}
	return append(append(chords, segs...), "tab next")
}

// plural is the "s" a count takes.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// --- Mouse ------------------------------------------------------------------------

// clickBatchCompose is a press in the composer. Every region answers the way
// its keys do: a row in the Pick pane toggles its checkbox (a checkbox row's
// click is the check — there is nothing else a press on one could mean), a row
// in the Batch pane is highlighted and taken hold of for a drag, a settings
// row is focused and — for the two that open something — opened.
func (m model) clickBatchCompose(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.batch.confirm.open {
		return m.clickDropConfirm(msg)
	}
	g := m.batchGeom()
	x, y := msg.X, msg.Y
	bc := &m.batch
	// The splitter: the rule's three cells, on any line the rule is drawn
	// on. Worked out up front because a press anywhere else breaks a
	// double-click on it — rule, row, rule in quick succession is not a pair.
	onRule := g.split && x >= g.pickW && x < g.batchX && y >= g.srcTabsY && y < g.barY-1
	if !onRule {
		bc.splitClickAt = time.Time{}
	}

	if y == g.barY {
		for i, c := range m.batchChips() {
			if x >= c.start && x < c.end {
				bc.btn = i
				cmd := m.setBatchFocus(batchFocusButtons)
				next, c2 := m.pressBatchButton(i)
				return next, tea.Batch(cmd, c2)
			}
		}
		return m, nil
	}
	if !g.split && y == g.paneTabsY {
		f := batchFocusPick
		if x >= 10 {
			f = batchFocusBatch
		}
		cmd := m.setBatchFocus(f)
		m.sizeBatchCompose()
		return m, cmd
	}

	// The splitter is checked before the panes since its cells belong to
	// neither.
	if onRule {
		if bc.splitPressCount() == 2 {
			// The second press of a double-click resets rather than taking
			// hold: holding would let a hand that drifts before letting go
			// drag the rule straight back off the default it just asked for.
			return m.resetBatchSplit()
		}
		bc.splitDrag = true
		return m, nil
	}

	inPick := g.showPick && (!g.split || x < g.pickW)
	inBatch := g.showBatch && (!g.split || x >= g.batchX)

	switch {
	case inPick:
		cmd := m.setBatchFocus(batchFocusPick)
		switch {
		case y == g.srcTabsY:
			_, spans := m.batchSrcTabs()
			for i, sp := range spans {
				if x >= sp[0] && x < sp[1] {
					m.switchBatchSource(i)
				}
			}
		case y == g.allY:
			m.toggleBatchAll()
		case y >= g.pickRowsY:
			if i, ok := bc.pick.rowAtLine(y - g.pickRowsY); ok && bc.pick.focusRow(i) {
				m.toggleBatchCand(bc.pick.selectedIndex())
			}
		}
		return m, cmd
	case inBatch:
		switch {
		case y >= g.batchRowY && y < g.batchRowY+g.batchRows:
			k := bc.top + y - g.batchRowY
			cmd := m.setBatchFocus(batchFocusBatch)
			if k < len(bc.picked) {
				bc.cursor = k
				bc.dragging, bc.dragKey, bc.dragMoved = true, bc.picked[k].key(), false
			}
			return m, cmd
		case y >= g.setY && y < g.setY+len(bc.setRows()):
			bc.setRow = bc.setRows()[y-g.setY]
			cmd := m.setBatchFocus(batchFocusSettings)
			// The value column, where the radios and the fields are drawn.
			col := x - g.batchX - indentWidth - batchSetLabelWidth
			switch bc.setRow {
			case batchSetDeliver:
				// The click picks the radio it landed on — measured from the
				// words drawn, the same call the view makes.
				_, starts := radioRow(deliverRadios(), 0, nameStyle)
				bc.deliver = batchDeliverModes[radioAt(starts, col)]
				m.sizeBatchCompose()
			case batchSetLoop:
				_, starts := radioRow(loopSessionRadios, 0, nameStyle)
				bc.fresh = radioAt(starts, col) == 1
			case batchSetOnFail:
				_, starts := radioRow(loopFailRadios, 0, nameStyle)
				bc.onFailSkip = radioAt(starts, col) == 1
			case batchSetBetween:
				if col >= loopBetweenBoxW+2 {
					bc.betweenLast = !bc.betweenLast
				}
			case batchSetTarget:
				return m.beginBatchTarget()
			case batchSetSession:
				return m.beginBatchSession()
			}
			return m, cmd
		}
	}
	return m, nil
}

// batchDragOver moves the held pick to the Batch row under the pointer.
func (m model) batchDragOver(msg tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	bc := &m.batch
	if m.stage != stageBatchCompose {
		bc.dragging = false
		return m, nil
	}
	g := m.batchGeom()
	if msg.Y < g.batchRowY || msg.Y >= g.batchRowY+g.batchRows {
		return m, nil
	}
	to := min(bc.top+msg.Y-g.batchRowY, len(bc.picked)-1)
	from := slices.IndexFunc(bc.picked, func(c batchCand) bool { return c.key() == bc.dragKey })
	if from < 0 || to < 0 || from == to {
		return m, nil
	}
	c := bc.picked[from]
	bc.picked = slices.Delete(bc.picked, from, from+1)
	bc.picked = slices.Insert(bc.picked, to, c)
	bc.cursor = to
	bc.sorted = false
	bc.dragMoved = true
	return m, nil
}

// endBatchDrag lets go of the held pick.
func (m model) endBatchDrag() (tea.Model, tea.Cmd) {
	moved := m.batch.dragMoved
	m.batch.dragging, m.batch.dragMoved = false, false
	if moved {
		m.batchSay("moved", false)
	}
	return m, nil
}

// batchSplitOver moves the splitter to the pointer: the rule's │ follows the
// pointer's column, and the Pick pane takes everything left of it.
//
// The share stored is the one that draws the │ exactly at the pointer:
// batchPaneSep puts the │ one cell after the Pick pane ends, so the pane is
// x-1 wide, and batchPickWidth rounds avail*share back to that same x-1. The
// pointer's column is clamped first, so dragging past a pane's minimum parks
// the rule at the limit rather than storing a share the clamp would then
// silently disagree with.
//
// Both panes are re-fit on every move — the Pick pane's titles are cut to
// its width when its rows are built (rebuildBatchPick), so a pane that only
// changed its width would draw stale cuts until the next rebuild.
func (m model) batchSplitOver(msg tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	if m.stage != stageBatchCompose {
		m.batch.splitDrag = false
		return m, nil
	}
	g := m.batchGeom()
	if !g.split {
		// The pane was narrowed under the drag; there is no splitter now.
		m.batch.splitDrag = false
		return m, nil
	}
	w := m.width
	if w <= 0 {
		w = 120
	}
	avail := w - lipgloss.Width(batchPaneSep)
	pw := max(min(msg.X-1, avail-batchPaneMinW), batchPickMinW)
	if pw == g.pickW {
		return m, nil
	}
	m.batchSplit = float64(pw) / float64(avail)
	// A press that moved the rule was a drag, not the first half of a
	// double-click, so a quick press after it starts a new count.
	m.batch.splitClickAt = time.Time{}
	m.rebuildBatchPick()
	m.sizeBatchCompose()
	return m, nil
}

// endBatchSplit lets go of the splitter and saves where it stands. The save is
// load-modify-write, like every other preference (see saveViewPrefs), so it
// cannot blank a setting another pane wrote meanwhile. A failed save keeps the
// split for this run and says so: the layout took, only its memory did not.
func (m model) endBatchSplit() (tea.Model, tea.Cmd) {
	m.batch.splitDrag = false
	s := loadSettings()
	s.batchSplit = m.batchSplit
	if err := s.save(); err != nil {
		m.batchSay("split not saved: "+err.Error(), true)
	}
	return m, nil
}

// splitPressCount answers which press of a double-click on the splitter the
// press that has just landed is — 1 or 2 — and records it for the next one.
//
// It counts the way promptClickCount does (each press timed from the one
// before it, within doubleClickWindow, and the count cycles rather than
// climbing), but with a target as wide as the gesture: every cell of the rule,
// on any row, is the same splitter, so where along it the two presses land
// does not matter. What does matter is that the first press did not move the
// rule — batchSplitOver clears the timestamp when it does — since press, drag,
// release and a quick press after is two gestures, not one.
//
// The count is 1 → 2 → 1: a third quick press takes hold of the splitter
// again rather than resetting a second time, so a run of presses never traps
// the hand in "reset" with no way to grab the rule.
func (bc *batchComposer) splitPressCount() int {
	now := time.Now()
	n := 1
	if !bc.splitClickAt.IsZero() && now.Sub(bc.splitClickAt) < doubleClickWindow {
		n = 2
	}
	if n == 1 {
		bc.splitClickAt = now
	} else {
		bc.splitClickAt = time.Time{}
	}
	return n
}

// resetBatchSplit puts the splitter back where a composer with nothing saved
// opens it (batchSplitDefault) and forgets the saved share. It stores 0 rather
// than 0.45: 0 is the "not set" value BatchSplit's omitempty leaves out, so
// the key drops out of settings.json — exactly as if it had been deleted by
// hand — and a later change to the default reaches this user too.
//
// A split already at the default says so instead of saving: a reset that did
// nothing visible should not look like one that did. The save is the same
// load-modify-write endBatchSplit uses.
func (m model) resetBatchSplit() (tea.Model, tea.Cmd) {
	m.batch.splitDrag = false
	if m.batchSplit == 0 {
		m.batchSay("split already at the default", false)
		return m, nil
	}
	m.batchSplit = 0
	m.rebuildBatchPick()
	m.sizeBatchCompose()
	s := loadSettings()
	s.batchSplit = 0
	if err := s.save(); err != nil {
		m.batchSay("split reset, not saved: "+err.Error(), true)
		return m, nil
	}
	m.batchSay("split reset to the default", false)
	return m, nil
}

// errNoBacklog is noBacklogWhy as an error, for the paths that return one.
var errNoBacklog = errors.New(noBacklogWhy)
