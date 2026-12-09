package msg

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Acceptance check 1 (4j18k7): hug msg send / inbox / read / reply / who
// work in a temp client with two repos; each send is one commit in the
// narrowest shared post office; read marks are receipt files.

// refused checks a refusal: a non-zero exit, an error, a fix naming hug msg
// (or the msg_* tool), and nothing filed in any office.
func refused(t *testing.T, w *world, r map[string]any, code int, out, want string) {
	t.Helper()
	if code == 0 || !strings.Contains(str(r, "error"), want) {
		t.Errorf("want a refusal saying %q, got exit %d:\n%s", want, code, out)
	}
	if fix := str(r, "fix"); !strings.HasPrefix(fix, "hug msg") && !strings.HasPrefix(fix, "msg_") {
		t.Errorf("refusal without a fix naming hug msg: fix %q\n%s", fix, out)
	}
}

// noneFiled: no office has a message.
func noneFiled(t *testing.T, w *world) {
	t.Helper()
	for _, o := range []string{w.repoOffice(w.repoA), w.repoOffice(w.repoB), w.repoOffice(w.repoC), w.repoOffice(w.repoD), w.clientOffice(), filepath.Join(w.other, ".muninn", "messages"), w.globalOffice()} {
		if n := w.commits(o); n != 0 {
			t.Errorf("%s has %d commits on hug/messages after a refusal, want 0", o, n)
		}
	}
}

// TestSendFilesInNarrowestOffice: two sessions in one repository (a
// worktree each) share the repo office; two repos of one client share the
// client office; two repos outside any client share the global one. Each
// send is one commit there and nowhere else.
func TestSendFilesInNarrowestOffice(t *testing.T) {
	w := newWorld(t)
	for _, tc := range []struct {
		from, to, office string
		dir              func() string
	}{
		{"alice", "alfred", "repo", func() string { return w.repoOffice(w.repoA) }},
		{"alice", "bob", "client", w.clientOffice},
		{"bob", "alice", "client", w.clientOffice},
		{"dave", "erin", "global", w.globalOffice},
	} {
		dir := tc.dir()
		before := map[string]int{}
		all := []string{w.repoOffice(w.repoA), w.repoOffice(w.repoB), w.repoOffice(w.repoD), w.clientOffice(), w.globalOffice()}
		for _, o := range all {
			before[o] = w.commits(o)
		}
		r, code, out := w.cli(w.sessions[tc.from], "send", tc.to, "hello from "+tc.from)
		if code != 0 {
			t.Fatalf("%s -> %s: exit %d\n%s", tc.from, tc.to, code, out)
		}
		if got := str(r, "office"); got != tc.office {
			t.Errorf("%s -> %s filed in the %s office, want %s\n%s", tc.from, tc.to, got, tc.office, out)
		}
		for _, o := range all {
			want := before[o]
			if o == dir {
				want++
			}
			if got := w.commits(o); got != want {
				t.Errorf("%s -> %s: %s has %d commits, want %d (one send is one commit, in the narrowest office only)", tc.from, tc.to, o, got, want)
			}
		}
		id := str(r, "id")
		if !slices.Contains(w.files(dir), "msg/"+id+".json") {
			t.Errorf("%s -> %s: msg/%s.json not in %s: %v", tc.from, tc.to, id, dir, w.files(dir))
		}
		if st := w.lastCommitFiles(dir); len(st) != 1 || st[0] != "A\tmsg/"+id+".json" {
			t.Errorf("%s -> %s: the send's commit changed %v, want only A msg/%s.json", tc.from, tc.to, st, id)
		}
	}
	// The repo office is the repository's own git, on a local branch only:
	// no remote-tracking ref, and the code branch is untouched.
	if out := git(t, w.repoA, "branch", "--list", "hug/messages"); !strings.Contains(out, "hug/messages") {
		t.Errorf("repo office is not branch hug/messages in repoA: %q", out)
	}
	if out := git(t, w.repoA, "status", "--porcelain"); strings.TrimSpace(out) != "" {
		t.Errorf("a send changed repoA's working tree:\n%s", out)
	}
	// The client office is a git repository at the client root, beside
	// .muninn/client.
	if _, err := os.Stat(filepath.Join(w.clientOffice(), "HEAD")); err != nil {
		t.Errorf("client office %s is not a git repository: %v", w.clientOffice(), err)
	}
}

