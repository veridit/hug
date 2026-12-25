package msg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// teamLiveFile writes DATA/team/live/NAME.json for a hug team run of the board
// at repo: this test process stands for the run (its pid is alive).
func (w *world) teamLiveFile(name, repo string) {
	w.t.Helper()
	dir := filepath.Join(w.root, "data", "team", "live")
	must(w.t, os.MkdirAll(dir, 0o755))
	b, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "role": "engineer", "board": w.repoOffice(repo), "started": time.Now().UTC().Format(time.RFC3339)})
	must(w.t, os.WriteFile(filepath.Join(dir, name+".json"), b, 0o644))
}

// h98fb0 check 1: hug team run started panda for this board and its PiG run
// has not registered; an older live jcode session called panda works in
// another repository of the client. The message waits for the member.
func TestSendToAStartingMemberDoesNotGoToAnOldSessionOfItsName(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "your work order")
	if code != 0 {
		t.Fatalf("alice -> panda: exit %d\n%s", code, out)
	}
	if got := str(r, "to", "session"); got == old {
		t.Fatalf("the order went to the old session %s in repoB, not to the member of repoA's board\n%s", old, out)
	}
	id := str(r, "id")
	member := w.pig(w.repoA)
	if got := inboxIDs(t, w, member); len(got) != 0 {
		t.Fatalf("an unregistered pig run has an inbox before it is named: %v", got)
	}
	w.userRun(member, "panda")
	if got := inboxIDs(t, w, member); len(got) != 1 || got[0] != id {
		t.Fatalf("the member's inbox once it registered = %v, want [%s]\n%s", got, id, out)
	}
}

// h98fb0 check 2: no live file of this board: the older session still gets it.
func TestSendToANameWithoutALiveFileOfThisBoardGoesToTheOldSession(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoB) // another board's member
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 || str(r, "to", "session") != old {
		t.Fatalf("alice -> panda: to %q (exit %d), want the session %s\n%s", str(r, "to", "session"), code, old, out)
	}
}
