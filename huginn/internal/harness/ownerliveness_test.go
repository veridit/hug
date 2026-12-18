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