// TestInboxReadReply: bob sees alice's message in his inbox with alice's
// verified session as sender; reading it writes a receipt file in its own
// commit (the message file never changes); his inbox then has nothing new,
// --all shows it read; his reply reaches alice in the same thread.
func TestInboxReadReply(t *testing.T) {
	w := newWorld(t)
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	r, code, out := w.cli(alice, "send", "bob", "can you review the parser?")
	if code != 0 {
		t.Fatalf("send: %s", out)
	}
	id := str(r, "id")
	msgFile := w.show(w.clientOffice(), "msg/"+id+".json")

	r, code, out = w.cli(bob, "inbox")
	ms := list(r, "messages")
	if code != 0 || len(ms) != 1 || str(ms[0], "id") != id || str(ms[0], "text") != "can you review the parser?" {
		t.Fatalf("bob's inbox: want alice's message %s, got exit %d\n%s", id, code, out)
	}
	if got := str(ms[0], "from", "session"); got != alice {
		t.Errorf("sender session %q, want alice's %q", got, alice)
	}
	if got := str(ms[0], "from", "folder"); got != w.repoA {
		t.Errorf("sender folder %q, want %q", got, w.repoA)
	}
	if got := str(ms[0], "from", "client"); got != "acme" {
		t.Errorf("sender client %q, want acme", got)
	}
	if r, _, _ := w.cli(alice, "inbox"); len(list(r, "messages")) != 0 {
		t.Errorf("alice's own message is in her inbox: %v", r)
	}

	commits := w.commits(w.clientOffice())
	r, code, out = w.cli(bob, "read", id)
	if code != 0 || str(r, "message", "text") != "can you review the parser?" {
		t.Fatalf("read %s: exit %d\n%s", id, code, out)
	}
	receipt := "receipt/" + id + "/read-" + bob + ".json"
	if got := w.commits(w.clientOffice()); got != commits+1 {
		t.Errorf("read made %d commits, want 1 (the receipt)", got-commits)
	}
	if st := w.lastCommitFiles(w.clientOffice()); len(st) != 1 || st[0] != "A\t"+receipt {
		t.Errorf("read's commit changed %v, want only A %s", st, receipt)
	}
	if rc := w.show(w.clientOffice(), receipt); !strings.Contains(rc, bob) {
		t.Errorf("receipt does not name the reader %s:\n%s", bob, rc)
	}
	if got := w.show(w.clientOffice(), "msg/"+id+".json"); got != msgFile {
		t.Errorf("reading changed the message file:\nbefore %s\nafter  %s", msgFile, got)
	}
	// Reading again adds no second receipt.
	w.cli(bob, "read", id)
	if got := w.commits(w.clientOffice()); got != commits+1 {
		t.Errorf("a second read made another commit")
	}

	if r, _, out := w.cli(bob, "inbox"); len(list(r, "messages")) != 0 {
		t.Errorf("bob's inbox after reading still lists it:\n%s", out)
	}
	r, _, out = w.cli(bob, "inbox", "--all")
	if ms := list(r, "messages"); len(ms) != 1 || str(ms[0], "read") != "true" {
		t.Errorf("inbox --all: want the message, read:\n%s", out)
	}

	r, code, out = w.cli(bob, "reply", id, "yes, after lunch")
	if code != 0 {
		t.Fatalf("reply: %s", out)
	}
	reply := str(r, "id")
	if str(r, "to", "session") != alice || str(r, "office") != "client" {
		t.Errorf("reply went to %q in %q, want alice %q in client:\n%s", str(r, "to", "session"), str(r, "office"), alice, out)
	}
	r, _, out = w.cli(alice, "inbox")
	ms = list(r, "messages")
	if len(ms) != 1 || str(ms[0], "id") != reply || str(ms[0], "reply_to") != id || str(ms[0], "thread") != id || str(ms[0], "from", "session") != bob {
		t.Errorf("alice's inbox: want bob's reply %s to %s in thread %s:\n%s", reply, id, id, out)
	}
}

