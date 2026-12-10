package mcpserver

import (
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
)

// jpt1cq (crab 08:43): memory_remember and memory_forget call BeforeWrite
// with the caller's folder before the store is read, and OnWrite after the
// write: hug mcp asks a project sync's git questions in the first and only
// queues the sync in the second.
func TestMCPWriteCallsBeforeWriteFirst(t *testing.T) {
	f, server, _, syncthing := callerFixture(t)
	cs := connect(t, f.App, server)
	var events []string
	realBefore, realOn, realRead := BeforeWrite, OnWrite, app.MatchesRead
	t.Cleanup(func() { BeforeWrite, OnWrite, app.MatchesRead = realBefore, realOn, realRead })
	BeforeWrite = func(dir string) { events = append(events, "before "+dir) }
	OnWrite = func(scope, dir string) { events = append(events, "write "+dir) }
	app.MatchesRead = func() { events = append(events, "store read") }
	out, bad := call(t, cs, "memory_remember", map[string]any{"cwd": syncthing, "content": "Synthetic quartz builds run in a scratch home."})
	if bad {
		t.Fatal(out)
	}
	id := remembered(t, out).ID
	if want := "before " + syncthing + ",store read,write " + syncthing; strings.Join(events, ",") != want {
		t.Fatalf("memory_remember: %v, want %s", events, want)
	}
	events = nil
	if out, bad := call(t, cs, "memory_forget", map[string]any{"cwd": syncthing, "id": id}); bad {
		t.Fatal(out)
	}
	if want := "before " + syncthing + ",write " + syncthing; strings.Join(events, ",") != want {
		t.Fatalf("memory_forget: %v, want %s", events, want)
	}
}
