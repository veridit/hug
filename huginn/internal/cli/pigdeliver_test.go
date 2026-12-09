package cli

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// fakePig is a pig run with hug's PiG extension, as far as hug sees it
// (1n8qd7 check 3): a presence for name under its agent folder, and the
// extension's loop, piginbox.Take every 20 ms, handing each message to
// the session (got).
type fakePig struct {
	dir  string
	pid  int
	mu   sync.Mutex
	got  []string
	stop chan struct{}
}

func newFakePig(t *testing.T, name, cwd string, take bool) *fakePig {
	t.Helper()
	return newFakePigAs(t, name, "pig-"+name+"-1", cwd, take)
}

// newFakePigAs is a pig run called name with PiG session session, working
// in cwd (the folder its extension records, 1kgdex: hug delivers a board's
// item only to a run in the board's repository).
func newFakePigAs(t *testing.T, name, session, cwd string, take bool) *fakePig {
	t.Helper()
	p := &fakePig{dir: t.TempDir(), pid: os.Getpid(), stop: make(chan struct{})}
	if _, err := piginbox.Register(p.dir, piginbox.Presence{PID: p.pid, Session: session, Name: name, Cwd: cwd, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	t.Cleanup(func() { close(p.stop); <-done })
	go func() {
		defer close(done)
		for {
			if take {
				piginbox.Take(p.dir, p.pid, session, func(m string) error {
					p.mu.Lock()
					p.got = append(p.got, m)
					p.mu.Unlock()
					return nil
				})
			}
			select {
			case <-p.stop:
				return
			case <-time.After(20 * time.Millisecond):
			}
		}
	}()
	return p
}

func (p *fakePig) messages() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.got...)
}

// 1n8qd7 check 3 (hug's side): the coordinator runs in PiG, not jcode. A
// request reaches its pig run through the extension's inbox, the receipt
// names the PiG session; a pig run whose extension does not take it is
// not delivered, with why, and nothing stays in its inbox.
func TestRequestReachesPigSession(t *testing.T) {
	t.Parallel()
	a := app(t)
	pig := newFakePig(t, "crab", a.Cwd, true)
	a.JcodeHomes = []string{}
	a.PigAgentDirs = []string{pig.dir}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	r := execute(t, a, "request", id, "make it per board", "--as", "jhf")
	if want := "pending, delivered to crab (pig-crab-1) through hug's PiG extension, pid " + itoaTest(int64(pig.pid)); r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	msgs := pig.messages()
	if len(msgs) != 1 || !strings.Contains(msgs[0], "  make it per board\n") || !strings.Contains(msgs[0], "hug task resolve "+id+" 1") {
		t.Fatalf("the pig session got %q", msgs)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 delivered to crab (pig-crab-1): hug's PiG extension, pid ") {
		t.Fatalf("History:\n%s", f)
	}
	// A pig run that does not take it: not delivered, and why.
	deaf := newFakePig(t, "wolf", a.Cwd, false)
	a.PigAgentDirs = []string{deaf.dir}
	execute(t, a, "coordinator", "wolf")
	r = execute(t, a, "request", id, "second", "--as", "jhf")
	want := "pending, not delivered: no jcode session named wolf on this machine; wolf's PiG session pig-wolf-1 (hug's PiG extension, pid " + itoaTest(int64(deaf.pid)) + ") did not take it within 5s"
	if r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	if ents, _ := os.ReadDir(piginbox.InboxDir(deaf.dir, deaf.pid)); len(ents) != 0 {
		var names []string
		for _, e := range ents {
			names = append(names, e.Name())
		}
		t.Fatalf("the inbox keeps %q", names)
	}
	if _, err := os.Stat(filepath.Join(deaf.dir, "hug", "live", "wolf")); err != nil {
		t.Fatal(err)
	}
}