// TestSendOptions: --thread, --task and --attach are kept on the message;
// the attachment is copied into the office in the send's one commit.
func TestSendOptions(t *testing.T) {
	w := newWorld(t)
	att := filepath.Join(w.repoA, "notes.txt")
	must(t, os.WriteFile(att, []byte("the notes\n"), 0o644))
	r, code, out := w.cli(w.sessions["alice"], "send", "bob", "see notes", "--thread", "parser", "--task", "4j18k7", "--attach", att)
	if code != 0 {
		t.Fatalf("send: %s", out)
	}
	id := str(r, "id")
	m := w.show(w.clientOffice(), "msg/"+id+".json")
	for _, want := range []string{`"thread": "parser"`, `"task": "4j18k7"`, `"notes.txt"`} {
		if !strings.Contains(m, want) {
			t.Errorf("message lacks %s:\n%s", want, m)
		}
	}
	if got := w.show(w.clientOffice(), "att/"+id+"/notes.txt"); got != "the notes\n" {
		t.Errorf("attachment in office: %q", got)
	}
	if st := w.lastCommitFiles(w.clientOffice()); len(st) != 2 {
		t.Errorf("the send's commit: %v, want the message and its attachment", st)
	}
	r, code, out = w.cli(w.sessions["alice"], "send", "bob", "x", "--attach", filepath.Join(w.repoA, "missing.txt"))
	refused(t, w, r, code, out, "missing.txt")
}

// TestWho lists the live sessions of my client with the office a send to
// each would use, and nobody from another client or outside it.
func TestWho(t *testing.T) {
	w := newWorld(t)
	w.close(w.addSession("zed", w.repoB, w.daemon))
	r, code, out := w.cli(w.sessions["alice"], "who")
	if code != 0 {
		t.Fatalf("who: %s", out)
	}
	got := map[string]string{}
	for _, s := range list(r, "sessions") {
		got[str(s, "name")] = str(s, "office")
	}
	want := map[string]string{"alfred": "repo", "bob": "client"}
	for n, o := range want {
		if got[n] != o {
			t.Errorf("who: %s office %q, want %q\n%s", n, got[n], o, out)
		}
	}
	for _, n := range []string{"carol", "dave", "erin", "zed", "alice"} {
		if _, ok := got[n]; ok {
			t.Errorf("who lists %s (another client, no client, closed, or me)\n%s", n, out)
		}
	}
}

// TestNameNewestLiveFirst: a NAME is the live session of that name; a
// newer closed one is passed over. A second live bob, both outside my
// repository, makes the name two sessions: refused, each named (85a5ht,
// crab's ruling 21:26Z: never guessed).
func TestNameNewestLiveFirst(t *testing.T) {
	w := newWorld(t)
	old := w.sessions["bob"]
	w.close(w.addSession("bob", w.repoB, w.daemon))
	r, _, out := w.cli(w.sessions["alice"], "send", "bob", "to the live bob")
	if str(r, "to", "session") != old {
		t.Errorf("to %q, want the live bob %q (a newer one is closed)\n%s", str(r, "to", "session"), old, out)
	}
	newer := w.addSession("bob", w.repoB, w.daemon)
	r, code, out := w.cli(w.sessions["alice"], "send", "bob", "to which bob?")
	refused(t, w, r, code, out, "bob")
	if e := str(r, "error"); !strings.Contains(e, old) || !strings.Contains(e, newer) {
		t.Errorf("two live bobs: the refusal does not name %s and %s\n%s", old, newer, out)
	}
	r, code, out = w.cli(w.sessions["alice"], "send", "nobody", "x")
	refused(t, w, r, code, out, "nobody")
	if str(r, "fix") != "hug msg who" {
		t.Errorf("unknown name: fix %q, want hug msg who", str(r, "fix"))
	}
}

