// pastekey.go — ctrl+v in a text field, read through this program's own
// clipboard reader rather than the input library's.
//
// Every bubbles textinput and textarea binds ctrl+v (KeyMap.Paste) to its own
// Paste command, which calls atotto/clipboard's ReadAll. On macOS that is a bare
// exec of pbpaste with the inherited environment, and pbpaste transcodes through
// the locale: with no UTF-8 locale it answers in MacRoman. A pane of a catway
// launchd started, a terminal with no LANG, or one with LC_ALL=C all hand
// cats-todo that environment, and a Ctrl+V of `smart “quotes” — café 🐱` landed
// as `smart quotes  caf ??` — the field drops the bytes it cannot decode, and
// the emoji arrives as two literal question marks. readClipboardText already
// pins the locale for its own pbpaste (pasteboardEnv), and the ⌘V chord uses
// it; ctrl+v simply never went through it.
//
// So the library's binding is switched off on every field this program builds,
// and ctrl+v is answered here instead:
//
//	ctrl+v ──► stage handler ──► (claimed? the list's "view", the attachment
//	                │              editor's image capture, a menu or pad on top)
//	                │ not claimed
//	                ▼
//	         pasteKey(msg) ──► readClipboardText (locale pinned)
//	                │
//	                ▼
//	         tea.PasteMsg{text} ──► field.Update — the bracketed-paste road
//
// The conversion sits at each place a key is handed to a field, not up front
// in Update, because ctrl+v means different things on different screens and
// the stage handlers already decide that. Converting only the keys that would
// otherwise have reached the library's binding keeps every existing claim on
// ctrl+v exactly where it was. The form is the one screen that answers ctrl+v
// above the field instead (updateForm, beside ⌘V), because its paste has a
// selection to replace, carets to fan out to and a line cap to keep.
//
// Pinning the locale per process, rather than setting LANG once at startup,
// keeps the fix out of every child this program launches (agents, editors) and
// also covers an inherited LC_ALL=C, which a startup default could only
// override by trampling the user's own setting.

package main

import (
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// newTextInput is textinput.New with the library's ctrl+v binding switched off
// (see the file comment). Every one-line field in this program is built here;
// TestEveryTextFieldIsBuiltWithoutLibraryPaste fails on a bare textinput.New.
func newTextInput() textinput.Model {
	ti := textinput.New()
	ti.KeyMap.Paste.SetEnabled(false)
	return ti
}

// newTextArea is textarea.New with the library's ctrl+v binding switched off,
// for the same reason as newTextInput.
func newTextArea() textarea.Model {
	ta := textarea.New()
	ta.KeyMap.Paste.SetEnabled(false)
	return ta
}

// pasteKey turns a ctrl+v keypress bound for a text field into the paste it
// asks for, read through readClipboardText. Any other message passes through
// unchanged with ok=true, so a call site can wrap whatever it was about to
// forward without first asking what it is.
//
// ok=false means a ctrl+v that has nothing to deliver: the clipboard is empty,
// unreadable, or there is no local pasteboard to ask. The caller drops the
// message. That matches what the library did with a failed read (it parked the
// error on the field's Err, which nothing here shows), and a field has no
// message line of its own to say more. Asking the terminal over OSC 52 is left
// to the form (pasteFormClipboard): its answer arrives later as a
// tea.ClipboardMsg, and only the form keeps the state to tie it to a request.
func pasteKey(msg tea.Msg) (tea.Msg, bool) {
	k, isKey := msg.(tea.KeyPressMsg)
	if !isKey || k.String() != "ctrl+v" {
		return msg, true
	}
	text, supported, err := readClipboardText()
	if err != nil || !supported || text == "" {
		return nil, false
	}
	return tea.PasteMsg{Content: text}, true
}
