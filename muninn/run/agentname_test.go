package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/muninn/internal/config"
)

// grw097 (design 3): hug tells an agent with no name, once, at its start,
// that nobody can message it until it picks one, with the fix: line.
// Antigravity at SessionStart (which also records the agy process, its
// transcript and folder, so hug msg can verify the conversation later);
// PiG at its session's first message, in the block hug mem hook pig
// prints. A name HUG_USER gives it at start counts as its name.

const nameFix = "fix: hug msg name NICK"

func TestAgyHookTellsUnnamedConversation(t *testing.T) {
	r := newAgyHookRig(t)
	got := r.hook("", "SessionStart", hookConv, "")
	if len(got) != 1 || !strings.Contains(got[0], "no name") || !strings.Contains(got[0], nameFix) {
		t.Fatalf("SessionStart, no name: %q, want one step saying it has no name with %s", got, nameFix)
	}
	b, _ := agylive.Load(agyBase(), hookConv)
	if b.AgyPID != os.Getppid() || b.Transcript != r.transcriptOf(hookConv) || b.Cwd != r.repo {
		t.Errorf("SessionStart recorded %+v, want agy pid %d (the hook's parent), the transcript and cwd %s", b, os.Getppid(), r.repo)
	}
	if again := r.hook("", "SessionStart", hookConv, ""); len(again) != 0 {
		t.Errorf("second SessionStart: %q, want nothing (once)", again)
	}
	// HUG_USER names it at start: no hint, and the name is held.
	got = r.hook("wolf", "SessionStart", hookConv2, "")
	for _, s := range got {
		if strings.Contains(s, nameFix) {
			t.Errorf("SessionStart with HUG_USER=wolf told it to pick a name: %q", got)
		}
	}
	if a, ok := agents.Load(filepath.Join(config.DataDir(), "agents"), "wolf"); !ok || a.ID != hookConv2 || a.Harness != "antigravity" {
		t.Errorf("HUG_USER=wolf at SessionStart: agents/wolf.json %+v %v, want conversation %s", a, ok, hookConv2)
	}
}

func TestPigHookTellsUnnamedSession(t *testing.T) {
	memHome(t)
	// What the hook did and how long each step took, when this fails (5kzcvf).
	t.Cleanup(func() {
		if t.Failed() {
			b, _ := os.ReadFile(filepath.Join(config.DataDir(), "hook.log"))
			t.Logf("hook.log:\n%s", b)
		}
	})
	t.Setenv("HUG_USER", "")
	cwd, _ := os.Getwd()
	run := func(sid, prompt string) string {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"session_id": sid, "prompt": prompt, "cwd": cwd})
		r, w, _ := os.Pipe()
		w.Write(b)
		w.Close()
		prev := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = prev }()
		out, err := captureSurface(t, func() error { return runHook("pig", hookBudget) })
		if err != nil {
			t.Fatalf("hook pig: %v\n%s", err, out)
		}
		return out
	}
	out := run("pig-s1", "zebra crossings in Lisbon")
	if !strings.Contains(out, "no name") || !strings.Contains(out, nameFix) {
		t.Fatalf("first message of an unnamed pig session:\n%q\nwant the name hint with %s", out, nameFix)
	}
	if out := run("pig-s1", "and the next one"); strings.Contains(out, nameFix) {
		t.Errorf("second message: told again\n%s", out)
	}
	// A named session is not told.
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(agents.Save(filepath.Join(config.DataDir(), "agents"), agents.Agent{Name: "fox", Harness: agents.Pig, ID: "pig-s2"}))
	if out := run("pig-s2", "zebra crossings in Lisbon"); strings.Contains(out, nameFix) {
		t.Errorf("named pig session told to pick a name:\n%s", out)
	}
}

// j2ks7d: agy fires no SessionStart when a conversation is resumed (agy
// --conversation=C runs it in a new agy process), so hug's record still
// names the agy that started it, which has quit. The next PreInvocation,
// which precedes every model call, records the agy that runs it now (the
// hook's parent).
func TestAgyHookRecordsResumedAgy(t *testing.T) {
	r := newAgyHookRig(t)
	const quit = 99999999
	if err := agylive.Seen(agyBase(), hookConv, quit, r.transcriptOf(hookConv), r.repo); err != nil {
		t.Fatal(err)
	}
	r.hook("", "PreInvocation", hookConv, "")
	b, _ := agylive.Load(agyBase(), hookConv)
	if b.AgyPID != os.Getppid() || b.Transcript != r.transcriptOf(hookConv) || b.Cwd != r.repo {
		t.Errorf("PreInvocation after a resume recorded %+v, want agy pid %d (the hook's parent; not %d, which quit), the transcript and cwd %s", b, os.Getppid(), quit, r.repo)
	}
}