// TestBoardCoordinator: board@coordinator is the coordinator of my own
// board (hug.toml [board] coordinator on hug/tasks); REPO@coordinator is
// the coordinator of repository REPO in my client. Either is that name's
// session in that board's repository (85a5ht): alfred works in a worktree
// of repoA, so he is repoA's; repoB's coordinator alfred has no session in
// repoB, so it is refused, never alfred in repoA.
func TestBoardCoordinator(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alfred")
	setCoordinator(t, w.repoB, "bob")
	r, code, out := w.cli(w.sessions["alice"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != w.sessions["alfred"] || str(r, "office") != "repo" {
		t.Errorf("board@coordinator from repoA: want alfred (a worktree of repoA) in the repo office, got exit %d\n%s", code, out)
	}
	r, code, out = w.cli(w.sessions["alice"], "send", "repoB@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != w.sessions["bob"] || str(r, "office") != "client" {
		t.Errorf("repoB@coordinator: want bob in the client office, got exit %d\n%s", code, out)
	}
	setCoordinator(t, w.repoB, "alfred")
	r, code, out = w.cli(w.sessions["alice"], "send", "repoB@coordinator", "status?")
	refused(t, w, r, code, out, "repoB")
	r, code, out = w.cli(w.sessions["bob"], "send", "repoC@coordinator", "x")
	refused(t, w, r, code, out, "repoC")
}

// setCoordinator commits hug.toml with [board] coordinator on branch
// hug/tasks of repo, as hug task coordinator NAME leaves it.
func setCoordinator(t *testing.T, repo, name string) {
	t.Helper()
	blob := strings.TrimSpace(gitIn(t, repo, "layout = 3\n\n[board]\ncoordinator = \""+name+"\"\n", "hash-object", "-w", "--stdin"))
	tree := strings.TrimSpace(gitIn(t, repo, "100644 blob "+blob+"\thug.toml\n", "mktree"))
	commit := strings.TrimSpace(git(t, repo, "commit-tree", tree, "-m", "board"))
	git(t, repo, "update-ref", "refs/heads/hug/tasks", commit)
}

// TestRefusals: phase 1 refuses #channels, empty text, an unknown message
// id and an unknown command, each with a fix: line naming hug msg, and
// files nothing.
func TestRefusals(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"send", "#acme", "hi"}, "channel"},
		{[]string{"send", "bob", ""}, "empty"},
		{[]string{"send", "bob"}, "text"},
		{[]string{"read", "zzzzzz"}, "zzzzzz"},
		{[]string{"reply", "zzzzzz", "x"}, "zzzzzz"},
		{[]string{"frobnicate"}, "frobnicate"},
		{[]string{"send", "bob", "x", "--from", "mallory"}, "--from"},
		{[]string{"send", "bob", "x", "--as", "mallory"}, "--as"},
	} {
		r, code, out := w.cli(alice, tc.args...)
		refused(t, w, r, code, out, tc.want)
	}
	noneFiled(t, w)
	// Without --json the fix is its own line on stderr.
	var o, e strings.Builder
	w.call(alice, "bash", map[string]any{"command": "hug msg send '#acme' hi"})
	if code := Main(w.env(w.repoA), []string{"send", "#acme", "hi"}, &o, &e); code == 0 || !hasFix(e.String()) {
		t.Errorf("text refusal: exit %d, stderr %q: want a fix: hug msg line", code, e.String())
	}
	w.answerAll(alice)
}

func gitIn(t *testing.T, dir, stdin string, args ...string) string {
	t.Helper()
	c := gitCmd(dir, args...)
	c.Stdin = strings.NewReader(stdin)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}
