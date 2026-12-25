package run

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/board"
	huginn "github.com/veridit/hug/huginn/run"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/harness"
	"github.com/veridit/hug/muninn/internal/recall"
	"github.com/veridit/hug/muninn/internal/store"
)

// A person's answer on the real board reaches the asker's recall cue
// (3jtfw9 check 3): board.Open reads it from History, BoardTask carries it,
// BoardCue says it to guppy and to no one else.
func TestBoardAnswerReachesAsker(t *testing.T) {
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	md := "---\nid: \"abc123\"\ntitle: \"Board nudges\"\nstate: \"doing\"\nassignee: [\"guppy\"]\nbranch: \"main\"\n---\n\n## Goal\nG\n\n## Acceptance\n- [x] one\n- [ ] two\n\n## History\n" +
		"- 2026-11-17T13:30 answered waiting: \"which colour?\" -> \"green\", by jhf, for guppy (doing/waiting -> doing/active)\n"
	if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.board-nudges.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	s, err := board.Open(context.Background(), repo)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	in := recall.BoardInput{Tasks: boardTasks(s.Tasks)}
	for _, who := range []string{"guppy", "crab"} {
		db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		e := &recall.Engine{DB: db}
		in.Self = recall.BoardSelf{Name: who}
		c := in
		line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { return &c })
		want := "jhf answered your question on abc123: green (waiting: which colour?). hug task show abc123"
		if who == "guppy" && line != want {
			t.Fatalf("guppy: got %q, want %q", line, want)
		}
		if who == "crab" && strings.Contains(line, "answered") {
			t.Fatalf("crab got guppy's answer: %q", line)
		}
	}
}

// nudge_board = false in config.json turns board nudges off: the hook gets
// no board source, so BoardCue returns no line (qawmnb).
func TestNudgeBoardOff(t *testing.T) {
	for _, tc := range []struct {
		json string
		on   bool
	}{
		{`{}`, true},
		{`{"nudge_board": true}`, true},
		{`{"nudge_board": false}`, false},
	} {
		home := t.TempDir()
		t.Setenv("HUG_HOME", home)
		if err := os.MkdirAll(config.ConfigDir(), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(config.ConfigDir(), "config.json"), []byte(tc.json), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.BoardNudges() != tc.on {
			t.Fatalf("%s: BoardNudges() = %v", tc.json, cfg.BoardNudges())
		}
		bs := boardSource(context.Background(), cfg.BoardNudges(), t.TempDir(), "guppy", "", func(time.Time) harness.Activity { return harness.Activity{} })
		if (bs != nil) != tc.on {
			t.Fatalf("%s: board source present = %v", tc.json, bs != nil)
		}
	}
}

// bbxdd7 check 2: a request hug already delivered to the coordinator's
// session is not named again by the board cue; one not delivered still is.
func TestBoardCueSkipsDeliveredRequest(t *testing.T) {
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"todo\"\n---\n\n## Goal\nG\n\n## Acceptance\n- [ ] one\n\n" +
		"## Requests\n- 2026-11-18T12:00 request 1 by jhf:\n  make it per board\n- 2026-11-18T12:05 request 2 by jhf:\n  shorter title\n\n" +
		"## History\n- 2026-11-18T12:00 request 1 delivered to crab (session_crab_1_aa)\n- 2026-11-18T12:05 request 2 not delivered: no jcode session named crab on this machine\n"
	if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.tags.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	s, err := board.Open(context.Background(), repo)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	if ts := boardTasksFor(s.Tasks, "nautilus"); len(ts) != 1 || len(ts[0].Requests) != 2 {
		t.Fatalf("another session lost requests: %+v", ts)
	}
	in := recall.BoardInput{Tasks: boardTasksFor(s.Tasks, "crab"), Coordinator: "crab", Self: recall.BoardSelf{Name: "crab"}}
	db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	e := &recall.Engine{DB: db}
	var lines []string
	for i := 0; i < 3; i++ {
		line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c })
		lines = append(lines, line)
	}
	all := strings.Join(lines, "\n")
	if strings.Contains(all, "make it per board") || strings.Contains(all, "(request 1)") {
		t.Fatalf("the cue names request 1, already delivered to crab:\n%s", all)
	}
	if !strings.Contains(all, "shorter title") {
		t.Fatalf("the cue lost request 2, not delivered:\n%s", all)
	}
}

