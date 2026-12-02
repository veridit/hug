package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// callerFixture is one hug mcp as on 2026-11-28 (5kn3n7): the global jcode
// instance, its server started in lodgebook, serving a session that works
// in syncthing. Both folders are projects (.muninn/project, no git).
func callerFixture(t *testing.T) (f *scopetest.Fixture, server app.Binding, lodgebook, syncthing string) {
	t.Helper()
	f = scopetest.New(t)
	lodgebook = filepath.Join(f.Root, "Hermon", "lodgebook")
	syncthing = filepath.Join(f.Root, "syncthing")
	for dir, id := range map[string]string{lodgebook: "lodgebook-id", syncthing: "rc-82f3e8642441ebef"} {
		if err := os.MkdirAll(filepath.Join(dir, ".muninn"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".muninn", "project"), []byte(id+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("JCODE_HOME", "")
	server = f.App.Bound("", lodgebook)
	if server.Err != nil {
		t.Fatal(server.Err)
	}
	return f, server, lodgebook, syncthing
}

func remembered(t *testing.T, out string) idOut {
	t.Helper()
	var r idOut
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("reply %q: %v", out, err)
	}
	return r
}

func memoryCount(t *testing.T) int {
	t.Helper()
	mems, err := ingest.LoadNative(app.NativePath())
	if err != nil {
		t.Fatal(err)
	}
	return len(mems)
}

// TestMCPMemoryWritesUseTheCallersDirectory (5kn3n7 check 1): one server,
// two callers in two folders: each memory lands in its caller's project,
// never in the server's folder; reads agree with writes; a call without a
// folder is refused with a fix: line, unless it says global on purpose.
func TestMCPMemoryWritesUseTheCallersDirectory(t *testing.T) {
	f, server, lodgebook, syncthing := callerFixture(t)
	cs := connect(t, f.App, server)

	out, bad := call(t, cs, "memory_remember", map[string]any{"cwd": syncthing, "content": "Synthetic tmp keeps its own go.mod for the quartz repro tests."})
	if bad {
		t.Fatal(out)
	}
	r := remembered(t, out)
	if u, err := f.App.DB.Resolve(r.ID); err != nil || u.Scope != "project:rc-82f3e8642441ebef" {
		t.Fatalf("syncthing caller's memory landed in %q (%v), want project:rc-82f3e8642441ebef", u.Scope, err)
	}
	out, bad = call(t, cs, "memory_remember", map[string]any{"cwd": lodgebook, "content": "Synthetic lodgebook invoices are numbered per quartz season."})
	if bad {
		t.Fatal(out)
	}
	if u, err := f.App.DB.Resolve(remembered(t, out).ID); err != nil || u.Scope != "project:lodgebook-id" {
		t.Fatalf("lodgebook caller's memory landed in %q (%v)", u.Scope, err)
	}

	// Reads take the caller's folder too: each sees its own project only.
	out, bad = call(t, cs, "memory_search", map[string]any{"cwd": syncthing, "query": "quartz go.mod invoices season", "limit": 30})
	if bad {
		t.Fatal(out)
	}
	if !strings.Contains(out, "own go.mod") || strings.Contains(out, "invoices") {
		t.Fatalf("syncthing search must see syncthing, not lodgebook:\n%s", out)
	}
	out, bad = call(t, cs, "memory_recall", map[string]any{"cwd": lodgebook, "message": "quartz invoices go.mod season"})
	if bad {
		t.Fatal(out)
	}
	if strings.Contains(out, "own go.mod") {
		t.Fatalf("lodgebook recall showed syncthing's memory:\n%s", out)
	}
	// Forget from the other project is refused: it is not visible there.
	if out, bad = call(t, cs, "memory_forget", map[string]any{"cwd": lodgebook, "id": r.ID}); !bad {
		t.Fatalf("lodgebook forgot syncthing's memory: %s", out)
	}

	// No folder: refused, with a fix: line naming cwd and place global.
	before := memoryCount(t)
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"memory_remember", map[string]any{"content": "Synthetic rule without a folder."}},
		{"memory_remember", map[string]any{"content": "Synthetic rule without a folder.", "place": "here"}},
		{"memory_search", map[string]any{"query": "quartz"}},
		{"memory_recall", map[string]any{"message": "quartz"}},
		{"memory_forget", map[string]any{"id": r.ID}},
		{"memory_related", map[string]any{"id": r.ID}},
		{"memory_dream", map[string]any{}},
	} {
		out, bad := call(t, cs, tc.tool, tc.args)
		if !bad || !strings.Contains(out, "no cwd given") || !strings.Contains(out, "\nfix: "+tc.tool+" with cwd set") {
			t.Errorf("%s without cwd: want refused with a fix: line, got bad=%v:\n%s", tc.tool, bad, out)
		}
	}
	if out, bad := call(t, cs, "memory_remember", map[string]any{"cwd": "relative/dir", "content": "x"}); !bad || !strings.Contains(out, "absolute path") || !strings.Contains(out, "\nfix: ") {
		t.Errorf("relative cwd: %s", out)
	}
	if n := memoryCount(t); n != before {
		t.Fatalf("a refused call wrote: %d memories, was %d", n, before)
	}

	// place global on purpose needs no folder.
	out, bad = call(t, cs, "memory_remember", map[string]any{"place": "global", "place_reason": "about the person", "content": "Synthetic person prefers quartz-coloured terminals."})
	if bad {
		t.Fatal(out)
	}
	if u, err := f.App.DB.Resolve(remembered(t, out).ID); err != nil || u.Scope != "jcode@global" {
		t.Fatalf("global without cwd landed in %q (%v)", u.Scope, err)
	}
}

