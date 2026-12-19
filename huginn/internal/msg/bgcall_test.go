package msg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 2rmfsm: jcode answers a bash call that outlives its foreground time with
// a "started in background" result while the command keeps running. Chained
// hug msg commands after a slow one then ran with no open call and were
// refused "as its own bash command". The result names a status file, jcode's
// own record that the call runs; a running one of this session counts.

// backgroundResult closes sid's last call the way jcode does when it moves
// the command to the background, with a status file saying status for the
// session owner.
func (w *world) backgroundResult(sid, status, owner string) string {
	w.t.Helper()
	n := w.toolN.Load()
	dir := filepath.Join(w.root, "jcode-bg-tasks")
	must(w.t, os.MkdirAll(dir, 0o755))
	task := fmt.Sprintf("%dabcdefgh", n)
	stat := filepath.Join(dir, task+".status.json")
	must(w.t, os.WriteFile(stat, []byte(fmt.Sprintf(`{"task_id":%q,"tool_name":"bash","session_id":%q,"status":%q,"pid":null}`, task, owner, status)), 0o644))
	content := "Command started in background.\n\nTask ID: " + task + "\nName: chain\nOutput file: " + filepath.Join(dir, task+".output") + "\nStatus file: " + stat + "\n\nThe agent will be woken when the task completes."
	w.appendJournal(sid, map[string]any{"append_messages": []any{map[string]any{"id": "bg", "role": "user", "content": []any{toolResult{"tool_result", fmt.Sprintf("toolu_%d", n), content}}}}})
	return stat
}

func TestChainedSendsAfterASlowCommandAreVerifiedByTheRunningTask(t *testing.T) {
	w := newWorld(t)
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	w.getenv["JCODE_SESSION_ID"] = alice

	w.call(alice, "bash", map[string]any{"command": "hug task new slow; hug msg send alfred a; hug msg send alfred b; hug msg send alfred c; hug msg send alfred d"})
	stat := w.backgroundResult(alice, "running", alice)
	for _, body := range []string{"a", "b", "c", "d"} {
		r, code, out := w.run(w.env(w.repoB), "send", "alfred", body)
		if code != 0 {
			t.Fatalf("send %s while the command runs in the background: exit %d\n%s", body, code, out)
		}
		if str(r, "from", "session") != alice {
			t.Errorf("send %s: sender %q, want alice %q", body, str(r, "from", "session"), alice)
		}
	}
	if r, _, _ := w.cli(w.sessions["alfred"], "inbox"); len(list(r, "messages")) != 4 {
		t.Errorf("alfred's inbox: want 4 messages, got %v", r)
	}

	// A fifth from another session is still refused: bob claims it, and
	// bob has no call running hug msg.
	w.getenv["JCODE_SESSION_ID"] = bob
	r, code, out := w.run(w.env(w.repoA), "send", "alfred", "e")
	refused(t, w, r, code, out, "not running hug msg")

	// Once jcode's record says the command is over, the call is not open.
	w.getenv["JCODE_SESSION_ID"] = alice
	must(t, os.WriteFile(stat, []byte(strings.Replace(mustRead(t, stat), `"running"`, `"completed"`, 1)), 0o644))
	r, code, out = w.run(w.env(w.repoB), "send", "alfred", "f")
	refused(t, w, r, code, out, "not running hug msg")
}

// A status file of another session's task, named in alice's transcript,
// proves nothing about alice.
func TestBackgroundTaskOfAnotherSessionIsNoCall(t *testing.T) {
	w := newWorld(t)
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	w.getenv["JCODE_SESSION_ID"] = alice
	w.call(alice, "bash", map[string]any{"command": "hug msg send alfred a"})
	w.backgroundResult(alice, "running", bob)
	r, code, out := w.run(w.env(w.repoB), "send", "alfred", "a")
	refused(t, w, r, code, out, "not running hug msg")
}

// A status file whose task is not the one the result names proves nothing.
func TestBackgroundStatusFileOfAnotherTaskIsNoCall(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	w.getenv["JCODE_SESSION_ID"] = alice
	w.call(alice, "bash", map[string]any{"command": "hug msg send alfred a"})
	stat := w.backgroundResult(alice, "running", alice)
	must(t, os.WriteFile(stat, []byte(strings.Replace(mustRead(t, stat), `"task_id":"`, `"task_id":"x`, 1)), 0o644))
	r, code, out := w.run(w.env(w.repoB), "send", "alfred", "a")
	refused(t, w, r, code, out, "not running hug msg")
}

// hug msg read refused in a chain is loud: exit non-zero, a fix line.
func TestReadRefusedAfterASlowCommandExitsNonZero(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	w.getenv["JCODE_SESSION_ID"] = alice
	w.call(alice, "bash", map[string]any{"command": "hug msg read abc123"})
	w.answerAll(alice)
	r, code, out := w.run(w.env(w.repoB), "read", "abc123")
	refused(t, w, r, code, out, "not running hug msg")
}

func mustRead(t *testing.T, f string) string {
	t.Helper()
	b, err := os.ReadFile(f)
	must(t, err)
	return string(b)
}
