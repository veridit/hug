package team

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// liveRig is ciRig with the pg9hn8 hooks: the member's doing rows, its pig
// session log (a file whose mtime the test sets against the fake clock) and a
// recording poke. A wake that always fails keeps the CI wait recorded, as in
// lion's 3 h 20 min.
type liveRig struct {
	*ciRig
	log string
}

const waitingRow = `{"id":"abc123","state":"doing","stage":"waiting","notes":"","acceptance":[{"text":"first","state":"open"}],"waits":[{"text":"ci run 777 finished","met":false}]}` + "\n"
const activeRow = `{"id":"abc123","state":"doing","stage":"active","notes":"","acceptance":[{"text":"first","state":"open"}]}` + "\n"

func newLiveRig(t *testing.T) *liveRig {
	r := &liveRig{ciRig: newCIRig(t)}
	r.rows = waitingRow
	r.log = filepath.Join(t.TempDir(), "session.jsonl")
	oldS, oldK := SessionLog, CIWake
	SessionLog = func() string { return r.log }
	CIWake = func(name, dir string, w CIWait, text string) error { return fmt.Errorf("wake failed") }
	t.Cleanup(func() { SessionLog, CIWake = oldS, oldK })
	return r
}

// writeLog leaves the session log as it was at mtime, with content.
func (r *liveRig) writeLog(content string, mtime time.Time) {
	if err := os.WriteFile(r.log, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
	if err := os.Chtimes(r.log, mtime, mtime); err != nil {
		r.t.Fatal(err)
	}
}

func (r *liveRig) ciAnswer(status, updated string) {
	r.answer(fmt.Sprintf(`{"status":%q,"conclusion":"success","headSha":"1a2b3c4d5e6f","updatedAt":%q}`, status, updated))
}

// notices are what the coordinator was told, less the two notices that are
// not this task's: 1qy8cq's failed wake and g3j22b's ended session.
func (r *liveRig) notices() (out []string) {
	for _, s := range r.sent {
		if !strings.Contains(s, "could not wake") && !strings.Contains(s, "session ended") {
			out = append(out, s)
		}
	}
	return
}

func (r *liveRig) told(sub string) (n int, last string) {
	for _, s := range r.sent {
		if strings.Contains(s, sub) {
			n, last = n+1, s
		}
	}
	return
}

// pg9hn8 check 1: a CI wait whose run completed 5 min ago, with no turn
// since, is stalled and poked, though hug still records the wait; not a
// second sooner. The poke is sent by the team run, names the run, and the
// wait is still in the rows afterwards.
func TestRunPokesAMemberWhoseCIWaitIsDeadAfterFiveMinutes(t *testing.T) {
	r := newLiveRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		r.ciAnswer("completed", r.now.Add(-4*time.Minute).UTC().Format(time.RFC3339)) // finished 4 min ago
		r.step()
		if len(r.pokes) != 0 {
			t.Errorf("poked %q when the run had been over for 4 min", r.pokes)
		}
		r.now = r.now.Add(time.Minute) // the classifier looks once a minute: 5 min
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 1 || !strings.Contains(r.pokes[0], "777") || !strings.Contains(r.pokes[0], "abc123") {
		t.Fatalf("pokes %q; want one poke naming CI run 777 and abc123", r.pokes)
	}
	if len(r.senders) != 1 || r.senders[0] != "hug team run" {
		t.Fatalf("poke senders %q; want the team run, so the member reads who pokes", r.senders)
	}
	if !strings.Contains(r.rows, "ci run 777 finished") {
		t.Fatal("the rows lost the recorded wait: this test is about a wait that stays recorded")
	}
}

// Ruling 2: a stalled state gets PokeCap pokes, spaced by the grace (a poke
// starts a turn), then the coordinator is told once.
func TestRunTellsTheCoordinatorOnceAfterTheCapOfPokesOnADeadWait(t *testing.T) {
	r := newLiveRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		r.ciAnswer("completed", r.now.Add(-time.Hour).UTC().Format(time.RFC3339))
		for i := 0; i < 8; i++ {
			r.step()
			r.now = r.now.Add(5 * time.Minute)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	got := r.notices()
	if len(r.pokes) != 2 || len(got) != 1 || !strings.Contains(got[0], "wren") || !strings.Contains(got[0], "abc123") {
		t.Fatalf("pokes %d, coordinator told %q; want 2 pokes then one notice naming wren and abc123", len(r.pokes), got)
	}
}

// pg9hn8 check 2: a turn whose log has not grown for 15 min, with a tool call
// open, tells the coordinator once, naming the tool and how long; before
// that it is busy, and it is never poked.
func TestRunTellsTheCoordinatorOfAToolSilentForFifteenMinutes(t *testing.T) {
	r := newLiveRig(t)
	r.rows, r.waits = activeRow, nil
	call := `{"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","id":"c1","name":"bash","arguments":{"command":"while [ $(uptime) ]; do :; done"}}]}}` + "\n"
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		start := r.now
		r.writeLog(call, start)
		r.now = start.Add(14 * time.Minute) // the classifier looks once a minute
		r.step()
		if len(r.notices()) != 0 || len(r.pokes) != 0 {
			t.Errorf("told %q, poked %q before 15 min: a tool running is busy", r.sent, r.pokes)
		}
		r.now = start.Add(15 * time.Minute)
		r.step()
		r.now = start.Add(time.Hour)
		r.step() // once
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.told("bash")
	if n != 1 || len(r.notices()) != 1 || !strings.Contains(msg, "wren") || !strings.Contains(msg, "15m") || !strings.Contains(msg, "\nfix: ") {
		t.Fatalf("told %q; want one message naming wren, bash and 15m with a fix: line", r.sent)
	}
	if len(r.pokes) != 0 {
		t.Fatalf("poked %q a member that is busy", r.pokes)
	}
}

// pg9hn8 check 3: a CI wait whose run is in progress is live: never poked,
// never told, however long the log is silent.
func TestRunNeverPokesALiveCIWait(t *testing.T) {
	r := newLiveRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		r.ciAnswer("in_progress", r.now.UTC().Format(time.RFC3339))
		for i := 0; i < 6; i++ {
			r.step()
			r.now = r.now.Add(10 * time.Minute)
		}
		if r.ghCalls() == 0 {
			t.Error("gh was never asked: the run was not checked")
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 0 || len(r.notices()) != 0 {
		t.Fatalf("poked %q, told %q for a run still in progress", r.pokes, r.notices())
	}
}

// crab's amend on pg9hn8: a wait counts only while hug can see it, and so does
// work. With no pig log found and no turn-end marker hug cannot tell whether
// the member works: the coordinator is told once per episode, naming the
// member and the task, with a fix: line; the member is not poked, and the
// next minutes do not tell again.
func TestRunTellsTheCoordinatorOnceThatItCannotSeeTheMembersSession(t *testing.T) {
	r := newLiveRig(t)
	SessionLog = func() string { return "" }
	r.rows, r.waits = activeRow, nil
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		for i := 0; i < 4; i++ {
			r.step()
			r.now = r.now.Add(time.Hour)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	got := r.notices()
	if len(got) != 1 || !strings.Contains(got[0], "cannot see wren's session") || !strings.Contains(got[0], "abc123") || !strings.Contains(got[0], "\nfix: ") {
		t.Fatalf("told %q; want one message: cannot see wren's session, naming abc123, with a fix: line", got)
	}
	if len(r.pokes) != 0 {
		t.Fatalf("poked %q a member hug cannot see", r.pokes)
	}
}