// 41hhgn check 11: an outcome hug already delivered to the coordinator's
// session (or that session acknowledged) is not said again by the board
// cue: it is in that session's transcript. One that could not be delivered
// is still said, once, as before.
func TestBoardCueSkipsDeliveredOutcome(t *testing.T) {
	for _, tc := range []struct {
		receipt string
		said    bool
	}{
		{"- 2026-11-18T01:00 outcome 1 delivered to crab (session_crab_1_aa)\n", false},
		{"- 2026-11-18T01:00 outcome 1 not delivered to crab: no jcode session named crab on this machine\n", true},
		{"", true},
	} {
		repo := t.TempDir()
		git := func(dir string, args ...string) {
			t.Helper()
			c := exec.Command("git", append([]string{"-C", dir}, args...)...)
			c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		git(repo, "init", "-q", "-b", "main")
		git(repo, "commit", "-q", "--allow-empty", "-m", "init")
		git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
		md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"doing\"\nassignee: [nautilus]\n---\n\n## Goal\nG\n\n## Acceptance\n- [ ] one\n- [ ] two\n\n" +
			"## History\n- 2026-11-18T00:50 answered asked (check 2), by jhf, for nautilus (doing/active):\n  > which rows?\n  the open ones\n" +
			"- 2026-11-18T00:59 nautilus read the answer: hug task note abc123 \"rows now list the open ones first\"\n" + tc.receipt
		if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.tags.md"), []byte(md), 0o644); err != nil {
			t.Fatal(err)
		}
		git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
		git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
		s, err := board.Open(context.Background(), repo)
		if err != nil || s == nil {
			t.Fatalf("open: %v %v", s, err)
		}
		in := recall.BoardInput{Tasks: boardTasksFor(s.Tasks, "crab"), Coordinator: "crab", Self: recall.BoardSelf{Name: "crab"}}
		s.Close()
		db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		e := &recall.Engine{DB: db}
		var lines []string
		for i := 0; i < 3; i++ {
			line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c })
			lines = append(lines, line)
		}
		db.Close()
		all := strings.Join(lines, "\n")
		if said := strings.Contains(all, "nautilus acted on jhf's answer on abc123"); said != tc.said {
			t.Fatalf("receipt %q: the cue said the outcome = %v, want %v:\n%s", tc.receipt, said, tc.said, all)
		}
	}
}

// 5yh7hr: a review hug already delivered to the reviewer's session (or
// that session acknowledged) is not said again by the board cue; one that
// could not be delivered still is, once.
func TestBoardCueSkipsDeliveredReview(t *testing.T) {
	for _, tc := range []struct {
		receipt string
		said    bool
	}{
		{"- 2026-11-27T10:00 review 1 delivered to crab (session_crab_1_aa)\n", false},
		{"- 2026-11-27T10:00 review 1 not delivered to crab: no jcode session named crab on this machine\n- 2026-11-27T10:05 review 1 acknowledged by crab\n", false},
		{"- 2026-11-27T10:00 review 1 not delivered to crab: no jcode session named crab on this machine\n", true},
	} {
		repo := t.TempDir()
		git := func(dir string, args ...string) {
			t.Helper()
			c := exec.Command("git", append([]string{"-C", dir}, args...)...)
			c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		git(repo, "init", "-q", "-b", "main")
		git(repo, "commit", "-q", "--allow-empty", "-m", "init")
		git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
		md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"doing\"\nstage: \"review\"\nassignee: [\"wolf\"]\nreview_by: \"crab\"\n---\n\n## Goal\nG\n\n## Acceptance\n- [x] one\n\n" +
			"## History\n- 2026-11-27T10:00 doing/active -> doing/review (review: wolf ticked the last own check)\n" + tc.receipt
		if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.tags.md"), []byte(md), 0o644); err != nil {
			t.Fatal(err)
		}
		git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
		git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
		s, err := board.Open(context.Background(), repo)
		if err != nil || s == nil {
			t.Fatalf("open: %v %v", s, err)
		}
		if ts := boardTasksFor(s.Tasks, "otter"); len(ts) != 1 || ts[0].Step.Kind != "review" {
			t.Fatalf("another session lost the step: %+v", ts)
		}
		in := recall.BoardInput{Tasks: boardTasksFor(s.Tasks, "crab"), Coordinator: "crab", Self: recall.BoardSelf{Name: "crab"}}
		db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		e := &recall.Engine{DB: db}
		line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c })
		db.Close()
		s.Close()
		if said := strings.Contains(line, "asks you to review abc123"); said != tc.said {
			t.Fatalf("receipt %q: review said %v, want %v: %q", tc.receipt, said, tc.said, line)
		}
	}
}

