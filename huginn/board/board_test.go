package board_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/board"
	"github.com/veridit/hug/huginn/piginbox"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

const doing = `---
id: "abc123"
title: "Board nudges"
state: "doing"
assignee: ["guppy"]
branch: "main"
---

## Goal
G

## Acceptance
- [x] one
- [ ] two

## History
- 2026-11-17T13:30 answered waiting: "jhf: which colour?" -> "green", by jhf, for guppy (doing/waiting -> doing/active)
`

func TestOpenReadsBoardWithoutWriting(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	if _, err := board.Open(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if s, _ := board.Open(context.Background(), repo); s != nil {
		t.Fatal("no board: want nil snapshot")
	}
	if _, err := os.Stat(filepath.Join(repo, ".hug")); !os.IsNotExist(err) {
		t.Fatalf("Open created the board folder: %v", err)
	}
	git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.board-nudges.md"), []byte(doing), 0o644)
	git(t, filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(t, filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	sub := filepath.Join(repo, "src")
	os.MkdirAll(sub, 0o755)
	s, err := board.Open(context.Background(), sub)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	if len(s.Tasks) != 1 || s.Tasks[0].ID != "abc123" || s.Tasks[0].State != "doing" || s.Tasks[0].Checks != 2 || s.Tasks[0].Open != 1 || s.Tasks[0].Branch != "main" {
		t.Fatalf("%+v", s.Tasks)
	}
	// 3jtfw9 check 3 (board half): the cue gets the unread answer.
	if a := s.Tasks[0].Answer; a == nil || a.For != "guppy" || a.By != "jhf" || a.Text != "green" || a.Question != "jhf: which colour?" {
		t.Fatalf("answer: %+v", a)
	}
	if s.Place.Branch != "main" || s.Place.Linked {
		t.Fatalf("%+v", s.Place)
	}
	if fs, err := s.Findings(); err != nil {
		t.Fatal(err)
	} else {
		for _, f := range fs {
			if f.Fix == "" || f.TaskID != "abc123" {
				t.Fatalf("finding without fix or task: %+v", f)
			}
		}
	}
	out, _ := exec.Command("git", "-C", filepath.Join(repo, ".hug/tasks"), "status", "--porcelain").Output()
	if len(out) != 0 {
		t.Fatalf("board changed: %s", out)
	}
}

func TestFilesSnapshot(t *testing.T) {
	f := board.NewFiles()
	f.Set("a.abc123.board-nudges.md", []byte(doing))
	f.Set("notes.txt", []byte("x"))
	if s := f.Snapshot(); len(s.Tasks) != 1 || s.Tasks[0].Assignee[0] != "guppy" {
		t.Fatalf("%+v", s.Tasks)
	}
	f.Delete("a.abc123.board-nudges.md")
	if s := f.Snapshot(); len(s.Tasks) != 0 {
		t.Fatalf("%+v", s.Tasks)
	}
}

const reflected = `---
id: "def456"
title: "Reflected"
state: "done"
---

## Goal
G

## Acceptance
- [x] one

## Notes
Reflection (open, 2026-11-14, guppy): the AGENTS.md line "Track all work" left a gap.
Reflection (dismissed, 2026-11-14, guppy): nothing to change.
Reflection (open, 2026-11-17): "hug task next" named a task in review.
`

// rk5q7r: the board lists open reflections with their dates, through the
// cache (Open) and from files (replays), as hug task reflections does.
func TestOpenReflections(t *testing.T) {
	want := []board.Reflection{{TaskID: "def456", Date: "2026-11-14"}, {TaskID: "def456", Date: "2026-11-17"}}
	f := board.NewFiles()
	f.Set("d/def456.md", []byte(reflected))
	f.Set("a/abc123.md", []byte(doing))
	if rs, err := f.Snapshot().OpenReflections(); err != nil || !reflect.DeepEqual(rs, want) {
		t.Fatalf("files: %+v %v", rs, err)
	}
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	os.WriteFile(filepath.Join(repo, ".hug/tasks/def456.md"), []byte(reflected), 0o644)
	os.WriteFile(filepath.Join(repo, ".hug/tasks/abc123.md"), []byte(doing), 0o644)
	git(t, filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(t, filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	for i := 0; i < 2; i++ { // the second Open reads the cache
		s, err := board.Open(context.Background(), repo)
		if err != nil || s == nil {
			t.Fatalf("open: %v %v", s, err)
		}
		rs, err := s.OpenReflections()
		s.Close()
		if err != nil || !reflect.DeepEqual(rs, want) {
			t.Fatalf("open %d: %+v %v", i, rs, err)
		}
	}
}

// 03jf9f: the recall hook decides who is gone by the same session list as
// lint: a live pig run in this repository makes its name live even when a
// closed jcode session of that name is on disk.
func TestOwnersCountsLivePigRuns(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.board-nudges.md"), []byte(doing), 0o644)
	git(t, filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(t, filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	s, err := board.Open(context.Background(), repo)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	jh := t.TempDir()
	sessions := filepath.Join(jh, "sessions")
	os.MkdirAll(sessions, 0o700)
	wd, _ := json.Marshal(repo)
	write := func(name, status string, ago time.Duration) {
		file := "session_" + name + "_1794905151412_33a1"
		body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"` + name + `","status":"` + status + `","last_pid":1}`
		p := filepath.Join(sessions, file+".json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		os.Chtimes(p, at, at)
	}
	write("macaque", "Active", time.Minute)
	write("finch", "Closed", 6*time.Hour)
	pig := t.TempDir()
	if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: os.Getpid(), Session: "01a285fa", Name: "finch", Cwd: repo, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if gone, known := s.Owners(jh, "", nil)("finch", now); !gone || !known {
		t.Fatalf("control: without the run a closed finch is gone; got gone=%v known=%v", gone, known)
	}
	if gone, known := s.Owners(jh, "", []string{pig})("finch", now); gone || !known {
		t.Fatalf("finch runs as a pig run in this repository: gone=%v known=%v", gone, known)
	}
}
