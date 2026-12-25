package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
)

// oldSession writes a jcode session of the name that was last written long ago
// (the one hug used for sheep on 2026-12-24) and returns its JCODE_HOME.
func oldSession(t *testing.T, repo, name string) string {
	t.Helper()
	jh := t.TempDir()
	os.MkdirAll(filepath.Join(jh, "sessions"), 0o700)
	wd, _ := json.Marshal(repo)
	file := "session_" + name + "_1795000000000_aaaa"
	f := filepath.Join(jh, "sessions", file+".json")
	body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"` + name + `","status":"Closed","last_pid":1}`
	if err := os.WriteFile(f, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-20 * 24 * time.Hour)
	os.Chtimes(f, old, old)
	return jh
}

func doingTask(assignee string) []task.Task {
	return []task.Task{{ID: "fr2205", State: "doing", Assignee: []string{assignee}}}
}

// 7q13bz check 1: a name with an old gone session and a live PiG session
// that took its name after it started (live/NAME, "" in hug/runs) is live:
// no handover, no stale-owner finding.
func TestOldSessionDoesNotBeatLiveNamedPigRun(t *testing.T) {
	repo := t.TempDir()
	jh := oldSession(t, repo, "sheep")
	pig := t.TempDir()
	p := piginbox.Presence{PID: os.Getpid(), Session: "s1", Name: "", Cwd: repo, Started: time.Now()}
	if _, err := piginbox.RegisterRun(pig, p); err != nil {
		t.Fatal(err)
	}
	p.Dir = pig
	if err := piginbox.Name(p, "", "sheep"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	l := OwnerLiveness(jh, "", []string{repo}, []string{pig}, now)
	if gone, known := l.Gone("sheep", now); gone || !known {
		t.Fatalf("sheep: gone=%v known=%v, want live", gone, known)
	}
	if hs := task.PlanHandover(l, doingTask("sheep"), "crab", now, task.Person{Short: "crab"}); len(hs) != 0 {
		t.Errorf("handed over: %+v", hs)
	}
	if fs := task.OwnerFindings(l, doingTask("sheep"), now); len(fs) != 0 {
		t.Errorf("stale-owner findings: %+v", fs)
	}
}

// 7q13bz check 2: every session of the name is gone: still handed over.
func TestGoneNameIsStillHandedOver(t *testing.T) {
	repo := t.TempDir()
	jh := oldSession(t, repo, "sheep")
	l := OwnerLiveness(jh, "", []string{repo}, nil, time.Now())
	now := time.Now()
	if gone, known := l.Gone("sheep", now); !gone || !known {
		t.Fatalf("sheep: gone=%v known=%v, want gone", gone, known)
	}
	hs := task.PlanHandover(l, doingTask("sheep"), "crab", now, task.Person{Short: "crab"})
	if len(hs) != 1 || hs[0].To != "crab" {
		t.Errorf("handover: %+v, want sheep's task to crab", hs)
	}
}

func teamData(t *testing.T, name, board string, pid int) string {
	t.Helper()
	d := t.TempDir()
	live := filepath.Join(d, "team", "live")
	os.MkdirAll(live, 0o755)
	b, _ := json.Marshal(map[string]any{"pid": pid, "role": "engineer", "board": board, "started": time.Now().UTC().Format(time.RFC3339)})
	if err := os.WriteFile(filepath.Join(live, name+".json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

// 7q13bz check 3: a member with a live file in DATA/team/live and a running
// pid is live, with an old gone session of its name, and with no PiG run
// registered yet (a fresh session just started). A dead pid, and a file of
// another board, count for nothing.
func TestTeamLiveFileCountsAsLive(t *testing.T) {
	repo := t.TempDir()
	jh := oldSession(t, repo, "sheep")
	now := time.Now()
	board := "/board/.git"
	cases := []struct {
		name  string
		data  string
		board string
		live  bool
	}{
		{"running", teamData(t, "sheep", board, os.Getpid()), board, true},
		{"deadpid", teamData(t, "sheep", board, 2147483646), board, false},
		{"otherboard", teamData(t, "sheep", "/other/.git", os.Getpid()), board, false},
	}
	for _, c := range cases {
		if c.name == "deadpid" && PIDRunning(2147483646) {
			continue // a system where hug cannot tell (Windows): every pid counts as running
		}
		l := OwnerLiveness(jh, "", []string{repo}, nil, now)
		l = AddTeamLive(l, c.data, c.board, now)
		gone, known := l.Gone("sheep", now)
		if c.live && (gone || !known) {
			t.Errorf("%s: gone=%v known=%v, want live", c.name, gone, known)
		}
		if !c.live && !gone {
			t.Errorf("%s: gone=%v, want gone", c.name, gone)
		}
		if fs := task.OwnerFindings(l, doingTask("sheep"), now); c.live && len(fs) != 0 {
			t.Errorf("%s: stale-owner findings %+v", c.name, fs)
		}
	}
}

// a4zj2d: a live file of the new form (NAME.HASH.json, the name in the JSON)
// counts as the member's, beside the old NAME.json.
func TestTeamLiveReadsTheNewFileName(t *testing.T) {
	dir := t.TempDir()
	board := "/board/.git"
	ld := filepath.Join(dir, "team", "live")
	os.MkdirAll(ld, 0o755)
	b, _ := json.Marshal(map[string]any{"name": "fox", "pid": os.Getpid(), "role": "engineer", "board": board})
	os.WriteFile(filepath.Join(ld, "fox.1a2b3c4d.json"), b, 0o644)
	got := TeamLive(dir, board)
	if len(got) != 1 || got[0].Name != "fox" {
		t.Fatalf("TeamLive = %+v; want fox", got)
	}
}