// anrxa8 (mutant e): a request on a task wolf does that hug delivered to
// crab (wolf was not live) is crab's alone. wolf's board cue says where it
// went, once, with nothing to act on and no resolve; crab's cue does not
// name it again (it is in crab's transcript). Not delivered to anyone, it
// is still wolf's to act on.
func TestBoardCueRequestWentToCoordinator(t *testing.T) {
	for _, tc := range []struct {
		receipt string
		wentTo  string
	}{
		{"- 2026-12-08T03:00 request 1 not delivered to wolf: no jcode session named wolf on this machine\n- 2026-12-08T03:00 request 1 delivered to crab (session_crab_1_aa)\n", "crab"},
		{"- 2026-12-08T03:00 request 1 not delivered to wolf: no jcode session named wolf on this machine\n- 2026-12-08T03:00 request 1 not delivered to crab: no jcode session named crab on this machine\n", ""},
	} {
		repo := t.TempDir()
		git := func(dir string, args ...string) {
			t.Helper()
			c := exec.Command("git", append([]string{"-C", dir}, args...)...)
			c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		git(repo, "init", "-q", "-b", "main")
		git(repo, "commit", "-q", "--allow-empty", "-m", "init")
		git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
		md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"doing\"\nassignee: [\"wolf\"]\n---\n\n## Goal\nG\n\n## Acceptance\n- [ ] one\n\n" +
			"## Requests\n- 2026-12-08T03:00 request 1 by jhf:\n  split the TUI part\n\n## History\n" + tc.receipt
		if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.tags.md"), []byte(md), 0o644); err != nil {
			t.Fatal(err)
		}
		git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
		git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
		s, err := board.Open(context.Background(), repo)
		if err != nil || s == nil {
			t.Fatalf("open: %v %v", s, err)
		}
		cue := func(name string) string {
			t.Helper()
			in := recall.BoardInput{Tasks: boardTasksFor(s.Tasks, name), Coordinator: "crab", Self: recall.BoardSelf{Name: name}}
			db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			e := &recall.Engine{DB: db}
			var lines []string
			for i := 0; i < 3; i++ {
				line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c })
				lines = append(lines, line)
			}
			return strings.Join(lines, "\n")
		}
		wolf, crab := cue("wolf"), cue("crab")
		s.Close()
		if tc.wentTo == "" {
			if !strings.Contains(wolf, "hug task resolve abc123 1") || strings.Contains(wolf, "went to") {
				t.Fatalf("not delivered to anyone: wolf's cue should ask it to act:\n%s", wolf)
			}
			continue
		}
		if strings.Contains(wolf, "hug task resolve") || strings.Contains(wolf, "Act on it") {
			t.Fatalf("wolf is told to act on a request crab got:\n%s", wolf)
		}
		if strings.Count(wolf, "request 1 on abc123 went to crab") != 1 {
			t.Fatalf("wolf's cue does not say once where it went:\n%s", wolf)
		}
		if strings.Contains(crab, "split the TUI part") || strings.Contains(crab, "request 1") {
			t.Fatalf("crab, who has it, is cued again:\n%s", crab)
		}
	}
}

