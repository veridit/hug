package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// 03jf9f S1: a run's folder is the cwd in its session file's first line
// before the record's Cwd, as hug msg who has it.
func TestOwnerLivenessRunFolderFromSessionFile(t *testing.T) {
	repo := t.TempDir()
	jh := t.TempDir()
	sessions := filepath.Join(jh, "sessions")
	os.MkdirAll(sessions, 0o700)
	wd, _ := json.Marshal(repo)
	file := "session_macaque_1795000000000_aaaa"
	body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"macaque","status":"Active","last_pid":1}`
	if err := os.WriteFile(filepath.Join(sessions, file+".json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	pig := t.TempDir()
	hdr, _ := json.Marshal(map[string]string{"type": "session", "id": "01a", "cwd": repo})
	sf := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(sf, append(hdr, '\n'), 0o600)
	reg := func(pid int, name, cwd, sessionFile string) {
		if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: pid, Session: "01a", Name: name, Cwd: cwd, SessionFile: sessionFile, Started: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	reg(os.Getpid(), "finch", "/elsewhere", sf) // the file says this repository
	reg(os.Getppid(), "wren", repo, "")         // no file: the record's cwd
	l := OwnerLiveness(jh, "", []string{repo}, []string{pig}, time.Now())
	for _, n := range []string{"finch", "wren"} {
		if gone, known := l.Gone(n, time.Now()); gone || !known {
			t.Errorf("%s: gone=%v known=%v", n, gone, known)
		}
	}
}

// 03jf9f round 2 (tm3f64): which runs count. A run counts when its session
// file's header folder or its record folder is in this repository; a header
// that is not {type: session}, a run with no folder at all, and a header
// with no cwd over a record elsewhere do not.
func TestOwnerLivenessWhichRunsCount(t *testing.T) {
	repo, other := t.TempDir(), t.TempDir()
	jh := t.TempDir()
	os.MkdirAll(filepath.Join(jh, "sessions"), 0o700)
	wd, _ := json.Marshal(repo)
	file := "session_macaque_1795000000000_aaaa"
	body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"macaque","status":"Active","last_pid":1}`
	if err := os.WriteFile(filepath.Join(jh, "sessions", file+".json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	hdr := func(m map[string]string) string {
		b, _ := json.Marshal(m)
		f := filepath.Join(t.TempDir(), "s.jsonl")
		os.WriteFile(f, append(b, '\n'), 0o600)
		return f
	}
	cases := []struct {
		name, cwd, sf string
		counts        bool
	}{
		{"resumed", repo, hdr(map[string]string{"type": "session", "id": "1", "cwd": other}), true},
		{"moved", other, hdr(map[string]string{"type": "session", "id": "2", "cwd": repo}), true},
		{"nocwdhdr", other, hdr(map[string]string{"type": "session", "id": "3"}), false},
		{"nonsession", other, hdr(map[string]string{"type": "message", "cwd": repo}), false},
		{"nofolder", "", "", false},
		{"nofile", repo, "", true},
	}
	for _, c := range cases {
		d := t.TempDir()
		if _, err := piginbox.RegisterRun(d, piginbox.Presence{PID: os.Getpid(), Session: c.name, Name: c.name, Cwd: c.cwd, SessionFile: c.sf, Started: time.Now()}); err != nil {
			t.Fatal(err)
		}
		l := OwnerLiveness(jh, "", []string{repo}, []string{d}, time.Now())
		if gone, known := l.Gone(c.name, time.Now()); known != c.counts || gone {
			t.Errorf("%s: counts=%v, got gone=%v known=%v", c.name, c.counts, gone, known)
		}
	}
}

// 03jf9f S5 (tm3f64, finch G): a run's session list includes the jcode
// instances HOME's .zshrc names, not only JCODE_HOME.
func TestOwnerLivenessReadsOtherJcodeInstances(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	wd, _ := json.Marshal(repo)
	mk := func(jh, name string) {
		os.MkdirAll(filepath.Join(jh, "sessions"), 0o700)
		file := "session_" + name + "_1795000000000_aaaa"
		body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"` + name + `","status":"Active","last_pid":1}`
		if err := os.WriteFile(filepath.Join(jh, "sessions", file+".json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jh := filepath.Join(home, ".jcode")
	mk(jh, "macaque")
	second := filepath.Join(home, "inst2")
	mk(filepath.Join(second, ".jcode"), "kestrel")
	os.WriteFile(filepath.Join(home, ".zshrc"), []byte("typeset -gA JCODE_INSTANCES=(\n  inst2 "+second+"\n)\n"), 0o600)
	l := OwnerLiveness(jh, home, []string{repo}, nil, time.Now())
	if gone, known := l.Gone("kestrel", time.Now()); gone || !known {
		t.Errorf("kestrel of the second instance: gone=%v known=%v", gone, known)
	}
	if l := OwnerLiveness(jh, "", []string{repo}, nil, time.Now()); l != nil {
		if _, known := l.Gone("kestrel", time.Now()); known {
			t.Errorf("without home the second instance is not read: known=%v", known)
		}
	}
}

// ztqsn7: no jcode session in the repository, one live pig run: the list is
// known (the run is the source); with no run at all it stays nil.
func TestOwnerLivenessPigOnly(t *testing.T) {
	repo := t.TempDir()
	jh := t.TempDir()
	pig := t.TempDir()
	if l := OwnerLiveness(jh, "", []string{repo}, []string{pig}, time.Now()); l != nil {
		t.Fatalf("no jcode session and no run: %+v", l)
	}
	if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: os.Getpid(), Session: "01a", Name: "finch", Cwd: repo, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	l := OwnerLiveness(jh, "", []string{repo}, []string{pig}, time.Now())
	if gone, known := l.Gone("finch", time.Now()); gone || !known {
		t.Errorf("finch: gone=%v known=%v", gone, known)
	}
	if _, known := l.Gone("heron", time.Now()); known {
		t.Error("heron is known")
	}
	if !l.Known() {
		t.Error("list not known")
	}
}
