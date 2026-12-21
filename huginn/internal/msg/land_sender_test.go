package msg

import (
	"encoding/json"
	"strings"
	"testing"
)

// 1tym83 check 3: hug land tells its caller from sender 'hug land' (harness
// team), though the caller's session has only a hug task land call open,
// not a hug msg call.
func TestLandMessageReachesCallerWithAToolCallOpen(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alfred")
	sid := w.sessions["alfred"]
	w.call(sid, "bash", map[string]any{"command": "hug land 1tym83 --model test-model", "intent": "land"})
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	if err := w.env(w.repoA).SendLand(w.worktreeA, "alfred", "1tym83", "hug land 1tym83: on main abc"); err != nil {
		t.Fatalf("SendLand to a caller with a tool call open: %v", err)
	}
	files := w.files(w.repoOffice(w.repoA))
	var got *Message
	for _, f := range files {
		if !strings.HasPrefix(f, "msg/") {
			continue
		}
		var m Message
		if err := json.Unmarshal([]byte(w.show(w.repoOffice(w.repoA), f)), &m); err != nil {
			t.Fatal(err)
		}
		got = &m
	}
	if got == nil {
		t.Fatalf("no message filed: %v", files)
	}
	if got.From.Name != LandSender || got.From.Harness != "team" || got.To.Session != sid || got.Task != "1tym83" {
		t.Errorf("stored = from %+v to %+v task %q; want from %q (team) to alfred's session %s about 1tym83", got.From, got.To, got.Task, LandSender, sid)
	}
	if p := pushText(*got); !strings.HasPrefix(p, "hug msg from hug land (team, ") {
		t.Errorf("pushText = %q", p)
	}
}
