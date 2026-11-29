// The user's own word lists: reading one is Load's business (it takes their
// paths), and teaching a running dictionary a word (Add) and writing it down
// (AppendWord) are the shared module's — github.com/rohanthewiz/spell. What
// stays here is the one thing about the FILE that is cats-todo's own: the
// header a newly created dictionary opens with.
//
// The two halves of accepting a word go together and are deliberately not one
// call. Adding to the file is what makes the word permanent; adding to the
// loaded set is what makes the underline go away now, without re-reading
// ninety thousand words to learn one. A caller does both, and a caller whose
// write failed does neither, so the list on disk and the list in memory cannot
// disagree about what was accepted. Add is promoted from the embedded
// *wordlist.Dictionary; it must not be called while another goroutine reads
// the dictionary, and nothing here does — the check runs on the UI thread, in
// the same Update the keystroke arrived on.
package spell

import (
	wordlist "github.com/rohanthewiz/spell"
)

// dictHeader is written above the first word of a dictionary file this package
// creates. The file is meant to be opened and edited by hand — that is the
// whole point of a plain list — so it says what it is on the way in, rather
// than being a mystery file that appeared in a config directory.
const dictHeader = `# cats-todo dictionary — one word per line; '#' starts a comment.
# Words listed here are never flagged by the prompt editor's spell check.
`

// AppendWord adds word to the dictionary file at path under cats-todo's
// header, creating the file (and the directory holding it) if it is not there
// yet. It is the on-disk half of accepting a word. A word the file already
// lists, in any case, is not written twice, and the word is written exactly as
// it was typed — see wordlist.AppendWord for why.
func AppendWord(path, word string) error {
	return wordlist.AppendWord(path, dictHeader, word)
}
