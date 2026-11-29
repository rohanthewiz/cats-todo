package spell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The generic rules of Add and AppendWord (no repeats, the unfinished last
// line, refusing a word with a space) are tested in github.com/rohanthewiz/spell.
// What is left here is cats-todo's part: its header, and that an accepted word
// quiets the prose check.

// TestAddQuietsTheCheck: a word added to the running dictionary stops being
// flagged at once, capitalized or not, without a reload.
func TestAddQuietsTheCheck(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Check("zorbulate the parser"); len(got) != 1 {
		t.Fatalf("the test word is somehow already known: %+v", got)
	}
	d.Add("zorbulate")
	if got := d.Check("Zorbulate the parser, then zorbulate it"); got != nil {
		t.Errorf("Check after Add = %+v, want nothing flagged", got)
	}
}

// TestAppendWordWritesOurHeader: a dictionary cats-todo creates opens with its
// own header, and Load reads the word back.
func TestAppendWordWritesOurHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".cats-todo", "dictionary.txt")
	if err := AppendWord(path, "zorbulate"); err != nil {
		t.Fatalf("AppendWord: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), dictHeader+"zorbulate\n"; got != want {
		t.Errorf("created file =\n%q\nwant\n%q", got, want)
	}
	if !strings.Contains(dictHeader, "cats-todo") {
		t.Error("the header does not say it is cats-todo's dictionary")
	}
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Known("zorbulate") {
		t.Error("the word written to the file is not known after a reload")
	}
}

// TestAppendWordRefusalsPassThrough: the shared writer's refusals reach the
// Spelling panel unchanged, and no file is created for a refused word.
func TestAppendWordRefusalsPassThrough(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dictionary.txt")
	if err := AppendWord(path, "two words"); err == nil {
		t.Error("AppendWord(two words) succeeded, want an error")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a refused word still created the file")
	}
}
