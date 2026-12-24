package msg

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
)

// b0d3n7 S1 (finch, cdna1t): a run whose HUG_USER is not used as its name is
// told why when it sends, not only "has no name".
func TestUnusedHugUserSaysWhy(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	holder := w.pig(w.repoA)
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "fox", Harness: agents.Pig, ID: holder.id, Folder: w.repoA, PID: holder.ext, Transcript: holder.file, At: time.Now().Add(-time.Hour)}))
	w.userRun(holder, "")
	for name, c := range map[string]struct{ user, want string }{
		"live jcode name": {"alice", "live jcode session " + w.sessions["alice"]},
		"address word":    {"coordinator", "part of an address"},
		"bad shape":       {"a", "is not a name"},
		"recorded holder": {"fox", "live PiG session " + holder.id},
		"a model's name":  {"claude", "model's name"},
		"the app's name":  {"pig", "app's name"},
	} {
		p := w.pig(w.repoA)
		w.userRun(p, c.user)
		r, code, out := p.cli("send", "bob", "hello")
		if code != 0 || str(r, "from", "name") == c.user || !strings.Contains(out, "HUG_USER="+c.user) || !strings.Contains(out, c.want) {
			t.Errorf("%s: want it named by hug, the reply saying why HUG_USER=%s was not used (%q), exit %d:\n%s", name, c.user, c.want, code, out)
		}
	}
}

// V4 (finch): a HUG_USER that is a person on the run's board is not the run's
// name, and the run is told it is a person.
func TestHugUserOfAPersonIsToldSo(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	git(t, w.repoA, "checkout", "-q", "-b", "hug/tasks")
	must(t, os.WriteFile(filepath.Join(w.repoA, "hug.toml"), []byte("[people.jhf]\nname = \"J\"\n"), 0o644))
	git(t, w.repoA, "add", "hug.toml")
	git(t, w.repoA, "commit", "-q", "-m", "people")
	git(t, w.repoA, "checkout", "-q", "main")
	p := w.pig(w.repoA)
	w.userRun(p, "jhf")
	r, code, out := p.cli("send", "bob", "from a person's name")
	if code != 0 || str(r, "from", "name") == "jhf" || !strings.Contains(out, "a person on this board") {
		t.Errorf("HUG_USER=jhf (a person): want it named by hug and told why, exit %d:\n%s", code, out)
	}
}

// S2: the fix line of the two-runs refusal runs as printed: one command, no
// placeholder.
func TestTwoRunsFixLineRuns(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	mine, theirs := w.pig(w.repoA), w.pig(w.repoC)
	w.userRun(mine, "wren")
	w.userRun(theirs, "wren")
	r, code, out := w.cli(w.sessions["alice"], "send", "wren", "x")
	if code == 0 {
		t.Fatalf("sent to a name two runs hold:\n%s", out)
	}
	fix := str(r, "fix")
	if !regexp.MustCompile(`^hug msg [a-z]+$`).MatchString(fix) {
		t.Fatalf("fix line %q is not one runnable command (no placeholder, no prose):\n%s", fix, out)
	}
	if _, c, o := w.cli(w.sessions["alice"], strings.Fields(fix)[2:]...); c != 0 {
		t.Errorf("the fix %q fails, exit %d:\n%s", fix, c, o)
	}
}

// V6 (finch): two HUG_USER runs of a name do not block a live recorded holder:
// the holder is reached, never "two runs".
func TestTwoRunsDoNotBlockALiveRecordedHolder(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	holder := w.pig(w.repoA)
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "fox", Harness: agents.Pig, ID: holder.id, Folder: w.repoA, PID: holder.ext, Transcript: holder.file, At: time.Now().Add(-time.Hour)}))
	w.userRun(holder, "")
	a, b := w.pig(w.repoA), w.pig(w.repoC)
	w.userRun(a, "fox")
	w.userRun(b, "fox")
	r, code, out := w.cli(w.sessions["alice"], "send", "fox", "for the holder")
	if code != 0 || str(r, "to", "session") != holder.id {
		t.Errorf("alice -> fox did not reach the recorded holder %s, exit %d:\n%s", holder.id, code, out)
	}
}

// N15 (finch): the route PiG agents send by. A pig run found through its
// process ancestry by hug mcp (msg_send called from codemode) is named by its
// HUG_USER; with HUG_USER = a live jcode session's name it has no name.
func TestMCPCallerOfAHugUserRun(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p, q := w.pig(w.repoA), w.pig(w.repoA)
	w.userRun(p, "hugr")
	w.userRun(q, "alice")
	m := w.mcpUnderPig(p.pid)
	args := map[string]any{"cwd": w.repoA, "to": "bob", "text": "over mcp"}
	r, isErr, out := p.mcp(m, "msg_send", args)
	if isErr || str(r, "from", "name") != "hugr" {
		t.Errorf("msg_send of the HUG_USER=hugr run: from %q, error %v:\n%s", str(r, "from", "name"), isErr, out)
	}
	m2 := w.mcpUnderPig(q.pid)
	r, isErr, out = q.mcp(m2, "msg_send", args)
	if str(r, "from", "name") == "alice" {
		t.Errorf("msg_send of the HUG_USER=alice run sent as alice, a live jcode session:\n%s", out)
	}
	if isErr || !strings.Contains(out, "HUG_USER=alice") {
		t.Errorf("msg_send of the unnamed run: want it sent under hug's name, the reply naming HUG_USER=alice, error %v:\n%s", isErr, out)
	}
}
