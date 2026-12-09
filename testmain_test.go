// testmain_test.go — the package's test harness: every test runs against an
// empty, throwaway config directory instead of the developer's own.
package main

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points CATS_TODO_CONFIG_DIR at a fresh temp directory for the whole
// run, before any test starts.
//
// The shared fixtures (newTestModel, withForm, withTodo and everything built
// on them) go through newModel, and newModel calls loadSettings, which reads
// settings.json from configBaseDir. Without this, that file was the real
// ~/.config/cats-todo/settings.json, so the suite checked whatever the person
// running it had last toggled. With softWrap or spellcheck off, the form tests
// drew an unwrapped or unchecked editor. With listSoftWrap, orderByPriority or
// showFrozen changed, the list tests drew wrapped rows with no hover cards,
// re-sorted rows or hidden rows. Twenty-one tests failed that way, none of them
// because of a code change (N-088).
//
// Why one process-wide override and not a defaultSettings() fixture:
//   - It covers every road to the config directory, not just the one through
//     newModel. The spell panel's global word list (spellDictGlobalPath), the
//     prompt library (promptLibPath) and init's install paths all resolve
//     through configBaseDir as well.
//   - It covers writes as well as reads. A test that presses alt+z, or that
//     ticks a View-panel toggle on a newTestModel, calls saveSettings. Without
//     the override that save lands in the real file and changes the next
//     launch of the real manager.
//   - Fixtures added later are covered without remembering to opt in.
//
// Tests that need their own directory still call t.Setenv(configDirEnvVar, …)
// (newModelInTemp, TestConfigBaseDir), and t.Setenv puts this value back when
// they finish. The directory starts empty, so loadSettings gets a missing
// file and returns defaultSettings(). The tests check against those documented
// defaults.
//
// Subprocesses (the pty tests) inherit the environment, so they are isolated
// too.
func TestMain(m *testing.M) {
	os.Exit(runIsolated(m))
}

// runIsolated is TestMain's body, split out so the deferred cleanup runs
// before os.Exit, which would skip it.
func runIsolated(m *testing.M) int {
	dir, err := os.MkdirTemp("", "cats-todo-test-config-")
	if err != nil {
		// Running against the real config dir is the bug this file fixes, so
		// refuse rather than fall back to it.
		fmt.Fprintln(os.Stderr, "TestMain: cannot make a temp config dir:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv(configDirEnvVar, dir); err != nil {
		fmt.Fprintln(os.Stderr, "TestMain: cannot set", configDirEnvVar+":", err)
		return 1
	}
	return m.Run()
}
