package msg

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/piginbox"
	hugnames "github.com/veridit/hug/internal/names"
)

// je6dqa T1 (check 1): an Antigravity conversation and a PiG session with no
// name each get a distinct list name at their first contact, are told so
// with the rename fix, and hug holds each with given true.
func TestUnnamedAgentsGetDistinctNames(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	p := w.pig(w.repoA)
	var names []string
	for label, run := range map[string]func(...string) (map[string]any, int, string){"agy": c.cli, "pig": p.cli} {
		r, code, out := run("who")
		name := str(r, "me", "name")
		if code != 0 || name == "" {
			t.Fatalf("%s: who gave no name: exit %d\n%s", label, code, out)
		}
		if !strings.Contains(out, "hug named you "+name) || !strings.Contains(out, "hug msg name ") {
			t.Errorf("%s: the reply does not say hug named it, with the rename fix:\n%s", label, out)
		}
		names = append(names, name)
		a, ok := agents.Load(w.agentsDir, name)
		if !ok || !a.Given {
			t.Errorf("%s: agents/%s.json = %+v %v, want given", label, name, a, ok)
		}
	}
	if len(names) == 2 && names[0] == names[1] {
		t.Errorf("both got %q", names[0])
	}
}

// je6dqa T2: an unnamed PiG session's first command, a send, goes out under
// its given name instead of being refused.
func TestUnnamedAgentSendsAtOnce(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	r, code, out := p.cli("send", "alice", "hi")
	if code != 0 {
		t.Fatalf("an unnamed pig's first send: exit %d, want it sent\n%s", code, out)
	}
	if from := str(r, "from", "name"); from == "" || from == "alice" {
		t.Errorf("the message is from %q, want the given name\n%s", from, out)
	}
}

// je6dqa T3: two conversations of one Antigravity get two names, never the
// app's or a model's.
func TestTwoConversationsOfOneAgyGetTwoNames(t *testing.T) {
	w := newWorld(t)
	a, b := w.agy(w.repoA), w.agy(w.repoA)
	ra, _, oa := a.cli("who")
	rb, _, ob := b.cli("who")
	na, nb := str(ra, "me", "name"), str(rb, "me", "name")
	if na == "" || nb == "" || na == nb {
		t.Fatalf("names %q and %q:\n%s\n%s", na, nb, oa, ob)
	}
	for _, n := range []string{na, nb} {
		if k, bad := agents.Reserved(n); bad {
			t.Errorf("%q is %s's name", n, k)
		}
		if !slices.Contains(hugnames.List, n) {
			t.Errorf("%q is not on hug's list of names", n)
		}
	}
}

// je6dqa T4 (check 2): hug msg name refuses an app's or a model's name for
// every caller, with a fix naming a free name; pigeon and hugo are names.
func TestReservedNamesRefused(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	for _, bad := range []string{"antigravity", "agy", "pig", "pig2", "jcode", "hug", "claude", "claudeopus", "gpt5", "gemini", "kimi"} {
		r, code, out := c.cli("name", bad)
		who, _, _ := c.cli("who")
		if code == 0 || !strings.Contains(str(r, "fix"), "you stay "+str(who, "me", "name")) {
			t.Errorf("hug msg name %s: want refused with a fix saying the caller stays %s, got exit %d\n%s", bad, str(who, "me", "name"), code, out)
		}
		if !strings.Contains(str(r, "error"), "shares") && !strings.Contains(str(r, "error"), "every conversation") {
			t.Errorf("hug msg name %s: the refusal does not say whose name it is: %s", bad, str(r, "error"))
		}
	}
	for _, good := range []string{"pigeon", "hugo", "agent7x"} {
		r, code, out := w.agy(w.repoA).cli("name", good)
		isNamed(t, r, code, out, good)
	}
}

