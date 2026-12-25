package msg

import (
	"strings"
	"testing"
)

// 3cxk52: only the sessions of this board's repository count.
func TestLiveSessionsOfCountsOnlyTheRepositoryOfTheFolder(t *testing.T) {
	w := newWorld(t)
	w.addSession("crab", w.repoE, w.daemon)
	e := w.env(w.repoD)
	if got := e.LiveSessionsOf("crab", w.repoD); len(got) != 0 {
		t.Errorf("a crab in another repository counts: %v", got)
	}
	if got := e.LiveSessionsOf("crab", w.repoE); len(got) != 1 {
		t.Errorf("the crab of this repository: %v, want one", got)
	}
}

// 9er4ew: the refusal's line names the session's harness; it printed an empty
// "()" (the client root, empty for a plain local session).
func TestLiveSessionsOfNamesTheHarnessNotAnEmptyClient(t *testing.T) {
	w := newWorld(t)
	w.addSession("crab", w.repoE, w.daemon)
	got := w.env(w.repoD).LiveSessionsOf("crab", w.repoE)
	if len(got) != 1 || strings.Contains(got[0], "()") || !strings.Contains(got[0], "(jcode)") {
		t.Errorf("want the harness in the parentheses: %q", got)
	}
}
