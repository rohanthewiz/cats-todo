// The manager's persisted preferences — the handful of toggles that should
// survive a relaunch, kept apart from the backlogs they are not about.
//
// There is one file, <config>/settings.json in the global config directory
// (see configBaseDir), and it holds preferences rather than data: nothing in it
// is a todo, and losing it costs a keystroke, not work. Absent keys mean their
// defaults, so the file is only ever as long as the things someone has changed,
// and a version that learns a new preference reads an old file unchanged.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// settingsFileName is the preferences file's name inside configBaseDir.
const settingsFileName = "settings.json"

// settings is the resolved preferences: every field has its default applied,
// so callers read it without caring whether the file said anything.
type settings struct {
	// spellcheck is whether the prompt editor underlines words its dictionary
	// does not know (see spell.go). On by default: the checker is quiet enough
	// on prose that the people who want it off are the ones with a reason
	// (another language, mostly code) and a chord to say so.
	spellcheck bool
	// orderByPriority is whether the list is sorted by priority rather than
	// shown in the backlog's own order (see rebuildList). Off by default: the
	// order in the file is the one the user set by hand, and a manager that
	// opened having quietly rearranged it would be answering a question nobody
	// asked. It persists because it is a way of working rather than a glance —
	// someone who triages by priority does it every session.
	orderByPriority bool
	// showFrozen is whether "will not do" prompts are drawn at all. On by
	// default, which is what the list has always done. Its own preference
	// rather than a half of the ctrl+d fold because the two are different
	// questions: hiding what is finished tidies the pile, while hiding what was
	// declined is a standing decision about whether that record is worth the
	// rows.
	showFrozen bool
	// autosave is how long a change in the prompt editor may sit unsaved
	// before the form writes itself (see autosave.go). Zero turns the autosave
	// off. It is a setting because the right number depends on the person: a
	// shorter wait loses less to a crash, and a longer one writes todos.json
	// less often, which matters when another pane is watching the file or when
	// the project backlog has been committed and shows up in `git status`.
	autosave time.Duration
	// peerToken is the shared secret the LAN service demands on every request
	// (see peer.go). Empty until the first `cats-todo serve`, which generates
	// one and prints it — the two machines have to hold the same string, and
	// the honest way to arrange that is for a person to copy it across.
	peerToken string
	// peerName is what this machine calls itself in another manager's picker.
	// Empty means the hostname, which is right often enough that most people
	// will never set this.
	peerName string
	// peerPort is where `cats-todo serve` listens. Zero means peerDefaultPort.
	peerPort int
	// peerInbox is the backlog an arriving bundle lands in. Project by default:
	// a machine serving from a project is almost always being sent work about
	// that project.
	peerInbox scope
	// peerAllowRemote turns off the local-network check in the service. Off,
	// and only worth turning on for someone who has deliberately tunnelled in.
	peerAllowRemote bool
	// peers are machines this manager has been told about by hand — the ones
	// the beacon cannot reach (another subnet, multicast filtered) and the ones
	// worth a row even while they are asleep.
	peers []settingsPeer
	// batchSplit is the batch composer's Pick pane share of the width, as a
	// fraction, where its splitter was last let go (see batchGeom). Zero means
	// the default. A fraction rather than a column so that the same file reads
	// right in a 100-column pane and a 220-column one: what someone sets by
	// dragging is a proportion ("the batch needs more room than the picks"),
	// not a cell count tied to the pane they happened to drag it in.
	batchSplit float64
	// softWrap is whether the prompt editor wraps a long line at the box's
	// edge (the textarea's own behaviour, and so the default) or leaves it on
	// one row and scrolls sideways to follow the caret (see softwrap.go).
	// Persisted for the reason orderByPriority is: whether code-shaped
	// prompts read better unwrapped is a way of working, not a glance.
	softWrap bool
	// nextSoftWrap is the Next List page's own wrap: off by default, which
	// keeps every item to one row cut at the pane's edge, the page as it has
	// always been drawn. On, each item's whole text is shown, wrapped under
	// its first line. Separate from softWrap because the two answer different
	// questions — how to edit a prompt, how much of a list to scan at once —
	// and someone who wants one need not want the other.
	nextSoftWrap bool
	// listSoftWrap is the backlog list's: off by default, keeping each prompt
	// to its one row (title, then the prompt's first line), the list as it
	// has always been drawn. On, every row carries its whole prompt wrapped
	// under it. A third toggle rather than a share of nextSoftWrap: a backlog
	// of long prompts is a different read from a list of one-paragraph items,
	// and the two pages are scanned for different things.
	listSoftWrap bool
	// offerOff is the repo roots whose launch-time create-backlog offer the
	// user has asked not to see again (`d` on the offer — see backlogoffer.go).
	// Cleaned absolute paths, in the order they were added. A list of roots
	// rather than a flag because the nuisance is per repo: a repo that only
	// ever uses the global backlog is a fact about that repo, and a blanket
	// "never ask" would also silence the offer in the next fresh clone that
	// does want one.
	offerOff []string
}

