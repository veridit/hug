package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
	hugnames "github.com/veridit/hug/internal/names"
	"github.com/veridit/hug/muninn/internal/config"
)

// q5fc65 check 3: the first thing a new session hears from hug names itself,
// the board's coordinator and how to reach it: "You are NAME. The coordinator
// of this board is crab: hug msg send crab". An agent named by HUG_USER hears
// it too; once only.
func TestFirstLineNamesTheSessionAndTheCoordinator(t *testing.T) {
	r := newAgyHookRig(t) // its board's coordinator is crab
	for _, user := range []string{"", "wolf"} {
		conv := map[string]string{"": hookConv, "wolf": hookConv2}[user]
		got := r.hook(user, "SessionStart", conv, "")
		if len(got) == 0 {
			t.Fatalf("HUG_USER=%q: the session heard nothing", user)
		}
		first := got[0]
		if !strings.HasPrefix(first, "hug: You are ") && !strings.Contains(first, "You are ") {
			t.Errorf("HUG_USER=%q: the first line does not say who it is: %q", user, first)
		}
		if user != "" && !strings.Contains(first, "You are wolf.") {
			t.Errorf("the first line does not name wolf: %q", first)
		}
		if !strings.Contains(first, "The coordinator (foreman) of this board is crab: hug msg send crab") {
			t.Errorf("HUG_USER=%q: the first line does not name the coordinator and how to reach it: %q", user, first)
		}
		if again := r.hook(user, "SessionStart", conv, ""); len(again) != 0 {
			t.Errorf("HUG_USER=%q: told again: %q", user, again)
		}
	}
}

// pigHook is the first message of PiG session sid, as hug mem hook pig sees it.
func pigHook(t *testing.T, cwd, sid, prompt string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"session_id": sid, "prompt": prompt, "cwd": cwd})
	r, w, _ := os.Pipe()
	w.Write(b)
	w.Close()
	prev := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = prev }()
	out, err := captureSurface(t, func() error { return runHook("pig", 10*time.Second) })
	if err != nil {
		t.Fatalf("hook pig: %v\n%s", err, out)
	}
	return out
}

// je6dqa + q5fc65, PiG first (it is the case that failed for Jørgen): a plain
// PiG session's first message is answered with its name, given by hug from
// the shared list, and the board's coordinator: "You are heron. The
// coordinator (foreman) of this board is crab: hug msg send crab", once. A
// HUG_USER that is free is the name. The coordinator itself hears who it is.
func TestPigHookFirstLineNamesTheSessionAndTheCoordinator(t *testing.T) {
	r := newAgyHookRig(t) // a repo whose coordinator is crab; the cwd is in it
	t.Setenv("HUG_USER", "")
	out := pigHook(t, r.repo, "pig-p1", "zebra crossings in Lisbon")
	m := regexp.MustCompile(`You are ([a-z]+)\. The coordinator \(foreman\) of this board is crab: hug msg send crab`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("an unnamed pig session's first message:\n%s\nwant \"You are NAME. The coordinator (foreman) of this board is crab: hug msg send crab\"", out)
	}
	if !slices.Contains(hugnames.List, m[1]) {
		t.Errorf("hug named it %q, which is not on hug's list of names", m[1])
	}
	if strings.Contains(out, "no name yet") || !strings.Contains(out, "rename: hug msg name NICK") {
		t.Errorf("the first message still asks it to pick a name, or lacks the rename fix:\n%s", out)
	}
	if a, ok := agents.Of(filepath.Join(config.DataDir(), "agents"), agents.Pig, "pig-p1"); !ok || a.Name != m[1] || !a.Given {
		t.Errorf("agents file of the session: %+v %v, want %s given", a, ok, m[1])
	}
	if !strings.HasPrefix(out, "hug: You are ") {
		t.Errorf("the line is not the first thing the session hears:\n%s", out)
	}
	if again := pigHook(t, r.repo, "pig-p1", "and the next one"); strings.Contains(again, "You are ") {
		t.Errorf("second message: told again\n%s", again)
	}
	// A second session at once gets another name.
	out2 := pigHook(t, r.repo, "pig-p2", "another")
	if m2 := regexp.MustCompile(`You are ([a-z]+)\.`).FindStringSubmatch(out2); m2 == nil || m2[1] == m[1] {
		t.Errorf("the second session heard %v, want a name of its own, not %s:\n%s", m2, m[1], out2)
	}
	// A free HUG_USER is the name; hug does not pick.
	t.Setenv("HUG_USER", "wolf")
	if out := pigHook(t, r.repo, "pig-p3", "x"); !strings.Contains(out, "You are wolf. The coordinator (foreman) of this board is crab: hug msg send crab") {
		t.Errorf("HUG_USER=wolf:\n%s", out)
	}
	// The coordinator hears who it is.
	t.Setenv("HUG_USER", "crab")
	if out := pigHook(t, r.repo, "pig-p4", "x"); !strings.Contains(out, "You are crab, the coordinator (foreman) of this board") {
		t.Errorf("HUG_USER=crab:\n%s", out)
	}
}

