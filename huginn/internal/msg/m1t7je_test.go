package msg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// m1t7je: the body of hug msg send / reply is read from stdin ("-") or a file
// (--file PATH) as bytes, so a shell never changes backticks, $( ) or quotes.
const m1t7jeBody = "a `backtick` $(cmd) \"double\" 'single' $HOME\n\n\tindented \\n kept\nlast line"

// cliIn is w.cli with stdin set.
func (w *world) cliIn(sid, stdin string, args ...string) (map[string]any, int, string) {
	w.t.Helper()
	w.call(sid, "bash", map[string]any{"command": "cd " + w.folder[sid] + " && hug msg", "intent": "msg"})
	defer w.answerAll(sid)
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	e := w.env(w.folder[sid])
	e.In = strings.NewReader(stdin)
	return w.run(e, args...)
}

func TestSendAndReplyReadTheBodyFromStdinOrAFile(t *testing.T) {
	w := newWorld(t)
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	file := filepath.Join(t.TempDir(), "body.txt")
	if err := os.WriteFile(file, []byte(m1t7jeBody), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func() (map[string]any, int, string){
		"stdin": func() (map[string]any, int, string) { return w.cliIn(alice, m1t7jeBody, "send", "bob", "-") },
		"file":  func() (map[string]any, int, string) { return w.cliIn(alice, "", "send", "bob", "--file", file) },
	} {
		if _, code, out := run(); code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, out)
		}
		r, _, out := w.cli(bob, "inbox")
		ms := list(r, "messages")
		if len(ms) != 1 || str(ms[0], "text") != m1t7jeBody {
			t.Fatalf("%s: want the body byte for byte, got:\n%s", name, out)
		}
		// reply by stdin back
		if _, code, out := w.cliIn(bob, m1t7jeBody, "reply", str(ms[0], "id"), "-"); code != 0 {
			t.Fatalf("%s reply: exit %d\n%s", name, code, out)
		}
		r, _, out = w.cli(alice, "inbox")
		if rs := list(r, "messages"); len(rs) != 1 || str(rs[0], "text") != m1t7jeBody {
			t.Fatalf("%s reply: want the body byte for byte, got:\n%s", name, out)
		}
		w.cli(bob, "read", str(ms[0], "id"))
		w.cli(alice, "read", str(list(r, "messages")[0], "id"))
	}
}

func TestSendDashWithNothingOnStdinIsRefusedWithAFix(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	for _, c := range [][]string{{"send", "bob", "-"}, {"send", "bob", "--file", filepath.Join(t.TempDir(), "gone.txt")}, {"send", "bob", "x", "--file", "f"}} {
		_, code, out := w.cliIn(alice, "", c...)
		if code == 0 || !strings.Contains(out, "fix:") && !strings.Contains(out, `"fix"`) {
			t.Errorf("%v: exit %d, want a refusal with a fix:\n%s", c, code, out)
		}
	}
	if r, _, _ := w.cli(w.sessions["bob"], "inbox"); len(list(r, "messages")) != 0 {
		t.Errorf("a refused send was delivered: %v", r)
	}
}

func TestHelpShowsTheStdinForm(t *testing.T) {
	for _, want := range []string{"hug msg send TO - < FILE", "--file PATH", "hug msg reply ID -"} {
		if !strings.Contains(Help, want) {
			t.Errorf("hug msg help lacks %q", want)
		}
	}
}

// A wake's text is free text too: '-' and --file work with --at, and the
// text arrives byte for byte when the wake fires.
func TestWakeTextComesFromStdinOrAFileToo(t *testing.T) {
	file := filepath.Join(t.TempDir(), "wake.txt")
	if err := os.WriteFile(file, []byte(m1t7jeBody), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, send := range map[string]func(w *world) (map[string]any, int, string){
		"stdin": func(w *world) (map[string]any, int, string) {
			return w.cliIn(w.sessions["alice"], m1t7jeBody, "send", "alfred", "-", "--at", "+2h")
		},
		"file": func(w *world) (map[string]any, int, string) {
			return w.cliIn(w.sessions["alice"], "", "send", "alfred", "--file", file, "--at", "+2h")
		},
	} {
		w := newWorld(t)
		w.jcodeDaemon()
		if _, code, out := send(w); code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, out)
		}
		w.pastDue(2*time.Hour + time.Minute)
		w.env(w.repoA).FireDue()
		r, _, out := w.cli(w.sessions["alfred"], "inbox")
		if ms := list(r, "messages"); len(ms) != 1 || str(ms[0], "text") != m1t7jeBody {
			t.Errorf("%s: the fired wake lacks the body byte for byte:\n%s", name, out)
		}
	}
}