// settingsPeer is one remembered machine.
type settingsPeer struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
}

// defaultSettings is what a missing or empty file means.
func defaultSettings() settings {
	return settings{spellcheck: true, orderByPriority: false, showFrozen: true, autosave: defaultAutosave, softWrap: true}
}

// settingsFile is the on-disk shape. Pointers, so that "not mentioned" and
// "set to the default" are different things when reading — a bool alone would
// read a missing key as false, and every default-true preference would need
// its sense inverted to survive that.
type settingsFile struct {
	Spellcheck      *bool `json:"spellcheck,omitempty"`
	OrderByPriority *bool `json:"orderByPriority,omitempty"`
	ShowFrozen      *bool `json:"showFrozen,omitempty"`
	// AutosaveSeconds is a pointer for the reason the bools are: 0 is a
	// meaningful value here ("off"), so a missing key must read differently
	// from a zero one. Whole seconds because this is a file people edit by
	// hand, and "45" is easier to write correctly than "45s" or 45000000000.
	AutosaveSeconds *int `json:"autosaveSeconds,omitempty"`
	// The LAN service's settings. Strings and numbers rather than pointers:
	// their zero values are already "not set" and mean the documented default,
	// so there is nothing for a pointer to distinguish. peerInbox is spelled
	// on the wire ("project"/"global") rather than numbered, because a config
	// file a person edits should not ask them to remember that 1 is global.
	PeerToken       string         `json:"peerToken,omitempty"`
	PeerName        string         `json:"peerName,omitempty"`
	PeerPort        int            `json:"peerPort,omitempty"`
	PeerInbox       string         `json:"peerInbox,omitempty"`
	PeerAllowRemote *bool          `json:"peerAllowRemote,omitempty"`
	Peers           []settingsPeer `json:"peers,omitempty"`
	// BatchSplit is not a pointer: 0 is not a value anyone can drag to (the
	// panes have minimum widths), so it already means "not set".
	BatchSplit float64 `json:"batchSplit,omitempty"`
	// The two wraps are pointers for the reason the other toggles are:
	// softWrap defaults to true, so a missing key must not read as false.
	SoftWrap         *bool `json:"softWrap,omitempty"`
	NextListSoftWrap *bool `json:"nextListSoftWrap,omitempty"`
	ListSoftWrap     *bool `json:"listSoftWrap,omitempty"`
	// BacklogOfferOff is offerOff. Not a pointer: an empty list and a missing
	// key mean the same thing — every repo is asked.
	BacklogOfferOff []string `json:"backlogOfferOff,omitempty"`
}

// settingsPath is where the file lives, or "" when the config directory
// cannot be resolved (no home directory) — in which case preferences simply
// do not persist for this run, and the caller carries on with defaults.
func settingsPath() string {
	base, err := configBaseDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, settingsFileName)
}

