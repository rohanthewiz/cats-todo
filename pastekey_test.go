package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// ctrlV is the key as a terminal reports it.
var ctrlV = tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}

// unicodePaste is the text N-080 measured with: curly quotes, an em dash, an
// accented letter and an emoji. MacRoman has no emoji at all and puts the other
// three at different bytes than UTF-8, so the pbpaste the library ran without a
// locale dropped or mangled every one of them.
const unicodePaste = "smart “quotes” — café 🐱"

// TestEveryTextFieldIsBuiltWithoutLibraryPaste fails when a field is built with
// a bare textinput.New or textarea.New. Such a field keeps the library's ctrl+v
// binding, which reads the clipboard with this process's locale (pastekey.go),
// and the ctrl+v the test below drives would be answered twice: once by the
// pinned reader, once by the library's command a moment later.
//
// It reads the package's source rather than inspecting models, because a field
// is often built only when its screen opens, and a census of screens would miss
// the next one added. Only the two helpers may call the library's constructors.
func TestEveryTextFieldIsBuiltWithoutLibraryPaste(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"newTextInput": true, "newTextArea": true}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if isFunc && allowed[fn.Name.Name] {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "New" {
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); ok && (pkg.Name == "textinput" || pkg.Name == "textarea") {
					t.Errorf("%s: %s.New keeps the library's ctrl+v — build the field with newTextInput/newTextArea",
						fset.Position(call.Pos()), pkg.Name)
				}
				return true
			})
		}
	}

	if newTextInput().KeyMap.Paste.Enabled() {
		t.Error("newTextInput left the library's Paste binding enabled")
	}
	if newTextArea().KeyMap.Paste.Enabled() {
		t.Error("newTextArea left the library's Paste binding enabled")
	}
}

// TestCtrlVPastesThroughThePinnedReader drives ctrl+v into each kind of field
// and checks the clipboard's text arrives whole and at once. "At once" is the
// point: the library's own binding answers with a command that reads the
// clipboard later, so a field still on it would come back from Update empty.
func TestCtrlVPastesThroughThePinnedReader(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) model
		value func(m model) string
	}{
		{
			name: "form title",
			setup: func(t *testing.T) model {
				m := withForm(t, "", "", 100, 40)
				m.focusForm(formFieldTitle)
				return m
			},
			value: func(m model) string { return m.titleInput.Value() },
		},
		{
			name: "form prompt",
			setup: func(t *testing.T) model {
				m := withForm(t, "", "", 100, 40)
				m.focusForm(formFieldPrompt)
				return m
			},
			value: func(m model) string { return m.promptArea.Value() },
		},
		{
			name: "target picker's query",
			setup: func(t *testing.T) model {
				return withTargets(3)
			},
			value: func(m model) string { return m.targetList.input.Value() },
		},
		{
			name: "peer host prompt",
			setup: func(t *testing.T) model {
				next, _ := withTodos(t, "a prompt").beginPeerAddr(peerAddrForImport)
				return next.(model)
			},
			value: func(m model) string { return m.peerAddrInput.Value() },
		},
		{
			name: "flag note pad",
			setup: func(t *testing.T) model {
				m := flagFromMenu(t, onAPane(withTodos(t, "the prompt")), 0)
				if !m.flagPad.open {
					t.Fatal("the pad did not open")
				}
				return m
			},
			value: func(m model) string { return m.flagPad.input.Value() },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubClipboard(t, unicodePaste, true, nil)
			next, _ := tc.setup(t).Update(ctrlV)
			if got := tc.value(next.(model)); got != unicodePaste {
				t.Errorf("ctrl+v left %q, want %q", got, unicodePaste)
			}
		})
	}
}

// TestCtrlVKeepsTheScreensOwnMeaning: the conversion sits where a key reaches a
// field, so a screen that gives ctrl+v a meaning of its own keeps it. On the
// list it opens the prompt view, and the clipboard is not even read.
func TestCtrlVKeepsTheScreensOwnMeaning(t *testing.T) {
	reads := 0
	prev := readClipboardText
	readClipboardText = func() (string, bool, error) {
		reads++
		return unicodePaste, true, nil
	}
	t.Cleanup(func() { readClipboardText = prev })

	next, _ := withTodo("ship it").Update(ctrlV)
	got := next.(model)
	if got.stage != stageView {
		t.Errorf("ctrl+v on the list → stage %v, want the prompt view", got.stage)
	}
	if reads != 0 {
		t.Errorf("ctrl+v on the list read the clipboard %d time(s)", reads)
	}
	if v := got.list.input.Value(); v != "" {
		t.Errorf("ctrl+v on the list typed %q into the query box", v)
	}
}

// TestCtrlVWithNothingToPasteLeavesTheField: an empty clipboard, a failed read
// and no local pasteboard all leave a bare field as it was. The library did the
// same with a failed read; nothing here has a message line to say more.
func TestCtrlVWithNothingToPasteLeavesTheField(t *testing.T) {
	for name, stub := range map[string]struct {
		text      string
		supported bool
		err       error
	}{
		"empty":       {"", true, nil},
		"unsupported": {"", false, nil},
		"read failed": {"", true, os.ErrDeadlineExceeded},
	} {
		t.Run(name, func(t *testing.T) {
			stubClipboard(t, stub.text, stub.supported, stub.err)
			m := withTargets(3)
			m.targetList.input.SetValue("ag")
			next, _ := m.Update(ctrlV)
			if v := next.(model).targetList.input.Value(); v != "ag" {
				t.Errorf("query = %q, want it left at %q", v, "ag")
			}
		})
	}
}
