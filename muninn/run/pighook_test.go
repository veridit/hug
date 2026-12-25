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

// ajfy9q check 2: hug mem hook pig is what hug's PiG extension runs at
// before_agent_start, once per user message. It reads the Claude Code
// shaped payload ({"session_id","prompt","cwd"}) and prints the bare recall
// block for the extension to hand to the run (no JSON around it, no next:
// line); nothing when no memory matches. Local only: no model call.
// The sessions here are named (grw097: an unnamed one is also told once
// to take a name, TestPigHookTellsUnnamedSession).
func TestPigHookPrintsTheRecallBlock(t *testing.T) {
	memHome(t)
	for _, sid := range []string{"p1", "p2"} {
		if err := agents.Save(filepath.Join(config.DataDir(), "agents"), agents.Agent{Name: "pig" + sid, Harness: agents.Pig, ID: sid}); err != nil {
			t.Fatal(err)
		}
	}
	if out, errOut, code := runCLI(t, "", "remember", "Synthetic fact: the Oslo office kettle boils at ninety degrees."); code != 0 {
		t.Fatalf("remember: %s%s", out, errOut)
	}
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
		out, err := captureSurface(t, func() error { return runHook("pig", 10*time.Second) })
		if err != nil {
			t.Fatalf("hook pig: %v\n%s", err, out)
		}
		return out
	}
	out := run("p1", "What do we know about the Oslo office kettle?")
	// Who it is comes first (je6dqa), then the recall block.
	if !strings.HasPrefix(out, "hug: You are ") || !strings.Contains(out, recallMarker) || !strings.Contains(out, "the Oslo office kettle boils at ninety degrees") {
		t.Fatalf("hook pig with a matching message printed:\n%q\nwant the recall block", out)
	}
	if strings.Contains(out, "hookSpecificOutput") || strings.Contains(out, "next:") {
		t.Fatalf("hook pig wraps or footers the block:\n%s", out)
	}
	// No recall block; the session's first message says who it is (je6dqa).
	if out := run("p2", "zebra crossings in Lisbon"); strings.Contains(out, recallMarker) || !strings.Contains(out, "You are ") {
		t.Fatalf("hook pig with no matching memory printed %q, want only who it is", out)
	}
}