// je6dqa T10: a given name renamed by the agent is its own, given false;
// the old name's file is gone and a later contact does not pick again.
func TestRenameAGivenName(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	r, _, _ := c.cli("who")
	given := str(r, "me", "name")
	r, code, out := c.cli("name", "lark")
	isNamed(t, r, code, out, "lark")
	if given == "" {
		t.Fatal("no name was given at first contact")
	}
	if _, ok := agents.Load(w.agentsDir, given); ok {
		t.Errorf("agents/%s.json is still there after the rename", given)
	}
	if a, ok := agents.Load(w.agentsDir, "lark"); !ok || a.Given {
		t.Errorf("lark = %+v %v, want given false", a, ok)
	}
	if r, _, _ = c.cli("who"); str(r, "me", "name") != "lark" {
		t.Errorf("a later contact names it %q, want lark", str(r, "me", "name"))
	}
}

// q5fc65 check 4: hug msg who marks the board's coordinator, live or not:
// the live session's row says coordinator, and the reply names the
// coordinator on its own when it is not live.
func TestWhoMarksTheCoordinator(t *testing.T) {
	w := newWorld(t)
	git(t, w.repoA, "checkout", "-q", "-b", "hug/tasks")
	must(t, os.WriteFile(filepath.Join(w.repoA, "hug.toml"), []byte("[board]\ncoordinator = \"bob\"\n"), 0o644))
	git(t, w.repoA, "add", "hug.toml")
	git(t, w.repoA, "commit", "-q", "-m", "coordinator")
	git(t, w.repoA, "checkout", "-q", "main")
	r, code, out := w.cli(w.sessions["alice"], "who")
	if code != 0 {
		t.Fatalf("who: exit %d\n%s", code, out)
	}
	if s := whoHas(r, "bob"); s == nil || s["coordinator"] != true {
		t.Errorf("bob's row does not say he is the coordinator:\n%s", out)
	}
	if str(r, "coordinator") != "bob" {
		t.Errorf("the reply does not name the coordinator: %q\n%s", str(r, "coordinator"), out)
	}
	if !strings.Contains(out, "coordinator") {
		t.Errorf("the text of who does not mention the coordinator:\n%s", out)
	}
}

// je6dqa (crab 6): sessions that make first contact at the same moment get
// different names.
func TestSessionsAtTheSameMomentGetDifferentNames(t *testing.T) {
	w := newWorld(t)
	e := w.env(w.repoA)
	const n = 8
	var runs []*pigRun
	for i := 0; i < n; i++ {
		runs = append(runs, w.pig(w.repoA))
	}
	got := make([]string, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, r := range runs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			name, _, err := e.EnsureAgentName(hPig, r.id, w.repoA)
			if err != nil {
				t.Errorf("session %d: %v", i, err)
			}
			got[i] = name
		}()
	}
	close(start)
	wg.Wait()
	seen := map[string]int{}
	for i, name := range got {
		if name == "" {
			t.Errorf("session %d has no name", i)
		}
		if j, dup := seen[name]; dup {
			t.Errorf("sessions %d and %d are both %q", j, i, name)
		}
		seen[name] = i
	}
}

// je6dqa (crab 7): a session that has a name keeps it: later contacts do not
// pick again, also when HUG_USER names another.
func TestAGivenNameStaysWithTheSession(t *testing.T) {
	w := newWorld(t)
	e := w.env(w.repoA)
	p := w.pig(w.repoA)
	first, told, err := e.EnsureAgentName(hPig, p.id, w.repoA)
	if err != nil || first == "" || !strings.Contains(told, "hug named you "+first) {
		t.Fatalf("first contact: %q %q %v", first, told, err)
	}
	for i := 0; i < 3; i++ {
		if again, told, err := e.EnsureAgentName(hPig, p.id, w.repoA); err != nil || again != first || told != "" {
			t.Fatalf("contact %d: %q %q %v, want %s and nothing to say", i+2, again, told, err, first)
		}
	}
}

