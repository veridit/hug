package msg

import "testing"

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
