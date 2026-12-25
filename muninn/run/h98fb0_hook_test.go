package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/muninn/internal/config"
)

// h98fb0: the PiG hook (before_agent_start) puts what was filed for the team
// member while it was starting in front of what the run hears, without the
// session asking to look; the user is HUG_USER; with nothing filed, nothing.
func TestPigHookHandsOverWhatWasFiledForAStartingMember(t *testing.T) {
	memHome(t)
	t.Setenv("HUG_USER", "panda")
	if err := agents.Save(filepath.Join(config.DataDir(), "agents"), agents.Agent{Name: "panda", Harness: agents.Pig, ID: "p1"}); err != nil {
		t.Fatal(err)
	}
	var gotSession, gotUser string
	var queue []string
	prev := deliverMsgTeam
	deliverMsgTeam = func(session, user, folder string) ([]string, error) {
		gotSession, gotUser = session, user
		out := queue
		queue = nil
		return out, nil
	}
	t.Cleanup(func() { deliverMsgTeam = prev })
	cwd, _ := os.Getwd()
	run := func() string {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"session_id": "p1", "prompt": "zebra crossings in Lisbon", "cwd": cwd})
		r, w, _ := os.Pipe()
		w.Write(b)
		w.Close()
		prevIn := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = prevIn }()
		out, err := captureSurface(t, func() error { return runHook("pig", 10*time.Second) })
		if err != nil {
			t.Fatalf("hook pig: %v\n%s", err, out)
		}
		return out
	}
	queue = []string{"hug msg from crab (jcode, /x) [abc123]:\nyour work order"}
	out := run()
	if !strings.Contains(out, "your work order") || gotSession != "p1" || gotUser != "panda" {
		t.Fatalf("hook printed %q (session %q, user %q), want the order handed over", out, gotSession, gotUser)
	}
	if out := run(); strings.Contains(out, "your work order") {
		t.Fatalf("second hook repeats it: %q", out)
	}
}