// anrxa8 (mutant wentall): a request on wolf's doing task that crab got is
// said, as information, only to wolf, whose task it is. fox, neither the
// assignee nor the coordinator, sees no "went to" line in hug task next
// and nothing about it in its board cue.
func TestWentToOnlyForTheAssignee(t *testing.T) {
	memHome(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@e", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@e", "HUG_USER": "", "HUG_MODEL": "m", "JCODE_SESSION_ID": "", "HUG_SYNC": "off"} {
		t.Setenv(k, v)
	}
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	t.Chdir(repo)
	hug := func(args ...string) string {
		t.Helper()
		out, _ := captureSurface(t, func() error { huginn.Main(args); return nil })
		return out
	}
	hug("init")
	hug("coordinator", "crab")
	md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"doing\"\nassignee: [\"wolf\"]\n---\n\n## Goal\nG\n\n## Acceptance\n- [ ] one\n\n" +
		"## Requests\n- 2026-12-08T03:00 request 1 by jhf:\n  split the TUI part\n\n## History\n" +
		"- 2026-12-08T03:00 request 1 not delivered to wolf: no jcode session named wolf on this machine\n- 2026-12-08T03:00 request 1 delivered to crab (session_crab_1_aa)\n"
	tasks := filepath.Join(repo, ".hug", "tasks")
	if err := os.WriteFile(filepath.Join(tasks, "a.abc123.tags.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	git(tasks, "add", "-A")
	git(tasks, "commit", "-q", "-m", "t")
	const went = "request 1 on abc123 went to crab"
	if out := hug("next", "--as", "wolf", "--json"); !strings.Contains(out, went) {
		t.Fatalf("wolf's next does not say where it went:\n%s", out)
	}
	if out := hug("next", "--as", "fox", "--json"); strings.Contains(out, "went to") {
		t.Fatalf("fox, not on the task, is told where it went:\n%s", out)
	}
	s, err := board.Open(context.Background(), repo)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	in := recall.BoardInput{Tasks: boardTasksFor(s.Tasks, "fox"), Coordinator: "crab", Self: recall.BoardSelf{Name: "fox"}}
	db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	e := &recall.Engine{DB: db}
	for i := 0; i < 3; i++ {
		if line, _ := e.BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c }); strings.Contains(line, "abc123") {
			t.Fatalf("fox's board cue names the request crab got: %s", line)
		}
	}
}

// 69gmye: a task in review whose review hug delivered to the session that is
// also its owner (crab owns and reviews it): that session is not told to close
// it. An empty step from hug means nothing to say; only a source that gives no
// steps at all falls back to the counts.
func TestBoardCueNoDoneAfterTheReviewWasDelivered(t *testing.T) {
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	md := "---\nid: \"abc123\"\ntitle: \"Tags\"\nstate: \"doing\"\nstage: \"review\"\nassignee: [\"crab\"]\nreview_by: \"crab\"\n---\n\n## Goal\nG\n\n## Acceptance\n- [x] one\n\n" +
		"## History\n- 2026-11-27T10:00 doing/active -> doing/review (review: crab ticked the last own check)\n- 2026-11-27T10:00 review 1 delivered to crab (session_crab_1_aa)\n"
	if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.tags.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	s, err := board.Open(context.Background(), repo)
	if err != nil || s == nil {
		t.Fatalf("open: %v %v", s, err)
	}
	defer s.Close()
	cue := func(tasks []recall.BoardTask) string {
		db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		in := recall.BoardInput{Tasks: tasks, Coordinator: "crab", Self: recall.BoardSelf{Name: "crab"}}
		line, _ := (&recall.Engine{DB: db}).BoardCue("s", "go on", "", time.Now(), func(time.Time, bool) *recall.BoardInput { c := in; return &c })
		return line
	}
	if line := cue(boardTasksFor(s.Tasks, "crab")); strings.Contains(line, "hug task done") {
		t.Fatalf("a task in review, its review delivered to its owner, is offered done: %q", line)
	}
	// A source that gives no steps (an older board, a replay): the counts decide.
	bare := []recall.BoardTask{{ID: "abc123", Title: "Tags", State: "doing", Assignee: []string{"crab"}, Checks: 1, Open: 0}}
	if line := cue(bare); !strings.Contains(line, "hug task done abc123") {
		t.Fatalf("a source with no steps lost the fallback: %q", line)
	}
}
