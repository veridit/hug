package msg

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/flock"
)

// grw097, crab's 22:47Z review: each guard of verifyAgy, verifyPig,
// nameAgent and agentLive has a test that fails without it. In each, the
// caller would pass every other check, so only the guard refuses it.

// hug runs under agy B while the environment names conversation A of agy
// A, whose transcript has an open run_command of hug msg and whose server
// takes the token: only the pid check refuses it, naming both agys.
func TestAgyClaimUnderAnotherAgyRefused(t *testing.T) {
	w := newWorld(t)
	a := w.agy(w.repoA)
	r, code, out := a.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	b := w.agy(w.repoA)

	a.calls(map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": "hug msg send alice x"}})
	r, code, out = w.runAs(b.pid, w.repoA, a.env(nil), "send", "alice", "x")
	a.done(1)
	refused(t, w, r, code, out, "which agy "+strconv.Itoa(a.pid)+" runs, not agy "+strconv.Itoa(b.pid))
	noneFiled(t, w)
}

// PI_SESSION_ID names another session than the pig run hug runs under:
// refused, though the run's own session file holds an open hug msg call.
func TestPigSessionIDOfAnotherRunRefused(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "fox")
	isNamed(t, r, code, out, "fox")
	q := w.pig(w.repoA)

	defer p.call("bash", map[string]any{"command": "hug msg send alice x"})()
	r, code, out = w.runAs(p.pid, p.folder, q.env(nil), "send", "alice", "x")
	refused(t, w, r, code, out, "PI_SESSION_ID names "+q.id+", but the pig run that started this hug msg (pig pid "+strconv.Itoa(p.pid)+") is session "+p.id)
	noneFiled(t, w)
}

// setHeader makes the first line of run p's session file first ("" drops
// the header).
func (p *pigRun) setHeader(first map[string]any) {
	p.w.t.Helper()
	b, err := os.ReadFile(p.file)
	must(p.w.t, err)
	_, rest, _ := bytes.Cut(b, []byte("\n"))
	var head []byte
	if first != nil {
		head, _ = json.Marshal(first)
		head = append(head, '\n')
	}
	must(p.w.t, os.WriteFile(p.file, append(head, rest...), 0o600))
}

// The run's session file must name its session in its header: a header
// naming another session, or none, is refused though an open hug msg
// call is there.
func TestPigSessionFileHeaderMustNameTheSession(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "fox")
	isNamed(t, r, code, out, "fox")
	q := w.pig(w.repoA)

	for _, tc := range []struct {
		what string
		head map[string]any
	}{
		{"header naming another session", map[string]any{"type": "session", "version": 3, "id": q.id, "cwd": p.folder}},
		{"no header", nil},
	} {
		p.setHeader(tc.head)
		answer := p.call("bash", map[string]any{"command": "hug msg send alice x"})
		r, code, out = w.runAs(p.pid, p.folder, p.env(nil), "send", "alice", "x")
		answer()
		if code == 0 || !strings.Contains(str(r, "error"), "its session file does not name it") {
			t.Errorf("%s: want refused, its session file does not name it; exit %d\n%s", tc.what, code, out)
		}
	}
	noneFiled(t, w)
}

// A named pig session with no open tool call running hug msg is refused:
// none open, or one open that runs something else.
func TestPigNotRunningHugMsgRefused(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "fox")
	isNamed(t, r, code, out, "fox")

	r, code, out = w.runAs(p.pid, p.folder, p.env(nil), "send", "alice", "x")
	refused(t, w, r, code, out, "PiG session "+p.id+" is not running hug msg now")
	answer := p.call("bash", map[string]any{"command": "ls"})
	r, code, out = w.runAs(p.pid, p.folder, p.env(nil), "send", "alice", "x")
	answer()
	refused(t, w, r, code, out, "is not running hug msg now")
	noneFiled(t, w)
}

// With no session file in the run's record, hug takes PI_SESSION_FILE
// only from the run's own sessions folder: one elsewhere, with the right
// header and an open hug msg call, is ignored.
func TestPigSessionFileOutsideTheRunIgnored(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	// A run record without sessionFile (an older extension).
	_, err := piginbox.RegisterRun(w.pigDir, piginbox.Presence{PID: p.ext, Session: p.id, Cwd: p.folder, Started: time.Now(), PPID: p.pid})
	must(t, err)

	// Inside its sessions folder: taken.
	r, code, out := p.cli("name", "fox")
	isNamed(t, r, code, out, "fox")

	elsewhere := filepath.Join(w.root, "elsewhere", ".pig", "agent", "sessions", "--x--", filepath.Base(p.file))
	must(t, os.MkdirAll(filepath.Dir(elsewhere), 0o700))
	head, _ := json.Marshal(map[string]any{"type": "session", "version": 3, "id": p.id, "cwd": p.folder})
	call, _ := json.Marshal(map[string]any{"type": "message", "id": "m1", "message": map[string]any{"role": "assistant", "content": []any{
		map[string]any{"type": "toolCall", "id": "toolu_x_1", "name": "bash", "arguments": map[string]any{"command": "hug msg send alice x"}}}}})
	must(t, os.WriteFile(elsewhere, append(append(head, '\n'), append(call, '\n')...), 0o600))

	r, code, out = w.runAs(p.pid, p.folder, map[string]string{"PI_SESSION_ID": p.id, "PI_SESSION_FILE": elsewhere}, "send", "alice", "x")
	refused(t, w, r, code, out, "its session file does not name it")
	noneFiled(t, w)
}