// loadSettings reads the file, applying defaults for anything it does not
// say. Every failure resolves to the defaults rather than an error: a
// preferences file that cannot be read is not a reason to refuse to run, and
// the one message that would matter — "your toggle did not stick" — is
// delivered where the toggle is made, when saving fails.
func loadSettings() settings {
	s := defaultSettings()
	path := settingsPath()
	if path == "" {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var f settingsFile
	if json.Unmarshal(data, &f) != nil {
		return s
	}
	if f.Spellcheck != nil {
		s.spellcheck = *f.Spellcheck
	}
	if f.OrderByPriority != nil {
		s.orderByPriority = *f.OrderByPriority
	}
	if f.ShowFrozen != nil {
		s.showFrozen = *f.ShowFrozen
	}
	if f.AutosaveSeconds != nil {
		s.autosave = autosaveFromSeconds(*f.AutosaveSeconds)
	}
	s.peerToken, s.peerName, s.peerPort, s.peers = f.PeerToken, f.PeerName, f.PeerPort, f.Peers
	if f.PeerInbox == "global" {
		s.peerInbox = scopeGlobal
	}
	if f.PeerAllowRemote != nil {
		s.peerAllowRemote = *f.PeerAllowRemote
	}
	// A hand-edited value outside (0, 1) is not a split at all; it reads as
	// the default rather than being guessed at. Values inside the range but
	// past a pane's minimum are clamped where the width is known (batchGeom).
	if f.BatchSplit > 0 && f.BatchSplit < 1 {
		s.batchSplit = f.BatchSplit
	}
	if f.SoftWrap != nil {
		s.softWrap = *f.SoftWrap
	}
	if f.NextListSoftWrap != nil {
		s.nextSoftWrap = *f.NextListSoftWrap
	}
	if f.ListSoftWrap != nil {
		s.listSoftWrap = *f.ListSoftWrap
	}
	s.offerOff = f.BacklogOfferOff
	return s
}

// save writes the preferences back. It writes every field, default or not:
// once someone has touched a toggle the file is the record of what they
// chose, and "spellcheck: true" written out is what lets a later change of
// default leave their choice alone.
func (s settings) save() error {
	path := settingsPath()
	if path == "" {
		return errors.New("no config directory to save settings in")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f := settingsFile{
		Spellcheck:       &s.spellcheck,
		OrderByPriority:  &s.orderByPriority,
		ShowFrozen:       &s.showFrozen,
		AutosaveSeconds:  autosaveSecondsPtr(s.autosave),
		PeerToken:        s.peerToken,
		PeerName:         s.peerName,
		PeerPort:         s.peerPort,
		PeerAllowRemote:  &s.peerAllowRemote,
		Peers:            s.peers,
		BatchSplit:       s.batchSplit,
		SoftWrap:         &s.softWrap,
		NextListSoftWrap: &s.nextSoftWrap,
		ListSoftWrap:     &s.listSoftWrap,
		BacklogOfferOff:  s.offerOff,
	}
	// Written only when it is not the default, so a settings file belonging to
	// someone who has never run `serve` says nothing about peers at all.
	if s.peerInbox == scopeGlobal {
		f.PeerInbox = "global"
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	// Write-then-rename, so a crash mid-write leaves the old file rather than
	// a truncated one — the same shape store.save uses for the backlogs.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// offerIsOff reports whether root's create-backlog offer has been turned off.
// Compared on cleaned paths, so a hand-edited entry with a trailing slash still
// matches the root the walk produced.
func (s settings) offerIsOff(root string) bool {
	if root == "" {
		return false
	}
	root = filepath.Clean(root)
	for _, r := range s.offerOff {
		if filepath.Clean(r) == root {
			return true
		}
	}
	return false
}

// setOfferOff adds root to (off) or removes it from (on) the list, and
// reports whether that changed anything — so callers that only tidy (a
// backlog created, `init`) can skip the write when there was nothing to tidy.
// The list is rebuilt rather than edited in place: the settings value was
// loaded fresh by the caller, but its slice may still share an array with
// another copy.
func (s *settings) setOfferOff(root string, off bool) bool {
	if root == "" || s.offerIsOff(root) == off {
		return false
	}
	root = filepath.Clean(root)
	var kept []string
	for _, r := range s.offerOff {
		if filepath.Clean(r) != root {
			kept = append(kept, r)
		}
	}
	if off {
		kept = append(kept, root)
	}
	s.offerOff = kept
	return true
}

// saveOfferOff is setOfferOff as a load-modify-write of settings.json, the
// shape every other preference write uses (see saveViewPrefs), so it cannot
// blank a preference another pane wrote since this one launched. A no-op
// change writes nothing.
func saveOfferOff(root string, off bool) error {
	s := loadSettings()
	if !s.setOfferOff(root, off) {
		return nil
	}
	return s.save()
}

// autosaveFromSeconds turns the file's autosaveSeconds into a delay.
//
// Zero or a negative number turns the autosave off. Any other value is raised
// to at least minAutosave. Every autosave reloads and rewrites the whole
// backlog, and a value of 1 would do that every second of typing while another
// pane redraws the list each time. The floor keeps a typo in a hand-edited file
// from turning into that. Raising a small value is better than rejecting it,
// because the person clearly wanted the autosave on and frequent.
func autosaveFromSeconds(n int) time.Duration {
	if n <= 0 {
		return 0
	}
	return max(time.Duration(n)*time.Second, minAutosave)
}

// autosaveSecondsPtr is the save side of autosaveFromSeconds: the delay in whole
// seconds, as the pointer settingsFile writes.
func autosaveSecondsPtr(d time.Duration) *int {
	n := int(d / time.Second)
	return &n
}