// TestMCPStoredWriteNeverAnswersAnError (5kn3n7 check 2): a scope the
// caller would not see afterwards is refused before anything is written
// (2026-11-28: folder:.../syncthing from lodgebook was stored, then the
// reply said no visible memory, and the agent stored it again).
func TestMCPStoredWriteNeverAnswersAnError(t *testing.T) {
	f, server, _, syncthing := callerFixture(t)
	cs := connect(t, f.App, server)
	before := memoryCount(t)
	for _, scope := range []string{"project:never-indexed", "folder:" + syncthing, "jcode@global:deadbeef"} {
		out, bad := call(t, cs, "memory_remember", map[string]any{"cwd": syncthing, "scope": scope, "content": "Synthetic note for " + scope})
		if !bad || !strings.Contains(out, "NOT STORED") || !strings.Contains(out, "\nfix: ") {
			t.Errorf("scope %s: want NOT STORED with a fix: line, got bad=%v:\n%s", scope, bad, out)
		}
		if strings.Contains(out, "no visible memory") {
			t.Errorf("scope %s answered no visible memory: %s", scope, out)
		}
	}
	if n := memoryCount(t); n != before {
		t.Fatalf("a refused write was stored: %d memories, was %d", n, before)
	}
	// Every write that is stored answers success: here, global, a literal
	// scope the caller sees.
	for _, args := range []map[string]any{
		{"cwd": syncthing, "content": "Synthetic here note about quartz."},
		{"cwd": syncthing, "place": "global", "content": "Synthetic person-wide quartz habit."},
		{"cwd": syncthing, "scope": "project:rc-82f3e8642441ebef", "content": "Synthetic literal project quartz note."},
	} {
		n := memoryCount(t)
		out, bad := call(t, cs, "memory_remember", args)
		if bad {
			t.Fatalf("%v: %s", args, out)
		}
		if memoryCount(t) != n+1 {
			t.Fatalf("%v: success reply, but nothing stored", args)
		}
		if _, err := f.App.DB.Resolve(remembered(t, out).ID); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
}

// TestMCPRememberSaysWhereItLanded (5kn3n7 check 3): the reply names the
// place in words, then the scope.
func TestMCPRememberSaysWhereItLanded(t *testing.T) {
	f, server, _, syncthing := callerFixture(t)
	cs := connect(t, f.App, server)
	content := "Synthetic upstream repros run from tmp with quartz."
	out, bad := call(t, cs, "memory_remember", map[string]any{"cwd": syncthing, "content": content})
	if bad {
		t.Fatal(out)
	}
	if got, want := remembered(t, out).Stored, "stored in syncthing (project:rc-82f3e8642441ebef)"; got != want {
		t.Fatalf("stored = %q, want %q", got, want)
	}
	out, bad = call(t, cs, "memory_remember", map[string]any{"cwd": syncthing, "content": content})
	if bad {
		t.Fatal(out)
	}
	if got, want := remembered(t, out).Stored, "reinforced in syncthing (project:rc-82f3e8642441ebef)"; got != want {
		t.Fatalf("same fact again: stored = %q, want %q", got, want)
	}
	out, bad = call(t, cs, "memory_remember", map[string]any{"place": "global", "content": "Synthetic person-wide quartz preference."})
	if bad {
		t.Fatal(out)
	}
	if got, want := remembered(t, out).Stored, "stored in global, across your projects (jcode@global)"; got != want {
		t.Fatalf("global: stored = %q, want %q", got, want)
	}
	if strings.Contains(out, ".jcode") || strings.Contains(out, "lodgebook") {
		t.Fatalf("a reply without cwd names a here (the jcode home or the server's folder):\n%s", out)
	}
}

// TestMCPCallerCannotLeaveTheClient (5kn3n7): the jcode home keeps the
// client boundary. A server whose instance lives in a client (Brovs/.jcode)
// refuses a cwd outside that client, so naming a folder never reaches
// another client's or the personal memories; a cwd inside it works.
func TestMCPCallerCannotLeaveTheClient(t *testing.T) {
	f := scopetest.New(t)
	home := filepath.Join(f.Root, "client", ".jcode")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	server := f.App.Bound(home, filepath.Join(f.Root, "client"))
	if server.Err != nil || server.Client != "acme" {
		t.Fatalf("server binding: %+v", server)
	}
	cs := connect(t, f.App, server)
	for tool, args := range map[string]map[string]any{
		"memory_search":   {"cwd": f.Cwd, "query": scopetest.Query},
		"memory_remember": {"cwd": f.Cwd, "content": "Synthetic note outside the client."},
	} {
		out, bad := call(t, cs, tool, args)
		if !bad || !strings.Contains(out, "serves only client acme") || !strings.Contains(out, "\nfix: ") {
			t.Fatalf("%s from outside the client: want refused, got bad=%v:\n%s", tool, bad, out)
		}
		f.Clean(t, "client", out)
	}
	out, bad := call(t, cs, "memory_search", map[string]any{"cwd": f.ClientCwd, "query": scopetest.Query, "limit": 30})
	if bad {
		t.Fatal(out)
	}
	f.Clean(t, "client", out)
	if !strings.Contains(out, "Matrix(Client)") {
		t.Fatalf("client caller lost the client's memories:\n%s", out)
	}
}