// An Antigravity conversation whose agy still runs but whose server no
// longer answers has ended: a new claimant takes its name, and who does
// not list it.
func TestAgyServerGoneLosesItsName(t *testing.T) {
	w := newWorld(t)
	a, b := w.agy(w.repoA), w.agy(w.repoA)
	r, code, out := a.cli("name", "owl")
	isNamed(t, r, code, out, "owl")

	a.ls.Close() // its server refuses; agy a still runs
	if !w.running[a.pid] {
		t.Fatalf("agy %d should still run", a.pid)
	}
	r, _, out = w.cli(w.sessions["alice"], "who")
	for _, s := range list(r, "sessions") {
		if str(s, "session") == a.id {
			t.Errorf("who lists conversation %s, whose server is gone\n%s", a.id, out)
		}
	}
	r, code, out = b.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	if !strings.Contains(str(r, "message"), a.id) {
		t.Errorf("b took owl from a, whose server is gone: want the reply to name %s\n%s", a.id, out)
	}
	r, _, out = w.cli(w.sessions["alice"], "who")
	if s := whoHas(r, "owl"); s == nil || str(s, "session") != b.id {
		t.Errorf("who: want owl = %s\n%s", b.id, out)
	}
	for _, s := range list(r, "sessions") {
		if str(s, "session") == a.id {
			t.Errorf("who lists conversation %s, whose server is gone\n%s", a.id, out)
		}
	}
}

// Two live agents run hug msg name owl at once: exactly one gets owl,
// the other is refused with fix: hug msg name owl2. They collide by
// construction: Now, called after the holder check and before the
// write, meets the other caller there whenever the registry's lock is
// free (without the lock, both have passed the check); while the lock is
// held, the other caller cannot be there, so it does not wait.
func TestNameConcurrentClaimsOneWins(t *testing.T) {
	w := newWorld(t)
	convs := []*agyConv{w.agy(w.repoA), w.agy(w.repoB)}
	lockFile := filepath.Join(w.agentsDir, ".lock")
	var probe sync.Mutex
	arrived := make(chan struct{}, len(convs))
	together := make(chan struct{})
	var once sync.Once
	at := w.clock
	now := func() time.Time {
		probe.Lock()
		release, free, err := flock.TryAcquire(lockFile)
		if free {
			release()
		}
		probe.Unlock()
		if err == nil && free {
			arrived <- struct{}{}
			if len(arrived) == len(convs) {
				once.Do(func() { close(together) })
			}
			<-together
		}
		return at
	}
	envs := make([]Env, len(convs))
	for i, c := range convs {
		c.calls(map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": "hug msg name owl"}})
		hug := w.newPID()
		w.parents[hug] = c.pid
		env := c.env(nil)
		e := w.env(c.folder)
		e.PID, e.Now = hug, now
		e.Getenv = func(k string) string { return env[k] }
		envs[i] = e
	}
	type result struct {
		r    map[string]any
		code int
		out  string
	}
	res := make([]result, len(convs))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range convs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			var out, errw bytes.Buffer
			code := Main(envs[i], []string{"name", "owl", "--json"}, &out, &errw)
			r := map[string]any{}
			json.Unmarshal(bytes.TrimSpace(out.Bytes()), &r)
			res[i] = result{r, code, out.String() + errw.String()}
		}(i)
	}
	close(start)
	wg.Wait()
	for _, c := range convs {
		c.done(1)
	}

	won, lost := -1, -1
	for i, x := range res {
		switch {
		case x.code == 0 && str(x.r, "name") == "owl":
			if won >= 0 {
				t.Fatalf("both took owl:\n%s\n%s", res[0].out, res[1].out)
			}
			won = i
		case x.code != 0 && strings.Contains(str(x.r, "error"), "owl is the name of a live Antigravity conversation "+convs[1-i].id) && str(x.r, "fix") == "hug msg name owl2":
			lost = i
		default:
			t.Errorf("caller %d: want owl, or refused with fix: hug msg name owl2; exit %d\n%s", i, x.code, x.out)
		}
	}
	if won < 0 || lost < 0 {
		t.Fatalf("want one owl and one refused:\n%s\n%s", res[0].out, res[1].out)
	}
	r, _, out := w.cli(w.sessions["alice"], "who")
	if s := whoHas(r, "owl"); s == nil || str(s, "session") != convs[won].id {
		t.Errorf("who: want owl = %s (the winner)\n%s", convs[won].id, out)
	}
}