// je6dqa T7: hug task's caller check (AgentCaller) names an unnamed PiG
// session, and gives the same name the next time.
func TestAgentCallerNamesAnUnnamedAgent(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	call := func() (string, bool, error) {
		hug := w.newPID()
		w.parents[hug] = p.pid
		saved := w.getenv
		w.getenv = p.env(nil)
		defer func() { w.getenv = saved }()
		e := w.env(w.repoA)
		e.PID = hug
		_, _, name, ok, err := e.AgentCaller("", nil)
		return name, ok, err
	}
	first, ok, err := call()
	if err != nil || !ok || first == "" {
		t.Fatalf("AgentCaller of an unnamed pig: %q %v %v, want a name", first, ok, err)
	}
	if again, _, _ := call(); again != first {
		t.Errorf("the second call names it %q, want %q", again, first)
	}
	if a, ok := agents.Load(w.agentsDir, first); !ok || !a.Given || a.ID != p.id {
		t.Errorf("agents/%s.json = %+v %v, want the session, given", first, a, ok)
	}
}

// je6dqa (crab's first look, 2): the PiG hook runs before the extension
// registers the run, so a name hug gave has no live run yet. It still counts
// as held for a while: with every name but two held, sessions one after the
// other, and sessions at the same moment, get the two different names.
func TestGivenNameIsHeldBeforeItsRunRegisters(t *testing.T) {
	hold := func(w *world, free ...string) {
		for _, n := range hugnames.List {
			if slices.Contains(free, n) {
				continue
			}
			must(t, agents.Save(w.agentsDir, agents.Agent{Name: n, Harness: agents.Pig, ID: "held-" + n, Folder: w.repoA, At: time.Now(), Given: true}))
		}
	}
	free := []string{hugnames.List[3], hugnames.List[7]}
	t.Run("one after the other", func(t *testing.T) {
		w := newWorld(t)
		hold(w, free...)
		e := w.env(w.repoA)
		a, _, err1 := e.EnsureAgentName(hPig, "pig-first", w.repoA)
		b, _, err2 := e.EnsureAgentName(hPig, "pig-second", w.repoA)
		got := []string{a, b}
		slices.Sort(got)
		want := slices.Clone(free)
		slices.Sort(want)
		if err1 != nil || err2 != nil || !slices.Equal(got, want) {
			t.Fatalf("two sessions got %q and %q (%v %v), want %v", a, b, err1, err2, free)
		}
	})
	t.Run("at the same moment", func(t *testing.T) {
		w := newWorld(t)
		hold(w, free...)
		e := w.env(w.repoA)
		got := make([]string, 2)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := range got {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				got[i], _, _ = e.EnsureAgentName(hPig, fmt.Sprintf("pig-now-%d", i), w.repoA)
			}()
		}
		close(start)
		wg.Wait()
		slices.Sort(got)
		want := slices.Clone(free)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("two sessions at once got %v, want %v", got, want)
		}
	})
}

// je6dqa (pig extension): the hook names a session before the extension
// registers its run, so hug binds the name to the run at the first contact
// that finds both, or what hug task delivers to the name would never arrive.
func TestGivenNameBindsToTheRunWhenItRegisters(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoA)
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "finch", Harness: agents.Pig, ID: p.id, Folder: w.repoA, At: time.Now(), Given: true}))
	if got := piginbox.Named([]string{w.pigDir}, "finch"); len(got) != 0 {
		t.Fatalf("before any contact finch is already bound: %v", got)
	}
	r, code, out := p.cli("who")
	if code != 0 || str(r, "me", "name") != "finch" {
		t.Fatalf("who: exit %d\n%s", code, out)
	}
	if got := piginbox.Named([]string{w.pigDir}, "finch"); len(got) != 1 || got[0].Session != p.id {
		t.Fatalf("after its first contact with the run registered, finch is bound to %v, want the run of %s", got, p.id)
	}
}