// q5fc65 check 3, the other apps. Claude Code and Codex: hug msg from their
// shell goes out as the person at the terminal, so the first line names the
// coordinator and gives no command, and says "You are NAME" only when a
// person gave HUG_USER. Once per session first thing.
func TestClaudeAndCodexFirstLineNamesTheCoordinatorWithNoCommand(t *testing.T) {
	r := newAgyHookRig(t) // coordinator crab
	for _, h := range []string{"claude", "codex"} {
		t.Setenv("HUG_USER", "")
		out := promptHook(t, h, h+"-q1", r.repo, "carry on")
		if !strings.Contains(out, `"additionalContext":"hug: The coordinator (foreman) of this board is crab.`) {
			t.Errorf("%s: first prompt:\n%s\nwant the coordinator first", h, out)
		}
		if strings.Contains(out, "You are ") || strings.Contains(out, "hug msg send") {
			t.Errorf("%s: names itself or gives a send command although a send goes out as the person:\n%s", h, out)
		}
		if again := promptHook(t, h, h+"-q1", r.repo, "and the next"); strings.Contains(again, "coordinator (foreman)") {
			t.Errorf("%s: told twice:\n%s", h, again)
		}
		t.Setenv("HUG_USER", "wolf")
		if out := promptHook(t, h, h+"-q2", r.repo, "carry on"); !strings.Contains(out, `"additionalContext":"hug: You are wolf. The coordinator (foreman) of this board is crab.`) {
			t.Errorf("%s with HUG_USER=wolf:\n%s", h, out)
		}
	}
}

// jcode: its own session name and the coordinator, with the command (a jcode
// session sends as itself), in the first tool result, once.
func TestJcodeFirstLineNamesTheSessionAndTheCoordinator(t *testing.T) {
	r := newAgyHookRig(t)
	home := filepath.Join(t.TempDir(), ".jcode")
	os.MkdirAll(filepath.Join(home, "sessions"), 0o700)
	j := &jcodeTurns{t: t, home: home, sid: "session_owl_1", stamp: filepath.Join(home, "stamp")}
	t.Setenv("JCODE_HOME", home)
	t.Setenv("JCODE_HOOK_SESSION_ID", j.sid)
	t.Setenv("JCODE_HOOK_CWD", r.repo)
	out := staleTurn(t, j, "m1", "carry on")
	if !strings.Contains(out, "You are owl. The coordinator (foreman) of this board is crab: hug msg send crab") {
		t.Fatalf("jcode: the first tool result:\n%s", out)
	}
	if again := staleTurn(t, j, "m2", "and the next"); strings.Contains(again, "coordinator (foreman)") {
		t.Errorf("jcode: told twice:\n%s", again)
	}
}
